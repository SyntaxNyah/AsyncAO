#pragma once

#include "audio/player.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/serverstate.h"
#include "media/mediamanager.h"

#include <QObject>

#include <array>
#include <chrono>

namespace ao::stage {

// Plays the songs a server asks for, on the music channel and on the one for ambience.
class Music : public QObject
{
    Q_OBJECT

public:
    // Of the newest song of the music channel.
    enum class State { Silent, Loading, Playing, Missing };

    Music(media::MediaManager &media, audio::Player &player, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Music)
    // Stops what it started.
    ~Music() override;

    void play(const courtroom::Song &song, const courtroom::AssetAddresses &assets);
    [[nodiscard]] State state() const { return m_channels.front().state; }
    // A file is still looked for. Whether enough of a song is there, the player knows.
    [[nodiscard]] bool isLoading() const { return m_searches > 0; }

Q_SIGNALS:
    void changed();

private:
    struct Channel
    {
        // Counts the songs asked for, so that one that arrives late does not start.
        quint64 asked = 0;
        // The one the player has; 0 for none.
        quint64 given = 0;
        State state = State::Silent;
        std::chrono::milliseconds fadeOut{0};
    };

    void start(std::size_t channel, const courtroom::Song &song, const media::File &file);
    void findLoop(std::size_t channel, const media::File &file);
    void stop(std::size_t channel, State state);

    media::MediaManager &m_media;
    audio::Player &m_player;
    std::array<Channel, audio::musicChannels> m_channels;
    int m_searches = 0;
};

} // namespace ao::stage
