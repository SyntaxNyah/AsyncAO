#pragma once

#include "app/announcements.h"
#include "app/clockpanel.h"
#include "app/courtview.h"
#include "app/media.h"
#include "app/stagevalues.h"
#include "app/volumes.h"
#include "audio/player.h"
#include "config/settings.h"
#include "courtroom/assetaddresses.h"
#include "demo/demo.h"
#include "demo/demofile.h"
#include "stage/music.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "stage/stage.h"
#include "timing/timesource.h"
#include "viewport/viewport.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>

#include <array>
#include <chrono>
#include <optional>

namespace ao::app {

// A line of the transcript of a demo.
struct DemoLine
{
    enum class Kind { Message, Song, Ooc };

    // Its place in the list of events.
    qsizetype event = 0;
    Kind kind = Kind::Message;
    std::chrono::milliseconds time{0};
    QString name;
    // Without markup; empty for a song that stops the music.
    QString text;
};

// Plays a demo on a stage of its own, with no server or courtroom behind it. The time of the demo is all it goes by, so
// it can go to any moment.
class DemoPlayer : public QObject
{
    Q_OBJECT

public:
    enum class State { Reading, Failed, Ready };

    // Reads the file in the background. The assets are for a demo that does not say where its files are, and for which
    // the player has given no address. With a script, it plays that instead of what is in the file.
    DemoPlayer(const QString &path, config::Settings &settings, Media &media, QString assets,
               audio::Player::Device device, timing::TimeSource &time = timing::TimeSource::ofComputer(),
               const demo::Script &script = {});
    Q_DISABLE_COPY_MOVE(DemoPlayer)
    ~DemoPlayer() override;

    // What it plays goes into a file.
    void setRecorded() { m_volumes.setRecorded(); }
    [[nodiscard]] audio::Mixer &mixer() { return m_player.mixer(); }
    // What it goes by.
    [[nodiscard]] timing::TimeSource &time() const { return m_time; }
    // Something that shows or sounds now is not there yet.
    [[nodiscard]] bool isLoading() const;

    [[nodiscard]] State state() const { return m_state; }
    // Why it cannot be played.
    [[nodiscard]] const QString &problem() const { return m_problem; }
    // Of the file.
    [[nodiscard]] const QString &name() const { return m_name; }
    [[nodiscard]] const QList<DemoLine> &lines() const { return m_lines; }
    // The place in lines() of what happened last.
    [[nodiscard]] std::optional<qsizetype> line() const { return m_line; }
    [[nodiscard]] std::chrono::milliseconds length() const { return m_demo.length; }
    [[nodiscard]] std::chrono::milliseconds position() const;
    [[nodiscard]] bool isPlaying() const { return m_isPlaying; }

    // The demo says where its files are.
    [[nodiscard]] bool knowsAssets() const { return !m_demo.assets.isEmpty(); }
    [[nodiscard]] const courtroom::AssetAddresses &assets() const { return m_assets; }

    // From the beginning when it is at its end.
    void play();
    void pause();
    // Back to the beginning.
    void stop();
    void seek(std::chrono::milliseconds time);
    // To the message after or before the one that shows. While it is paused, all of its text is there at once.
    void nextMessage() { step(1); }
    void previousMessage() { step(-1); }
    void goToLine(qsizetype line);

    [[nodiscard]] const demo::Script &script() const { return m_script; }
    // Puts other records in their places and pauses. The lines follow in the background; until then they are the old
    // ones, but at the same places in the script.
    void change(const QHash<qsizetype, demo::Record> &records);
    // To the line that comes from this record, once the lines have followed.
    void goToRecord(qsizetype record);
    // The record of the line that happened last, or of the one it goes to.
    [[nodiscard]] std::optional<qsizetype> record() const;
    // The nearest one in this direction that has a line.
    [[nodiscard]] std::optional<qsizetype> recordBeside(qsizetype record, int direction) const;

    [[nodiscard]] const stage::Stage &stage() const { return m_stage; }
    [[nodiscard]] const Announcements &announcements() const { return m_announcements; }
    [[nodiscard]] CourtState courtState() const;
    [[nodiscard]] ClockPanel::Clocks clocks() const;
    [[nodiscard]] const std::optional<ShownEvidence> &shownEvidence() const { return m_shownEvidence; }
    [[nodiscard]] viewport::Viewport &viewport() { return m_viewport; }
    [[nodiscard]] viewport::Viewport &overChatbox() { return m_overChatbox; }
    [[nodiscard]] viewport::Viewport &sticker() { return m_sticker; }
    [[nodiscard]] viewport::Viewport &comment() { return m_comment; }
    // By its name on the server.
    void playSound(const QString &name);

Q_SIGNALS:
    void changed();
    // The position, a few times in a second.
    void moved();
    void lineChanged();
    // Other lines, after change().
    void linesChanged();
    void clocksChanged();

private:
    void open(const demo::Script &script, const demo::Demo &demo);
    [[nodiscard]] qsizetype recordOf(const DemoLine &line) const { return m_demo.events.at(line.event).record; }
    void listLines();
    void useAssets();
    void advance();
    // What the next event does while it plays.
    void takeNext();
    // The stage shows this moment. The message has been going on for as long as it was played.
    void show(const demo::Moment &moment, std::chrono::milliseconds position, std::chrono::milliseconds played);
    void goToEvent(qsizetype event);
    void step(int by);
    void followSongs();
    void followShownEvidence();
    void setLineOf(qsizetype event);
    // The texts that an additive message goes on from.
    [[nodiscard]] stage::PastText textBefore(qsizetype message) const;
    [[nodiscard]] demo::Message messageAt(qsizetype event) const;
    // The nearest one in this direction.
    [[nodiscard]] std::optional<qsizetype> messageBeside(qsizetype event, int direction) const;

    config::Settings &m_settings;
    Media &m_media;
    QString m_name;
    QString m_otherAssets;
    State m_state = State::Reading;
    QString m_problem;
    demo::Script m_script;
    demo::Demo m_demo;
    // Counts the changes, because only the lines of the last one are wanted.
    int m_change = 0;
    // Where it goes once the lines have followed a change; nothing while they are as in the script.
    std::optional<qsizetype> m_awaited;
    QList<DemoLine> m_lines;

    timing::TimeSource &m_time;
    audio::Player m_player;
    Volumes m_volumes;
    stage::Sprites m_sprites;
    stage::Sounds m_sounds;
    stage::Music m_music;
    viewport::Viewport m_viewport{nullptr, viewport::Viewport::Ground::Black, m_time};
    viewport::Viewport m_overChatbox{nullptr, viewport::Viewport::Ground::Clear, m_time};
    viewport::Viewport m_sticker{nullptr, viewport::Viewport::Ground::Clear, m_time};
    viewport::Viewport m_comment{nullptr, viewport::Viewport::Ground::Clear, m_time};
    stage::Stage m_stage;
    Announcements m_announcements;
    courtroom::AssetAddresses m_assets;

    bool m_isPlaying = false;
    // The position is this and the time since then.
    std::chrono::milliseconds m_start{0};
    timing::Clock::time_point m_startTime;
    timing::Alarm m_nextEvent{m_time, this};
    demo::Moment m_moment;
    // The event of the message that shows.
    std::optional<qsizetype> m_shownMessage;
    std::optional<qsizetype> m_line;
    // The events of those that the stage has not begun.
    QHash<const courtroom::ChatMessage *, qsizetype> m_waiting;
    // The events of the songs that are heard. Others only begin once the player has stopped looking around.
    std::array<std::optional<qsizetype>, 2> m_heardSongs;
    timing::Alarm m_songWait{m_time, this};
    std::optional<ShownEvidence> m_shownEvidence;
};

} // namespace ao::app
