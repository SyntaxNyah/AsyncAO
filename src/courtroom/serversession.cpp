// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serversession.h"

#include <QByteArray>
#include <QLoggingCategory>

#include <algorithm>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcServer, "ao.courtroom.server", QtInfoMsg)

} // namespace

ServerSession::ServerSession(const QString &hardwareId, const std::shared_ptr<PlayerSession> &firstPlayer,
                             std::chrono::milliseconds pingInterval, std::chrono::milliseconds answerTime)
    : m_details(std::make_shared<const ServerDetails>(
          ServerDetails{.hardwareId = hardwareId, .features = {}, .characterCount = 0}))
{
    m_pingTimer.setInterval(pingInterval);
    connect(&m_pingTimer, &QTimer::timeout, this, &ServerSession::ping);
    m_answerTimer.setSingleShot(true);
    m_answerTimer.setInterval(answerTime);
    connect(&m_answerTimer, &QTimer::timeout, this, [this] { end(tr("The server stopped answering.")); });
    connectPlayer(std::nullopt, firstPlayer);
}

void ServerSession::receive(const protocol::ReceivedPacket &packet)
{
    // Whatever it says, it is still there.
    m_answerTimer.stop();
    m_recipient = packet.player;
    Q_EMIT received(packet);
    std::visit([this](const auto &received) { handle(received); }, packet.packet);
}

template<typename Packet> void ServerSession::handle(const Packet &packet)
{
    passOn(packet);
}

void ServerSession::passOn(const ao2::PacketToClient &packet)
{
    for (const Member &member : m_members) {
        if (!m_recipient || *m_recipient == member.mark.value_or(m_firstNumber)) {
            member.player->receive(packet);
        }
    }
}

void ServerSession::send(ao2::PacketToServer packet)
{
    Q_EMIT packetReady({.player = {}, .packet = std::move(packet), .legacy = {}});
}

// Several players.

void ServerSession::connectPlayer(std::optional<int> mark, const std::shared_ptr<PlayerSession> &player)
{
    m_members.push_back({.mark = mark, .player = player});
    player->setServer(mark.value_or(m_firstNumber), m_details);
    connect(player.get(), &PlayerSession::packetReady, this, [this, mark](const protocol::OutgoingPacket &packet) {
        protocol::OutgoingPacket marked = packet;
        marked.player = mark;
        Q_EMIT packetReady(marked);
    });
}

void ServerSession::addPlayer(const std::shared_ptr<PlayerSession> &player)
{
    if (!m_details->features.has(feature::severalPlayers)) {
        Q_EMIT player->refused(tr("This server allows only one player per connection."));
        return;
    }
    m_waiting.push_back(player);
    send(ao2::APToServer());
}

void ServerSession::handle(const ao2::APToClient &packet)
{
    if (m_waiting.empty()) {
        qCWarning(lcServer) << "the server added a player that nobody asked for";
        return;
    }
    const std::shared_ptr<PlayerSession> player = m_waiting.front();
    m_waiting.pop_front();
    const bool isAdmitted = packet.player_id >= 0;
    if (player == nullptr) {
        if (isAdmitted) {
            Q_EMIT packetReady({.player = packet.player_id, .packet = ao2::RP(), .legacy = {}});
        }
    } else if (isAdmitted) {
        connectPlayer(packet.player_id, player);
        // The server sends these lists only once for a connection.
        player->copyLists(*m_members.front().player);
    } else {
        Q_EMIT player->refused(packet.refusal);
    }
}

void ServerSession::removePlayer(const std::shared_ptr<PlayerSession> &player)
{
    const auto member = std::ranges::find(m_members, player, &Member::player);
    if (member == m_members.end()) {
        std::ranges::replace(m_waiting, player, nullptr);
        return;
    }
    if (!member->mark) {
        Q_EMIT closeRequested();
        return;
    }
    Q_EMIT packetReady({.player = member->mark, .packet = ao2::RP(), .legacy = {}});
    disconnect(player.get(), nullptr, this, nullptr);
    m_members.erase(member);
}

void ServerSession::end(const QString &error)
{
    if (std::exchange(m_hasEnded, true)) {
        return;
    }
    m_pingTimer.stop();
    m_answerTimer.stop();
    m_waiting.clear();
    Q_EMIT ended(error);
}

// Joining a server, in the order of AO2-Client: every answer makes the server send the next part.

void ServerSession::handle(const ao2::decryptor & /*packet*/)
{
    send(ao2::HI{.hdid = m_details->hardwareId, .extras = {}});
}

void ServerSession::handle(const ao2::IDToClient &packet)
{
    m_firstNumber = packet.player_id;
    m_members.front().player->setServer(m_firstNumber, m_details);
    qCInfo(lcServer) << "server software" << packet.software << packet.version;

    // Servers read the start of the version as the AO2 version whose features the client has.
    send(ao2::IDToServer{.software = u"AsyncAO"_s, .version = u"2.11.0-asyncao"_s, .extras = {}});
    m_pingTimer.start();
}

void ServerSession::handle(const ao2::FL &packet)
{
    replaceDetails({.hardwareId = m_details->hardwareId,
                    .features = ServerFeatures(packet.features),
                    .characterCount = m_details->characterCount});
    if (m_details->features.loginMethod() == LoginMethod::Unsupported) {
        qCWarning(lcServer) << "no known way to log in, or more than one:" << packet.features;
    }
    Q_EMIT featuresChanged(m_details->features);
}

void ServerSession::replaceDetails(ServerDetails details)
{
    m_details = std::make_shared<const ServerDetails>(std::move(details));
    for (const Member &member : m_members) {
        member.player->setServer(member.mark.value_or(m_firstNumber), m_details);
    }
}

void ServerSession::handle(const ao2::PN & /*packet*/)
{
    // Servers wait for this request before they send anything, and repeat PN whenever someone joins.
    if (!m_hasJoined) {
        send(ao2::askchaa());
    }
}

void ServerSession::handle(const ao2::ASS &packet)
{
    Q_EMIT assetAddressChanged(QString::fromUtf8(QByteArray::fromPercentEncoding(packet.asset_url.toUtf8())));
}

void ServerSession::handle(const ao2::SI & /*packet*/)
{
    m_hasJoined = true;
    m_characters.clear();
    replaceDetails({.hardwareId = m_details->hardwareId, .features = m_details->features, .characterCount = 0});
    send(ao2::RC());
}

void ServerSession::handle(const ao2::SC &packet)
{
    for (const ao2::SCCharDataItem &item : packet.char_data) {
        m_characters.append(Character{.name = item.name, .description = item.desc});
    }
    replaceDetails({.hardwareId = m_details->hardwareId,
                    .features = m_details->features,
                    .characterCount = static_cast<int>(m_characters.size())});
    Q_EMIT charactersChanged(m_characters);
    send(ao2::RM());
}

void ServerSession::handle(const ao2::SM &packet)
{
    passOn(packet);
    send(ao2::RD());
}

// Everyone on the server.

void ServerSession::handle(const ao2::PR &packet)
{
    if (packet.type == ao2::PlayerListUpdate::remove) {
        m_players.erase(packet.id);
    } else {
        m_players[packet.id].id = packet.id;
    }
    announcePlayers();
}

void ServerSession::handle(const ao2::PU &packet)
{
    // This can come before the packet that adds the player.
    PlayerInfo &player = m_players[packet.id];
    player.id = packet.id;
    switch (packet.type) {
    case ao2::PlayerDataType::ooc_name:
        player.oocName = packet.data;
        break;
    case ao2::PlayerDataType::char_name:
        player.character = packet.data;
        break;
    case ao2::PlayerDataType::showname:
        player.showname = packet.data;
        break;
    case ao2::PlayerDataType::area_id:
        player.areaId = packet.data.toInt();
        break;
    case ao2::PlayerDataType::ipid:
        player.ipid = packet.data;
        break;
    }
    announcePlayers();
}

void ServerSession::announcePlayers()
{
    QList<PlayerInfo> players;
    std::ranges::transform(m_players, std::back_inserter(players), &std::pair<const int, PlayerInfo>::second);
    Q_EMIT playersChanged(players);
}

// What counts for the whole connection.

void ServerSession::handle(const ao2::AUTH &packet)
{
    if (m_details->features.has(feature::authPacket)) {
        Q_EMIT moderatorStateChanged(packet.auth_state);
    }
}

void ServerSession::handle(const ao2::CTToClient &packet)
{
    passOn(packet);
    // How servers without AUTH confirm a login.
    if (!m_details->features.has(feature::authPacket) && packet.message == u"Logged in as a moderator.") {
        Q_EMIT moderatorStateChanged(ao2::AuthState::success);
    }
}

void ServerSession::handle(const ao2::KK &packet)
{
    Q_EMIT removed(RemovalKind::Kicked, packet.reason);
}

void ServerSession::handle(const ao2::KB &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

void ServerSession::handle(const ao2::BD &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

// Staying connected.

void ServerSession::ping()
{
    m_pingTime = ServerClock::Clock::now();
    send(ao2::CH{.char_id = m_members.front().player->characterId(), .extras = {}});
    // Some servers never answer.
    if (m_answersPings && !m_answerTimer.isActive()) {
        m_answerTimer.start();
    }
}

void ServerSession::handle(const ao2::CHECK & /*packet*/)
{
    m_answersPings = true;
    const auto pingTime = std::exchange(m_pingTime, std::nullopt);
    if (!pingTime) {
        return;
    }
    // A computer that slept in between would seem to be hours away.
    constexpr std::chrono::seconds longestRoundTrip{2};
    const auto time = ServerClock::Clock::now() - *pingTime;
    if (time <= longestRoundTrip) {
        m_roundTrip = std::chrono::duration_cast<std::chrono::milliseconds>(time);
    }
}

void ServerSession::handle(ao2::TI packet)
{
    if (packet.command == ao2::TimerCommand::start && packet.time > 0) {
        // The packet was on its way for half of the time that a ping and its answer take.
        packet.time = std::max(1, packet.time - static_cast<int>(m_roundTrip.count() / 2));
    }
    passOn(packet);
}

} // namespace ao::courtroom

#include "moc_serversession.cpp"
