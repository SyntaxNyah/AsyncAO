#pragma once

#include "courtroom/serverfeatures.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QTimer>

#include <array>
#include <chrono>
#include <map>
#include <optional>
#include <string>

namespace ao::courtroom {

// Joins a server and keeps what it tells about itself: characters, areas, players, evidence, clocks and so on.
// It is moved to the courtroom thread and used once per connection; other threads use it only through queued
// signals and slots.
class Session : public QObject
{
    Q_OBJECT

public:
    // As often as AO2-Client.
    static constexpr std::chrono::seconds defaultPingInterval{45};

    // The hardware ID is how a server recognises a banned player; it differs from server to server.
    explicit Session(std::string hardwareId, std::chrono::milliseconds pingInterval = defaultPingInterval);

public Q_SLOTS:
    void receive(const ao::protocol::ServerPacket &packet);

    void pickCharacter(int characterId);
    void sendOoc(const std::string &name, const std::string &text);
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
    void packetReady(const ao::protocol::OutgoingPacket &packet);

    // Everything needed to pick a character is there.
    void ready();
    void assetAddressChanged(const std::string &address);
    void charactersChanged(const QList<ao::courtroom::Character> &characters);
    void areasChanged(const QList<ao::courtroom::Area> &areas);
    void musicListChanged(const QList<std::string> &music);
    void playersChanged(const QList<ao::courtroom::Player> &players);
    void evidenceChanged(const QList<aolib::LEEvidenceItem> &evidence);
    void clockChanged(int index, const ao::courtroom::ServerClock &clock);
    void healthChanged(aolib::PenaltyBar bar, int value);
    void backgroundChanged(const ao::courtroom::Background &background);
    void songChanged(const ao::courtroom::Song &song);

    void characterPicked(int characterId);
    void positionForced(const std::string &position);
    void judgeControlsChanged(aolib::JudgeState state);
    void moderatorStateChanged(aolib::AuthState state);

    void oocReceived(const std::string &name, const std::string &text, bool isFromServer);
    void animationPlayed(aolib::RTAnimation animation, const std::string &name);
    void testimonyChanged(bool isRecording);
    void moderatorCalled(const std::string &text);
    void noticeReceived(const std::string &text);
    void caseAnnounced(const aolib::CASEAToClient &announcement);
    void removed(ao::courtroom::RemovalKind kind, const std::string &reason);

private Q_SLOTS:
    void ping();

private:
    enum class Phase {
        Greeting,
        Loading,
        Ready,
    };

    void handle(const aolib::decryptor &packet);
    void handle(const aolib::IDToClient &packet);
    void handle(const aolib::FL &packet);
    void handle(const aolib::PN &packet);
    void handle(const aolib::ASS &packet);
    void handle(const aolib::SI &packet);
    void handle(const aolib::SC &packet);
    void handle(const aolib::CharsCheck &packet);
    void handle(const aolib::SM &packet);
    void handle(const aolib::FM &packet);
    void handle(const aolib::FA &packet);
    void handle(const aolib::DONE &packet);
    void handle(const aolib::PV &packet);
    void handle(const aolib::PR &packet);
    void handle(const aolib::PU &packet);
    void handle(const aolib::ARUP &packet);
    void handle(const aolib::LE &packet);
    void handle(const aolib::TI &packet);
    void handle(const aolib::CHECK &packet);
    void handle(const aolib::HPToClient &packet);
    void handle(const aolib::BN &packet);
    void handle(const aolib::MCToClient &packet);
    void handle(const aolib::RTToClient &packet);
    void handle(const aolib::JD &packet);
    void handle(const aolib::SP &packet);
    void handle(const aolib::AUTH &packet);
    void handle(const aolib::CTToClient &packet);
    void handle(const aolib::ZZToClient &packet);
    void handle(const aolib::BB &packet);
    void handle(const aolib::CASEAToClient &packet);
    void handle(const aolib::KK &packet);
    void handle(const aolib::KB &packet);
    void handle(const aolib::BD &packet);
    // For packets of the old way to load, and those without anyone to use them yet.
    template<typename Packet> void handle(const Packet &packet);

    template<typename Packet> void send(Packet packet);
    void setAreas(const std::vector<std::string> &names);
    void announcePlayers();
    void setTestimony(bool isRecording);

    std::string m_hardwareId;
    Phase m_phase = Phase::Greeting;
    int m_playerId = 0;
    std::optional<int> m_characterId;
    ServerFeatures m_features;

    QList<Character> m_characters;
    QList<Area> m_areas;
    std::map<int, Player> m_players;
    // AO2-Client has as many.
    static constexpr std::size_t clockCount = 5;
    std::array<ServerClock, clockCount> m_clocks;
    bool m_recordsTestimony = false;

    QTimer m_pingTimer{this};
    std::optional<ServerClock::Clock::time_point> m_pingTime;
    // From a ping to its answer.
    std::chrono::milliseconds m_roundTrip{0};
};

} // namespace ao::courtroom
