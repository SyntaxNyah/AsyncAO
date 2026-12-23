#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/serverfeatures.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QThread>

#include <array>
#include <memory>
#include <optional>
#include <string>

namespace ao::courtroom {

// What every player on a connection has to know about it. It is replaced, never changed.
struct ServerDetails
{
    // How a server recognises a banned player; it differs from server to server.
    std::string hardwareId;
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
    void receive(const protocol::ServerPacket &packet);
    [[nodiscard]] int characterId() const;

public Q_SLOTS:
    void pickCharacter(int characterId);
    void sendOoc(const std::string &name, const std::string &text);
    void sendChatMessage(const ao::courtroom::OutgoingChatMessage &message);
    void goToArea(const std::string &area);
    void playSong(const std::string &track, const std::string &showname, const aolib::MusicEffects &effects);
    void callModerator(const std::string &reason);
    void setHealth(aolib::PenaltyBar bar, int value);
    // The name is only for animations of a server's own.
    void playAnimation(aolib::RTAnimation animation, const std::string &name);
    void addEvidence(const aolib::LEEvidenceItem &item);
    void editEvidence(int index, const aolib::LEEvidenceItem &item);
    void removeEvidence(int index);

Q_SIGNALS:
    void packetReady(const std::shared_ptr<const aolib::Outgoing> &packet);

    // Everything needed to pick a character is there.
    void ready();
    // The server does not want this player.
    void refused(const std::string &reason);

    // One for each character of the server.
    void takenCharactersChanged(const QList<bool> &isTaken);
    void areasChanged(const QList<ao::courtroom::Area> &areas);
    void musicListChanged(const QList<std::string> &music);
    void evidenceChanged(const QList<aolib::LEEvidenceItem> &evidence);
    void clockChanged(int index, const ao::courtroom::ServerClock &clock);
    void healthChanged(aolib::PenaltyBar bar, int value);
    void backgroundChanged(const ao::courtroom::Background &background);
    void songChanged(const ao::courtroom::Song &song);

    void characterPicked(int characterId);
    void positionForced(const std::string &position);
    void judgeControlsChanged(aolib::JudgeState state);

    // Shared, as a message can be long and more than one place wants it.
    void chatMessageReceived(const std::shared_ptr<const ao::courtroom::ChatMessage> &message);
    void oocReceived(const std::string &name, const std::string &text, bool isFromServer);
    void animationPlayed(aolib::RTAnimation animation, const std::string &name);
    void testimonyChanged(bool isRecording);
    void moderatorCalled(const std::string &text);
    void noticeReceived(const std::string &text);
    void caseAnnounced(const aolib::CASEAToClient &announcement);

private:
    PlayerSession() = default;

    void handle(const aolib::DONE &packet);
    void handle(const aolib::CharsCheck &packet);
    void handle(const aolib::SM &packet);
    void handle(const aolib::FM &packet);
    void handle(const aolib::FA &packet);
    void handle(const aolib::ARUP &packet);
    void handle(const aolib::LE &packet);
    void handle(const aolib::HPToClient &packet);
    void handle(const aolib::BN &packet);
    void handle(const aolib::MCToClient &packet);
    void handle(const aolib::RTToClient &packet);
    void handle(const aolib::TI &packet);
    void handle(const aolib::PV &packet);
    void handle(const aolib::JD &packet);
    void handle(const aolib::SP &packet);
    void handle(const aolib::MSToClient &packet);
    void handle(const aolib::CTToClient &packet);
    void handle(const aolib::ZZToClient &packet);
    void handle(const aolib::BB &packet);
    void handle(const aolib::CASEAToClient &packet);
    // For packets of the old way to load, and those without anyone to use them yet.
    template<typename Packet> void handle(const Packet &packet);

    template<typename Packet> void send(Packet packet);
    void setAreas(const std::vector<std::string> &names);
    void setTestimony(bool isRecording);

    int m_number = 0;
    std::shared_ptr<const ServerDetails> m_server = std::make_shared<const ServerDetails>();
    std::optional<int> m_characterId;
    QList<Area> m_areas;
    // AO2-Client has as many.
    static constexpr std::size_t clockCount = 5;
    std::array<ServerClock, clockCount> m_clocks;
    bool m_recordsTestimony = false;
};

} // namespace ao::courtroom
