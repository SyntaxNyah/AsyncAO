// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/audioplayer.h"

#include "audio/output.h"
#include "audio/songfeed.h"
#include "audio/songreader.h"

#include <QtAudio>

#include <algorithm>
#include <atomic>
#include <ranges>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::chrono::milliseconds watchTime{20};
// More than the mixer wants before it starts a song.
constexpr std::size_t songAhead = mixRate;

} // namespace

struct AudioPlayer::PlayingSong
{
    quint64 id = 0;
    std::size_t channel = 0;
    std::shared_ptr<SongFeed> feed;
    // The song itself lives on the thread, and is deleted when that ends.
    std::shared_ptr<std::atomic<bool>> isCancelled;
    // It is no longer the song of its channel: another one is heard, or it was stopped.
    bool isDropped = false;
    // songStarted() was sent.
    bool wasStarted = false;
    // No more of it comes.
    bool hasFailed = false;
    // Destroyed first.
    QThread thread;
};

AudioPlayer::AudioPlayer(Device device, QObject *parent, timing::TimeSource &time)
    : QObject(parent), m_time(time), m_mixer(std::make_shared<Mixer>()), m_watch(this)
{
    m_watch.setInterval(watchTime);
    connect(&m_watch, &QTimer::timeout, this, &AudioPlayer::check);
    if (device == Device::None) {
        return;
    }
    m_outputThread.setObjectName(QStringLiteral("audio output"));
    auto *output = new Output(m_mixer);
    output->moveToThread(&m_outputThread);
    connect(&m_outputThread, &QThread::finished, output, &QObject::deleteLater);
    connect(this, &AudioPlayer::deviceWanted, output, &Output::setDevice, Qt::QueuedConnection);
    connect(output, &Output::devicesChanged, this, &AudioPlayer::devicesChanged, Qt::QueuedConnection);
    connect(output, &Output::failed, this, &AudioPlayer::outputFailed, Qt::QueuedConnection);
    m_outputThread.start();
    setDevice({});
}

AudioPlayer::~AudioPlayer()
{
    for (const auto &song : m_songs) {
        *song->isCancelled = true;
        song->thread.quit();
    }
    for (const auto &song : m_songs) {
        song->thread.wait();
    }
    m_outputThread.quit();
    m_outputThread.wait();
}

void AudioPlayer::setDevice(const QByteArray &id)
{
    Q_EMIT deviceWanted(id, QPrivateSignal());
}

void AudioPlayer::play(Group group, const SoundPointer &sound, Clock::time_point at, bool isLooping)
{
    // It is only refused after a thousand others in one block.
    (void)m_mixer->send(PlaySound{.group = group, .sound = sound, .at = at, .isLooping = isLooping});
}

void AudioPlayer::stop(Group group)
{
    (void)m_mixer->send(StopSounds{.group = group});
}

void AudioPlayer::stopLooping(Group group)
{
    (void)m_mixer->send(StopSounds{.group = group, .isOnlyLooping = true});
}

void AudioPlayer::setVolume(Group group, double volume)
{
    m_mixer->setVolume(group,
                       QtAudio::convertVolume(static_cast<float>(volume), QtAudio::LogarithmicVolumeScale,
                                              QtAudio::LinearVolumeScale));
}

void AudioPlayer::setMusicVolume(std::size_t channel, double volume)
{
    m_mixer->setMusicVolume(channel,
                            QtAudio::convertVolume(static_cast<float>(volume), QtAudio::LogarithmicVolumeScale,
                                                   QtAudio::LinearVolumeScale));
}

AudioPlayer::PlayingSong *AudioPlayer::latest(std::size_t channel) const
{
    for (const auto &song : std::views::reverse(m_songs)) {
        if (song->channel == channel && !song->isDropped) {
            return song.get();
        }
    }
    return nullptr;
}

void AudioPlayer::drop(PlayingSong &song)
{
    song.isDropped = true;
    *song.isCancelled = true;
    song.thread.quit();
}

void AudioPlayer::playSong(std::size_t channel, const SongRequest &request)
{
    if (channel >= musicChannels || !request.file) {
        return;
    }
    const PlayingSong *heard = nullptr;
    for (const auto &song : m_songs) {
        if (song->channel != channel || song->isDropped) {
            continue;
        }
        if (song->feed->hasStarted) {
            heard = song.get();
        } else {
            drop(*song);
        }
    }

    auto feed = std::make_shared<SongFeed>();
    SoundOptions options{.isLooping = request.isLooping, .loop = request.loop};
    std::optional<qint64> inStepFrom;
    if (request.isInStep && heard != nullptr) {
        inStepFrom = heard->feed->taken.load();
        options.startSecond = heard->feed->secondOf(*inStepFrom);
    }

    auto playing = std::make_unique<PlayingSong>();
    const quint64 id = ++m_lastId;
    playing->id = id;
    playing->channel = channel;
    playing->feed = feed;
    auto *song = new SongReader(request.file, feed, options);
    playing->isCancelled = song->isCancelled();
    QThread &thread = playing->thread;
    thread.setObjectName(QStringLiteral("song"));
    song->moveToThread(&thread);
    connect(&thread, &QThread::started, song, &SongReader::start);
    connect(&thread, &QThread::finished, song, &QObject::deleteLater);
    connect(
        &thread, &QThread::finished, this,
        [this, id] {
            std::erase_if(m_songs, [id](const auto &song) { return song->id == id && song->thread.wait(); });
        },
        Qt::QueuedConnection);
    connect(
        this, &AudioPlayer::loopChanged, song,
        [song, id](quint64 changed, const LoopPoints &loop) {
            if (changed == id) {
                song->setLoop(loop);
            }
        },
        Qt::QueuedConnection);
    connect(
        song, &SongReader::failed, this, [this, id](const QString &text) { onSongFailed(id, text); },
        Qt::QueuedConnection);
    m_songs.push_back(std::move(playing));
    thread.start();
    m_watch.start();

    (void)m_mixer->send(PlaySong{.channel = channel,
                                 .feed = feed,
                                 .fadeIn = request.fadeIn,
                                 .fadeOut = request.fadeLastOut,
                                 .inStepFrom = inStepFrom});
}

AudioPlayer::PlayingSong *AudioPlayer::find(quint64 id) const
{
    for (const auto &song : m_songs) {
        if (song->id == id && !song->isDropped) {
            return song.get();
        }
    }
    return nullptr;
}

void AudioPlayer::check()
{
    m_mixer->collect();
    // By id, as a slot can start or stop songs.
    std::vector<quint64> ids;
    ids.reserve(m_songs.size());
    for (const auto &song : m_songs) {
        ids.push_back(song->id);
    }
    if (ids.empty()) {
        m_watch.stop();
    }
    for (const quint64 id : ids) {
        PlayingSong *song = find(id);
        if (song != nullptr && !song->wasStarted && song->feed->hasStarted) {
            onSongStarted(*song);
        }
        song = find(id);
        if (song != nullptr && song->wasStarted && song->feed->isComplete && song->feed->frames.readable() == 0) {
            const std::size_t channel = song->channel;
            drop(*song);
            Q_EMIT songEnded(channel);
        }
    }
}

void AudioPlayer::onSongStarted(PlayingSong &song)
{
    song.wasStarted = true;
    const std::size_t channel = song.channel;
    for (const auto &earlier : m_songs) {
        // It fades out from what was decoded ahead.
        if (earlier->channel == channel && earlier->id < song.id && !earlier->isDropped) {
            drop(*earlier);
        }
    }
    Q_EMIT songStarted(channel);
}

void AudioPlayer::onSongFailed(quint64 id, const QString &text)
{
    PlayingSong *song = find(id);
    if (song == nullptr) {
        return;
    }
    song->hasFailed = true;
    const std::size_t channel = song->channel;
    // One that is heard already plays what was decoded, and ends then.
    if (!song->feed->hasStarted) {
        (void)m_mixer->send(StopSong{.channel = channel, .isOnlyWaiting = true});
        drop(*song);
    }
    Q_EMIT songFailed(channel, text);
}

void AudioPlayer::stopSong(std::size_t channel, std::chrono::milliseconds fadeOut)
{
    if (channel >= musicChannels) {
        return;
    }
    for (const auto &song : m_songs) {
        if (song->channel == channel && !song->isDropped) {
            drop(*song);
        }
    }
    (void)m_mixer->send(StopSong{.channel = channel, .fadeOut = fadeOut});
}

void AudioPlayer::setLoop(std::size_t channel, const LoopPoints &loop)
{
    if (const PlayingSong *song = latest(channel)) {
        Q_EMIT loopChanged(song->id, loop, QPrivateSignal());
    }
}

bool AudioPlayer::hasSongsAhead() const
{
    return std::ranges::all_of(m_songs, [](const auto &song) {
        return song->isDropped || song->hasFailed || song->feed->isComplete
            || song->feed->frames.readable() >= songAhead;
    });
}

std::optional<SongPosition> AudioPlayer::position(std::size_t channel) const
{
    const PlayingSong *heard = nullptr;
    for (const auto &song : m_songs) {
        if (song->channel == channel && !song->isDropped && song->feed->hasStarted) {
            heard = song.get();
        }
    }
    if (heard == nullptr) {
        return std::nullopt;
    }
    return SongPosition{.second = heard->feed->secondOf(heard->feed->taken), .length = heard->feed->length()};
}

} // namespace ao::audio

#include "moc_audioplayer.cpp"
