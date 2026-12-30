// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"
#include "audio/looppoints.h"
#include "audio/mixer.h"
#include "media/growingfile.h"
#include "timing/timesource.h"

#include <QAudioDevice>
#include <QObject>
#include <QThread>
#include <QTimer>

#include <array>
#include <chrono>
#include <memory>
#include <optional>
#include <vector>

namespace ao::audio {

class Output;
class SongReader; // NOLINT(bugprone-forward-declaration-namespace): the courtroom has another one

struct SongRequest
{
    // Can still be arriving.
    std::shared_ptr<media::GrowingFile> file;
    bool isLooping = false;
    LoopPoints loop = {};
    std::chrono::milliseconds fadeIn{0};
    // Of the song before it, which plays until this one can start.
    std::chrono::milliseconds fadeLastOut{0};
    // Begins where the song before it is.
    bool isInStep = false;
};

struct SongPosition
{
    double second = 0;
    // 0 while it is not known.
    double length = 0;
};

// Plays sounds and music. All of it is called from one thread and never waits: devices are opened, songs are decoded
// and everything is mixed on other threads.
class AudioPlayer : public QObject
{
    Q_OBJECT

public:
    // It opens the system's default device. Without one it does everything but be heard.
    enum class Device { Open, None };

    explicit AudioPlayer(Device device = Device::Open, QObject *parent = nullptr,
                         timing::TimeSource &time = timing::TimeSource::ofComputer());
    Q_DISABLE_COPY_MOVE(AudioPlayer)
    ~AudioPlayer() override;

    // Sounds planned for a time start on the exact frame, each as far from the others as was asked for.
    void play(Group group, const SoundPointer &sound, Clock::time_point at, bool isLooping = false);
    // At once.
    void play(Group group, const SoundPointer &sound) { play(group, sound, m_time.now()); }
    // Also stops sounds that are planned for later.
    void stop(Group group);
    void stopLooping(Group group);

    void playSong(std::size_t channel, const SongRequest &request);
    void stopSong(std::size_t channel, std::chrono::milliseconds fadeOut = {});
    // Sets the loop of the song that was asked for last on this channel.
    void setLoop(std::size_t channel, const LoopPoints &loop);
    [[nodiscard]] std::optional<SongPosition> position(std::size_t channel) const;

    // No song has to be waited for: each has more decoded than is taken at once, or all of it.
    [[nodiscard]] bool hasSongsAhead() const;

    // Songs and sounds stand still, also those that are planned.
    void setPaused(bool isPaused) { m_mixer->setPaused(isPaused); }

    // From 0 to 1, in even steps for the ear.
    void setVolume(Group group, double volume);
    void setMusicVolume(std::size_t channel, double volume);

    // For the output, or for whatever takes its place.
    [[nodiscard]] Mixer &mixer() { return *m_mixer; }

public Q_SLOTS:
    void setDevice(const QByteArray &id);

Q_SIGNALS:
    // The song can be heard from now on.
    void songStarted(std::size_t channel);
    // It came to its end, which one that loops never does.
    void songEnded(std::size_t channel);
    // If another song was playing, it goes on.
    void songFailed(std::size_t channel, const QString &text);
    void devicesChanged(const QList<QAudioDevice> &devices);
    // Nothing is heard for this reason; empty once it works again.
    void outputFailed(const QString &text);
    // Handled on the output's thread.
    void deviceWanted(const QByteArray &id, QPrivateSignal);
    // Handled on the thread of the SongReader.
    void loopChanged(quint64 song, const ao::audio::LoopPoints &loop, QPrivateSignal);

private:
    struct PlayingSong;

    static void drop(PlayingSong &song);
    void check();
    void onSongStarted(PlayingSong &song);
    void onSongFailed(quint64 id, const QString &text);
    // Null once it was dropped.
    [[nodiscard]] PlayingSong *find(quint64 id) const;
    [[nodiscard]] PlayingSong *latest(std::size_t channel) const;

    timing::TimeSource &m_time;
    std::shared_ptr<Mixer> m_mixer;
    QThread m_outputThread;
    // The oldest first. One stays until its thread has ended.
    std::vector<std::unique_ptr<PlayingSong>> m_songs;
    quint64 m_lastId = 0;
    // Songs are watched from here, as their own threads can be waiting for a download.
    QTimer m_watch;
};

} // namespace ao::audio
