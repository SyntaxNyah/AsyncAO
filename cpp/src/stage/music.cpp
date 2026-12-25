#include "stage/music.h"

#include "audio/looppoints.h"

#include <QLoggingCategory>

namespace ao::stage {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcMusic, "ao.stage.music", QtInfoMsg)

// As in AO2-Client (AOMusicPlayer::playStream).
constexpr std::chrono::milliseconds fadeInTime = 1s;
constexpr std::chrono::milliseconds fadeOutTime = 4s;

QUrl addressOf(const QString &track, const courtroom::AssetAddresses &assets)
{
    const bool isWebAddress
        = track.startsWith(u"http://", Qt::CaseInsensitive) || track.startsWith(u"https://", Qt::CaseInsensitive);
    return isWebAddress ? QUrl(track).adjusted(QUrl::RemoveFragment) : assets.music(track);
}

} // namespace

Music::Music(media::MediaManager &media, audio::Player &player, QObject *parent)
    : QObject(parent), m_media(media), m_player(player)
{
    connect(&m_player, &audio::Player::songStarted, this, [this](std::size_t index) {
        Channel &channel = m_channels.at(index);
        if (channel.state == State::Loading && channel.given == channel.asked) {
            channel.state = State::Playing;
            Q_EMIT changed();
        }
    });
    connect(&m_player, &audio::Player::songFailed, this, [this](std::size_t index, const QString &text) {
        qCInfo(lcMusic).noquote() << "a song cannot be played:" << text;
        // The song before goes, as it does when there is no file.
        const Channel &channel = m_channels.at(index);
        if (channel.state == State::Loading && channel.given == channel.asked) {
            stop(index, State::Missing);
        }
    });
}

Music::~Music()
{
    std::size_t index = 0;
    for (const Channel &channel : m_channels) {
        if (channel.given != 0) {
            m_player.stopSong(index);
        }
        ++index;
    }
}

void Music::play(const courtroom::Song &song, const courtroom::AssetAddresses &assets)
{
    const auto index = static_cast<std::size_t>(song.channel);
    if (index >= m_channels.size()) {
        return;
    }
    Channel &channel = m_channels.at(index);
    const quint64 asked = ++channel.asked;
    channel.fadeOut = song.effects.fade_out ? fadeOutTime : 0ms;
    if (song.track.isEmpty()) {
        stop(index, State::Silent);
        return;
    }
    const QUrl address = addressOf(song.track, assets);
    if (address.isEmpty()) {
        stop(index, State::Missing);
        return;
    }
    channel.state = State::Loading;
    Q_EMIT changed();
    ++m_searches;
    m_media
        .get({.name = address, .otherSpellings = {}, .group = media::Group::Exact, .isStream = true},
             media::Urgency::Now)
        .then(this, [this, index, asked, song](const media::MediaResult &found) {
            --m_searches;
            if (m_channels.at(index).asked != asked) {
                return;
            }
            if (found) {
                start(index, song, *found);
            } else {
                qCInfo(lcMusic) << "a song is missing:" << song.track;
                stop(index, State::Missing);
            }
        });
}

void Music::start(std::size_t channel, const courtroom::Song &song, const media::File &file)
{
    m_channels.at(channel).given = m_channels.at(channel).asked;
    // As in AO2-Client, whoever plays a song has the last word on it.
    const bool isLooping = song.loops && !song.effects.no_repeat;
    m_player.playSong(channel,
                      {.file = file.stream,
                       .isLooping = isLooping,
                       .loop = {},
                       .fadeIn = song.effects.fade_in ? fadeInTime : 0ms,
                       .fadeLastOut = m_channels.at(channel).fadeOut,
                       .isInStep = song.effects.sync_position});
    if (isLooping) {
        findLoop(channel, file);
    }
}

void Music::findLoop(std::size_t channel, const media::File &file)
{
    QUrl address = file.url;
    address.setPath(address.path(QUrl::FullyDecoded) + u".txt"_s, QUrl::DecodedMode);
    ++m_searches;
    m_media.get({.name = address, .otherSpellings = {}, .group = media::Group::Exact}, media::Urgency::Now)
        .then(
            this,
            [this, channel, given = m_channels.at(channel).given, isOwn = file.isOwn](const media::MediaResult &found) {
                --m_searches;
                // The player's own song does not take the server's loop, nor the other way round.
                if (m_channels.at(channel).given == given && found && found->isOwn == isOwn) {
                    m_player.setLoop(channel, audio::readLoopPoints(found->bytes));
                }
            });
}

void Music::stop(std::size_t channel, State state)
{
    m_channels.at(channel).given = 0;
    m_channels.at(channel).state = state;
    m_player.stopSong(channel, m_channels.at(channel).fadeOut);
    Q_EMIT changed();
}

} // namespace ao::stage

#include "moc_music.cpp"
