// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/playersession.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QTimer>

#include <chrono>
#include <deque>
#include <map>
#include <memory>
#include <optional>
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
    static constexpr std::chrono::seconds defaultAnswerTime{15};

    // The connection belongs to its first player and ends with it.
    ServerSession(const QString &hardwareId, const std::shared_ptr<PlayerSession> &firstPlayer,
                  std::chrono::milliseconds pingInterval = defaultPingInterval,
                  std::chrono::milliseconds answerTime = defaultAnswerTime);

public Q_SLOTS:
    void receive(const ao::protocol::ReceivedPacket &packet);
    // The player hears from the server as soon as it agrees, or is refused.
    void addPlayer(const std::shared_ptr<ao::courtroom::PlayerSession> &player);
    void removePlayer(const std::shared_ptr<ao::courtroom::PlayerSession> &player);

    // The connection is gone, for all of its players. Only the first call counts.
    void end(const QString &error);

Q_SIGNALS:
    // Sent before any other signal about the packet.
    void received(const ao::protocol::ReceivedPacket &packet);
    void packetReady(const ao::protocol::OutgoingPacket &packet);
    void closeRequested();
    void ended(const QString &error);

    void assetAddressChanged(const QString &address);
    void featuresChanged(const ao::courtroom::ServerFeatures &features);
    void charactersChanged(const QList<ao::courtroom::Character> &characters);
    void playersChanged(const QList<ao::courtroom::PlayerInfo> &players);
    // A login counts for all players of the connection.
    void moderatorStateChanged(ao2::AuthState state);
    void removed(ao::courtroom::RemovalKind kind, const QString &reason);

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
    void handle(const ao2::decryptor &packet);
    void handle(const ao2::IDToClient &packet);
    void handle(const ao2::FL &packet);
    void handle(const ao2::PN &packet);
    void handle(const ao2::ASS &packet);
    void handle(const ao2::SI &packet);
    void handle(const ao2::SC &packet);
    void handle(const ao2::SM &packet);
    void handle(const ao2::PR &packet);
    void handle(const ao2::PU &packet);
    void handle(ao2::TI packet);
    void handle(const ao2::CHECK &packet);
    void handle(const ao2::AUTH &packet);
    void handle(const ao2::CTToClient &packet);
    void handle(const ao2::KK &packet);
    void handle(const ao2::KB &packet);
    void handle(const ao2::BD &packet);
    void handle(const ao2::APToClient &packet);

    void send(ao2::PacketToServer packet);
    void passOn(const ao2::PacketToClient &packet);
    void connectPlayer(std::optional<int> mark, const std::shared_ptr<PlayerSession> &player);
    void announcePlayers();
    void replaceDetails(ServerDetails details);

    std::shared_ptr<const ServerDetails> m_details;
    bool m_hasJoined = false;
    // From the server's greeting; also the mark of the first player once there are others.
    int m_firstNumber = 0;
    std::vector<Member> m_members;
    // The server answers in the order it was asked. Null for one that does not want to join any more.
    std::deque<std::shared_ptr<PlayerSession>> m_waiting;
    // Whom the packet at hand is for; nothing for everyone.
    std::optional<int> m_recipient;

    QList<Character> m_characters;
    std::map<int, PlayerInfo> m_players;

    QTimer m_pingTimer{this};
    // A network that is gone can take minutes to say so.
    QTimer m_answerTimer{this};
    bool m_answersPings = false;
    bool m_hasEnded = false;
    std::optional<ServerClock::Clock::time_point> m_pingTime;
    // The time from a ping to its answer.
    std::chrono::milliseconds m_roundTrip{0};
};

} // namespace ao::courtroom
