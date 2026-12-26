#pragma once

#include "app/connections.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/chatmessage.h"
#include "courtroom/commands.h"
#include "courtroom/serverfeatures.h"
#include "courtroom/serverstate.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QTimer>
#include <QUrl>

#include <array>
#include <chrono>
#include <functional>
#include <memory>
#include <optional>
#include <utility>

namespace ao::app {

struct RoomServer
{
    QUrl url;
    QString name;
    // As the public lists name it; empty for any other server.
    QString listedName;
};

// The player on one server: the connection, and what the server has said. It outlives the screens that show it, and
// its connections: when one is lost, it can make another and take the player back to where they were.
class Room : public QObject
{
    Q_OBJECT

public:
    // Makes a connection to the server, a new one each time.
    using Dial = std::function<std::unique_ptr<Connection>()>;

    // Connect to its signals, then open it.
    Room(Dial dial, RoomServer server);
    Q_DISABLE_COPY_MOVE(Room)
    ~Room() override;

    void open() { m_connection->open(); }

    // Whether it tries again when the connection is lost. Never after a kick or a ban.
    void setReconnects(bool reconnects);
    // The connection is lost, and it tries to get another one.
    [[nodiscard]] bool isAway() const { return m_isAway; }
    // Why, while it is away.
    [[nodiscard]] const QString &problem() const { return m_problem; }
    // Tries at once instead of waiting for the next time.
    void reconnect();

    [[nodiscard]] const RoomServer &server() const { return m_server; }
    [[nodiscard]] const courtroom::AssetAddresses &assets() const { return m_assets; }

    [[nodiscard]] const courtroom::ServerFeatures &features() const { return m_features; }

    // The server's, by the number it has for each.
    [[nodiscard]] const QStringList &characters() const { return m_characters; }
    // Somebody has it, which can be this player.
    [[nodiscard]] bool isTaken(int character) const { return m_taken.value(character); }
    // The player's own; nothing while they only watch, or have not picked yet.
    [[nodiscard]] std::optional<int> character() const { return m_character; }
    [[nodiscard]] QString characterName() const { return m_character ? m_characters.value(*m_character) : QString(); }
    // Whether the server has let the player in, with a character or to watch.
    [[nodiscard]] bool hasEntered() const { return m_hasEntered; }
    // The character the player looks like instead of their own; empty for none.
    [[nodiscard]] const QString &worn() const { return m_worn; }

    [[nodiscard]] const courtroom::Background &background() const { return m_background; }
    // The look that the server asks for; empty for none.
    [[nodiscard]] const QString &subtheme() const { return m_subtheme; }
    // What the server offers on this background; empty for one that leaves it to the background.
    [[nodiscard]] const QStringList &positions() const { return m_positions; }

    // In the server's order.
    [[nodiscard]] const QList<courtroom::Area> &areas() const { return m_areas; }
    // Another number whenever the names have changed, and with them which area an index means.
    [[nodiscard]] int areaList() const { return m_areaList; }
    // The name of the one the player is in; empty where the server does not tell.
    [[nodiscard]] QString areaName() const;
    void goToArea(const QString &area);

    // Everyone on the server, by their number; empty where the server does not tell.
    [[nodiscard]] const QList<courtroom::Player> &players() const { return m_players; }
    // The number of this one.
    [[nodiscard]] int number() const { return m_number; }
    // After a login the server has agreed to.
    [[nodiscard]] bool isModerator() const { return m_isModerator; }
    void report(int player, const QString &reason);
    void callModerator(const QString &reason);
    void kick(int player, const QString &reason);
    // Without a length, for good.
    void ban(int player, std::optional<int> minutes, const QString &reason);

    // Of the area the player is in.
    [[nodiscard]] const QList<ao2::LEEvidenceItem> &evidence() const { return m_evidence; }
    void addEvidence(const ao2::LEEvidenceItem &item);
    void editEvidence(qsizetype index, const ao2::LEEvidenceItem &item);
    void removeEvidence(qsizetype index);

    // From 0 to courtroom::highestHealth; nothing until the server has told it.
    [[nodiscard]] std::optional<int> health(ao2::PenaltyBar bar) const
    {
        return m_health.at(static_cast<std::size_t>(bar));
    }
    void setHealth(ao2::PenaltyBar bar, int value);
    // Who may use the controls of a judge.
    [[nodiscard]] ao2::JudgeState judgeState() const { return m_judgeState; }
    [[nodiscard]] bool recordsTestimony() const { return m_recordsTestimony; }
    // Each with the number that the server has for it.
    [[nodiscard]] const auto &clocks() const { return m_clocks; }
    // The server takes no messages, songs and announcements from this player.
    [[nodiscard]] bool isMuted() const { return m_isMuted; }
    // Whether anything the player says or plays would arrive.
    [[nodiscard]] bool isListening() const { return !m_isMuted && !m_isAway; }
    // Shows it to everyone in the area.
    void playAnimation(ao2::RTAnimation animation);

    // As the server lists them, headings of categories among them.
    [[nodiscard]] const QStringList &musicList() const { return m_musicList; }
    // The last one the server asked for on this channel.
    [[nodiscard]] std::optional<courtroom::Song> song(ao2::MusicChannel channel) const
    {
        return m_songs.at(static_cast<std::size_t>(channel));
    }

    void playSong(const QString &track, const QString &showname, const ao2::MusicEffects &effects);

    // The slash commands this player may use; none where the server does not tell.
    [[nodiscard]] const courtroom::CommandList &commands() const { return m_commands; }

    void pick(int character);
    void watch();
    void wear(const QString &character);
    // Picks a character and wears another one as soon as the server agrees.
    void pickAndWear(int character, const QString &worn);
    void takeOff();
    // The character is always the player's own.
    void say(courtroom::OutgoingChatMessage message);
    void sayOoc(const QString &name, const QString &text);

Q_SIGNALS:
    // Everything needed to pick a character is there.
    void ready();
    // The server does not want the player, or the connection is gone. The text says why.
    void ended(const QString &reason);
    // It is away, or back again.
    void awayChanged();
    void changed();
    // The server has given the player a character, or lets them watch.
    void entered();
    void backgroundChanged();
    void subthemeChanged();
    // Everything the server sends, before the room knows of it.
    void packetReceived(const ao2::PacketToClient &packet);
    // The server moves the player.
    void positionForced(const QString &position);
    void positionsChanged();
    void chatMessageReceived(const std::shared_ptr<const ao::courtroom::ChatMessage> &message);

    void oocReceived(const QString &name, const QString &text, bool isFromServer);
    // Somebody has called for one, and this player is one. The text says who and why.
    void moderatorCalled(const QString &text);
    void areasChanged();
    // The players, bundled because servers tell every detail on its own, or what this one may do.
    void playersChanged();
    void evidenceChanged();
    // The health, the testimony or who may judge.
    void courtChanged();
    // Not for the first value the server tells.
    void healthChanged(ao2::PenaltyBar bar, int before);
    void clocksChanged();
    void mutedChanged();
    // The server has something to tell this player.
    void noticeReceived(const QString &text);
    void animationPlayed(ao2::RTAnimation animation, const QString &name);
    void musicListChanged();
    void songChanged(const ao::courtroom::Song &song);
    void commandsChanged();

    void reportRequested(const QString &reason, std::optional<int> player, QPrivateSignal);
    void kickRequested(int player, const QString &reason, QPrivateSignal);
    void banRequested(int player, std::optional<int> minutes, const QString &reason, QPrivateSignal);
    void goToAreaRequested(const QString &area, QPrivateSignal);
    void addEvidenceRequested(const ao2::LEEvidenceItem &item, QPrivateSignal);
    void editEvidenceRequested(int index, const ao2::LEEvidenceItem &item, QPrivateSignal);
    void removeEvidenceRequested(int index, QPrivateSignal);
    void setHealthRequested(ao2::PenaltyBar bar, int value, QPrivateSignal);
    void playAnimationRequested(ao2::RTAnimation animation, const QString &name, QPrivateSignal);
    void playSongRequested(const QString &track, const QString &showname, const ao2::MusicEffects &effects,
                           QPrivateSignal);
    void sayOocRequested(const QString &name, const QString &text, QPrivateSignal);
    void pickRequested(int character, QPrivateSignal);
    void sayRequested(const ao::courtroom::OutgoingChatMessage &message, QPrivateSignal);

private:
    // Where the player was when the connection was lost.
    struct Place
    {
        // Empty for one who watched.
        QString character;
        QString worn;
        // Until the character is free.
        bool isWatching = false;
    };

    void followConnection();
    void end(const QString &reason);
    void onClosed(const QString &reason);
    void onReady();
    // Asks for the character the player had, as soon as nobody else has it.
    void takePlace();
    void onPicked(int character);
    void takeAreas(const QList<courtroom::Area> &areas);

    RoomServer m_server;
    Dial m_dial;
    std::unique_ptr<Connection> m_connection;
    QTimer m_retryTimer;
    std::chrono::milliseconds m_pause;
    bool m_reconnects = false;
    bool m_wasReady = false;
    bool m_isAway = false;
    bool m_isDialing = false;
    QString m_problem;
    std::optional<Place> m_place;
    courtroom::AssetAddresses m_assets;
    courtroom::ServerFeatures m_features;
    QStringList m_characters;
    QList<bool> m_taken;
    std::optional<int> m_character;
    bool m_hasEntered = false;
    bool m_hasEnded = false;
    QString m_worn;
    QStringList m_musicList;
    courtroom::CommandList m_commands;
    static constexpr std::size_t songChannels = 2;
    std::array<std::optional<courtroom::Song>, songChannels> m_songs;
    courtroom::Background m_background;
    QString m_subtheme;
    QStringList m_positions;
    QList<courtroom::Area> m_areas;
    int m_areaList = 0;
    QList<courtroom::Player> m_players;
    int m_number = 0;
    bool m_isModerator = false;
    QTimer m_playersTimer;
    QList<ao2::LEEvidenceItem> m_evidence;
    static constexpr std::size_t healthBars = 2;
    std::array<std::optional<int>, healthBars> m_health;
    ao2::JudgeState m_judgeState = ao2::JudgeState::by_position;
    bool m_recordsTestimony = false;
    std::array<courtroom::ServerClock, courtroom::clockCount> m_clocks;
    bool m_isMuted = false;
    // What to wear once the server gives the player this character.
    std::optional<std::pair<int, QString>> m_wearNext;
};

} // namespace ao::app
