#pragma once

#include "courtroom/playersession.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QTimer>

#include <chrono>
#include <deque>
#include <map>
#include <memory>
#include <optional>
#include <string>
#include <vector>

namespace ao::courtroom {

// One connection to a server: joins it, and keeps what is the same for all of its players. Everything else goes to
// the player it is for.
// It is moved to the courtroom thread and used once per connection; other threads use it only through queued
// signals and slots.
class ServerSession : public QObject
{
    Q_OBJECT

public:
    // As often as AO2-Client.
    static constexpr std::chrono::seconds defaultPingInterval{45};

    // The connection belongs to its first player and ends with it.
    ServerSession(const std::string &hardwareId, const std::shared_ptr<PlayerSession> &firstPlayer,
                  std::chrono::milliseconds pingInterval = defaultPingInterval);

public Q_SLOTS:
    void receive(const ao::protocol::ReceivedPacket &packet);
    // The player hears from the server as soon as it agrees, or is refused.
    void addPlayer(const std::shared_ptr<ao::courtroom::PlayerSession> &player);
    void removePlayer(const std::shared_ptr<ao::courtroom::PlayerSession> &player);

    // The connection is gone. Players that still wait for an answer are refused.
    void end(const QString &error);

Q_SIGNALS:
    void packetReady(const ao::protocol::OutgoingPacket &packet);
    void closeRequested();
    void ended(const QString &error);

    void assetAddressChanged(const std::string &address);
    void charactersChanged(const QList<ao::courtroom::Character> &characters);
    void playersChanged(const QList<ao::courtroom::Player> &players);
    // A login counts for all players of the connection.
    void moderatorStateChanged(aolib::AuthState state);
    void removed(ao::courtroom::RemovalKind kind, const std::string &reason);

private Q_SLOTS:
    void ping();

private:
    struct Member
    {
        // The server's number for it; nothing for the first player, whose packets carry no number.
        std::optional<int> mark;
        std::shared_ptr<PlayerSession> player;
    };

    // What is for the players and not handled here.
    template<typename Packet> void handle(const Packet &packet);
    void handle(const aolib::decryptor &packet);
    void handle(const aolib::IDToClient &packet);
    void handle(const aolib::FL &packet);
    void handle(const aolib::PN &packet);
    void handle(const aolib::ASS &packet);
    void handle(const aolib::SI &packet);
    void handle(const aolib::SC &packet);
    void handle(const aolib::SM &packet);
    void handle(const aolib::PR &packet);
    void handle(const aolib::PU &packet);
    void handle(aolib::TI packet);
    void handle(const aolib::CHECK &packet);
    void handle(const aolib::AUTH &packet);
    void handle(const aolib::CTToClient &packet);
    void handle(const aolib::KK &packet);
    void handle(const aolib::KB &packet);
    void handle(const aolib::BD &packet);
    void handle(const protocol::AddPlayerAnswer &packet);

    template<typename Packet> void send(Packet packet);
    void passOn(const protocol::ServerPacket &packet);
    void admit(std::optional<int> mark, const std::shared_ptr<PlayerSession> &player);
    void announcePlayers();
    void replaceDetails(ServerDetails details);

    std::shared_ptr<const ServerDetails> m_details;
    bool m_hasJoined = false;
    // From the server's greeting; also the mark of the first player once there are others.
    int m_firstNumber = 0;
    std::vector<Member> m_members;
    // The server answers in the order it was asked.
    std::deque<std::shared_ptr<PlayerSession>> m_waiting;
    // Whom the packet at hand is for; nothing for everyone.
    std::optional<int> m_recipient;

    QList<Character> m_characters;
    std::map<int, Player> m_players;

    QTimer m_pingTimer{this};
    std::optional<ServerClock::Clock::time_point> m_pingTime;
    // From a ping to its answer.
    std::chrono::milliseconds m_roundTrip{0};
};

} // namespace ao::courtroom
