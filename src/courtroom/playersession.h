// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/commands.h"
#include "courtroom/pairgroup.h"
#include "courtroom/serverfeatures.h"
#include "courtroom/serversettings.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QThread>

#include <array>
#include <memory>
#include <optional>

namespace ao::courtroom {

// What every player on a connection has to know about it. It is replaced, never changed.
struct ServerDetails
{
    // How a server recognises a banned player; it differs from server to server.
    QString hardwareId;
    ServerFeatures features;
    // The characters of the server, which is how many a message can name.
    int characterCount = 0;
};

// One player in a courtroom: the character, and everything that depends on the area the player is in.
// It lives on the courtroom thread. Whoever shows the player creates it, connects to it, and only then hands it to
// the ServerSession, so that nothing is missed. Other threads use it only through queued signals and slots.
class PlayerSession : public QObject
{
    Q_OBJECT

public:
    // The last owner to let go deletes it on its own thread.
    [[nodiscard]] static std::shared_ptr<PlayerSession> create(QThread *courtroomThread);

    // For the ServerSession, on the courtroom thread.
    void setServer(int number, std::shared_ptr<const ServerDetails> server);
    void receive(const ao2::PacketToClient &packet);
    // The areas and the music of another player on the same connection.
    void copyLists(const PlayerSession &other);
    [[nodiscard]] int characterId() const;

public Q_SLOTS:
    void pickCharacter(int characterId);
    void sendOoc(const QString &name, const QString &text);
    void sendChatMessage(const ao::courtroom::OutgoingChatMessage &message);
    void goToArea(const QString &area);
    void playSong(const QString &track, const QString &showname, const ao2::MusicEffects &effects);
    // About a player, by their number on the server, or about nobody.
    void callModerator(const QString &reason, std::optional<int> player = {});
    // With what the login method of the server asks for.
    void logIn(const QStringList &credentials);
    // Only moderators can use kick() and ban().
    void kick(int player, const QString &reason);
    // A ban without minutes is permanent.
    void ban(int player, std::optional<int> minutes, const QString &reason);
    void setHealth(ao2::PenaltyBar bar, int value);
    // Where the player will stand with their next message, for the previews of their pair group.
    void sendPairPlace(ao2::Offset offset, bool isFlipped);
    // The name is only for animations of a server's own.
    void playAnimation(ao2::RTAnimation animation, const QString &name);
    void addEvidence(const ao2::LEEvidenceItem &item);
    void editEvidence(int index, const ao2::LEEvidenceItem &item);
    void removeEvidence(int index);

Q_SIGNALS:
    void packetReady(const ao::protocol::OutgoingPacket &packet);

    // The server has given the player this number.
    void numberGiven(int number);
    // Everything needed to pick a character is there.
    void ready();
    // The server does not want this player.
    void refused(const QString &reason);

    // The list has one entry for each character of the server.
    void takenCharactersChanged(const QList<bool> &isTaken);
    void areasChanged(const QList<ao::courtroom::Area> &areas);
    void musicListChanged(const QStringList &music);
    void evidenceChanged(const QList<ao2::LEEvidenceItem> &evidence);
    void clockChanged(int index, const ao::courtroom::ServerClock &clock);
    void healthChanged(ao2::PenaltyBar bar, int value);
    void backgroundChanged(const ao::courtroom::AreaBackground &background);
    void songChanged(const ao::courtroom::Song &song);

    void characterPicked(int characterId);
    void positionForced(const QString &position);
    // The positions that the player can choose on this background.
    void positionsGiven(const QStringList &positions);
    void judgeControlsChanged(ao2::JudgeState state);

    // Shared, as a message can be long and more than one place wants it.
    void chatMessageReceived(const std::shared_ptr<const ao::courtroom::ChatMessage> &message);
    void oocReceived(const QString &name, const QString &text, bool isFromServer);
    // The commands that the player may use. Sent again whenever they change.
    void commandsChanged(const ao::courtroom::CommandList &commands);
    // The settings that the player may see. Sent again whenever they change.
    void serverSettingsChanged(const QList<ao::courtroom::SettingPage> &pages);
    // The group has no members when the player is in none.
    void pairGroupChanged(const ao::courtroom::PairGroup &group);
    // Empty once the invitation is over.
    void pairInvitationChanged(const std::optional<ao::courtroom::PairInvitation> &invitation);
    void animationPlayed(ao2::RTAnimation animation, const QString &name);
    void testimonyChanged(bool isRecording);
    void moderatorCalled(const QString &text);
    void noticeReceived(const QString &text);
    // Another look that the server asks for; empty for none.
    void subthemeWanted(const QString &name);
    // Whether the server takes nothing from this player.
    void mutedChanged(bool isMuted);

private:
    PlayerSession() = default;

    void handle(const ao2::DONE &packet);
    void handle(const ao2::CharsCheck &packet);
    void handle(const ao2::SM &packet);
    void handle(const ao2::FM &packet);
    void handle(const ao2::FA &packet);
    void handle(const ao2::ARUP &packet);
    void handle(const ao2::LE &packet);
    void handle(const ao2::HPToClient &packet);
    void handle(const ao2::BN &packet);
    void handle(const ao2::MCToClient &packet);
    void handle(const ao2::RTToClient &packet);
    void handle(const ao2::TI &packet);
    void handle(const ao2::PV &packet);
    void handle(const ao2::JD &packet);
    void handle(const ao2::SP &packet);
    void handle(const ao2::SD &packet);
    void handle(const ao2::MSToClient &packet);
    void handle(const ao2::MEXToClient &packet);
    void handle(const ao2::PGS &packet);
    void handle(const ao2::PGToClient &packet);
    void handle(const ao2::PGI &packet);
    void handle(const ao2::CTToClient &packet);
    void handle(const ao2::CMLToClient &packet);
    void handle(const ao2::STLToClient &packet);
    void handle(const ao2::ZZToClient &packet);
    void handle(const ao2::BB &packet);
    void handle(const ao2::MU &packet);
    void handle(const ao2::UM &packet);
    void handle(const ao2::ST &packet);
    // For packets of the old way to load, and those without anyone to use them yet.
    template<typename Packet> void handle(const Packet &packet);

    void send(ao2::PacketToServer packet, protocol::LegacyFields legacy = {});
    void setAreas(const QStringList &names);
    void setMusic(const QStringList &music);
    void setTestimony(bool isRecording);
    // For a character, or for everyone.
    void setMuted(int characterId, bool isMuted);

    int m_number = 0;
    std::shared_ptr<const ServerDetails> m_server = std::make_shared<const ServerDetails>();
    std::optional<int> m_characterId;
    QList<Area> m_areas;
    QStringList m_music;
    QList<SettingPage> m_settingPages;
    ServerClocks m_clocks;
    bool m_recordsTestimony = false;
    // They belong to the message that comes right after them.
    std::optional<ao2::MEXToClient> m_extras;
    std::optional<PairScene> m_scene;
};

} // namespace ao::courtroom
