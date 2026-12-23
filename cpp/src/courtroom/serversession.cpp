#include "courtroom/serversession.h"

#include <QByteArray>
#include <QLoggingCategory>

#include <algorithm>
#include <utility>

namespace ao::courtroom {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcServer, "ao.courtroom.server", QtInfoMsg)

} // namespace

ServerSession::ServerSession(const std::string &hardwareId, const std::shared_ptr<PlayerSession> &firstPlayer,
                             std::chrono::milliseconds pingInterval)
    : m_details(std::make_shared<const ServerDetails>(
          ServerDetails{.hardwareId = hardwareId, .features = {}, .characterCount = 0}))
{
    m_pingTimer.setInterval(pingInterval);
    connect(&m_pingTimer, &QTimer::timeout, this, &ServerSession::ping);
    admit(std::nullopt, firstPlayer);
}

void ServerSession::receive(const protocol::ReceivedPacket &packet)
{
    m_recipient = packet.player;
    std::visit([this](const auto &received) { handle(received); }, packet.packet);
}

template<typename Packet> void ServerSession::handle(const Packet &packet)
{
    passOn(packet);
}

void ServerSession::passOn(const protocol::ServerPacket &packet)
{
    for (const Member &member : m_members) {
        if (!m_recipient || *m_recipient == member.mark.value_or(m_firstNumber)) {
            member.player->receive(packet);
        }
    }
}

template<typename Packet> void ServerSession::send(Packet packet)
{
    Q_EMIT packetReady({.player = {}, .packet = std::make_shared<const Packet>(std::move(packet))});
}

// Several players.

void ServerSession::admit(std::optional<int> mark, const std::shared_ptr<PlayerSession> &player)
{
    m_members.push_back({.mark = mark, .player = player});
    player->setServer(mark.value_or(m_firstNumber), m_details);
    connect(player.get(), &PlayerSession::packetReady, this,
            [this, mark](const std::shared_ptr<const aolib::Outgoing> &packet) {
                Q_EMIT packetReady({.player = mark, .packet = packet});
            });
}

void ServerSession::addPlayer(const std::shared_ptr<PlayerSession> &player)
{
    if (!m_details->features.has(feature::severalPlayers)) {
        Q_EMIT player->refused("This server allows only one player per connection.");
        return;
    }
    m_waiting.push_back(player);
    Q_EMIT packetReady({.player = {}, .packet = protocol::AddPlayer()});
}

void ServerSession::handle(const protocol::AddPlayerAnswer &packet)
{
    if (m_waiting.empty()) {
        qCWarning(lcServer) << "the server added a player that nobody asked for";
        return;
    }
    const std::shared_ptr<PlayerSession> player = m_waiting.front();
    m_waiting.pop_front();
    if (packet.player) {
        admit(packet.player, player);
    } else {
        Q_EMIT player->refused(packet.refusal);
    }
}

void ServerSession::removePlayer(const std::shared_ptr<PlayerSession> &player)
{
    const auto member = std::ranges::find(m_members, player, &Member::player);
    if (member == m_members.end()) {
        return;
    }
    if (!member->mark) {
        Q_EMIT closeRequested();
        return;
    }
    Q_EMIT packetReady({.player = member->mark, .packet = protocol::RemovePlayer()});
    disconnect(player.get(), nullptr, this, nullptr);
    m_members.erase(member);
}

void ServerSession::end(const QString &error)
{
    m_pingTimer.stop();
    for (const std::shared_ptr<PlayerSession> &player : std::exchange(m_waiting, {})) {
        Q_EMIT player->refused("The connection to the server ended.");
    }
    Q_EMIT ended(error);
}

// Joining a server, in the order of AO2-Client: every answer makes the server send the next part.

void ServerSession::handle(const aolib::decryptor & /*packet*/)
{
    aolib::HI hello;
    hello.hdid = m_details->hardwareId;
    send(hello);
}

void ServerSession::handle(const aolib::IDToClient &packet)
{
    m_firstNumber = packet.player_id;
    m_members.front().player->setServer(m_firstNumber, m_details);
    qCInfo(lcServer) << "server software" << packet.software << packet.version;

    aolib::IDToServer client;
    // Servers read the start of the version as the AO2 version whose features the client has.
    client.software = "AsyncAO";
    client.version = "2.11.0-asyncao";
    send(client);
    m_pingTimer.start();
}

void ServerSession::handle(const aolib::FL &packet)
{
    replaceDetails({.hardwareId = m_details->hardwareId,
                    .features = ServerFeatures(packet.features),
                    .characterCount = m_details->characterCount});
}

void ServerSession::replaceDetails(ServerDetails details)
{
    m_details = std::make_shared<const ServerDetails>(std::move(details));
    for (const Member &member : m_members) {
        member.player->setServer(member.mark.value_or(m_firstNumber), m_details);
    }
}

void ServerSession::handle(const aolib::PN & /*packet*/)
{
    // Servers wait for this request before they send anything, and repeat PN whenever someone joins.
    if (!m_hasJoined) {
        send(aolib::askchaa());
    }
}

void ServerSession::handle(const aolib::ASS &packet)
{
    const QByteArray address = QByteArray::fromPercentEncoding(QByteArray::fromStdString(packet.asset_url));
    Q_EMIT assetAddressChanged(address.toStdString());
}

void ServerSession::handle(const aolib::SI & /*packet*/)
{
    m_hasJoined = true;
    m_characters.clear();
    replaceDetails({.hardwareId = m_details->hardwareId, .features = m_details->features, .characterCount = 0});
    send(aolib::RC());
}

void ServerSession::handle(const aolib::SC &packet)
{
    for (const aolib::SCCharDataItem &item : packet.char_data) {
        m_characters.append(Character{.name = item.name, .description = item.desc});
    }
    replaceDetails({.hardwareId = m_details->hardwareId,
                    .features = m_details->features,
                    .characterCount = static_cast<int>(m_characters.size())});
    Q_EMIT charactersChanged(m_characters);
    send(aolib::RM());
}

void ServerSession::handle(const aolib::SM &packet)
{
    passOn(packet);
    send(aolib::RD());
}

// Everyone on the server.

void ServerSession::handle(const aolib::PR &packet)
{
    if (packet.type == aolib::PlayerListUpdate::remove) {
        m_players.erase(packet.id);
    } else {
        m_players[packet.id].id = packet.id;
    }
    announcePlayers();
}

void ServerSession::handle(const aolib::PU &packet)
{
    // This can come before the packet that adds the player.
    Player &player = m_players[packet.id];
    player.id = packet.id;
    switch (packet.type) {
    case aolib::PlayerDataType::ooc_name:
        player.oocName = packet.data;
        break;
    case aolib::PlayerDataType::char_name:
        player.character = packet.data;
        break;
    case aolib::PlayerDataType::showname:
        player.showname = packet.data;
        break;
    case aolib::PlayerDataType::area_id:
        player.areaId = QByteArray::fromStdString(packet.data).toInt();
        break;
    case aolib::PlayerDataType::ipid:
        player.ipid = packet.data;
        break;
    }
    announcePlayers();
}

void ServerSession::announcePlayers()
{
    QList<Player> players;
    std::ranges::transform(m_players, std::back_inserter(players), &std::pair<const int, Player>::second);
    Q_EMIT playersChanged(players);
}

// What counts for the whole connection.

void ServerSession::handle(const aolib::AUTH &packet)
{
    if (m_details->features.has(feature::authPacket)) {
        Q_EMIT moderatorStateChanged(packet.auth_state);
    }
}

void ServerSession::handle(const aolib::CTToClient &packet)
{
    passOn(packet);
    // How servers without AUTH confirm a login.
    if (!m_details->features.has(feature::authPacket) && packet.message == "Logged in as a moderator.") {
        Q_EMIT moderatorStateChanged(aolib::AuthState::success);
    }
}

void ServerSession::handle(const aolib::KK &packet)
{
    Q_EMIT removed(RemovalKind::Kicked, packet.reason);
}

void ServerSession::handle(const aolib::KB &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

void ServerSession::handle(const aolib::BD &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

// Staying connected.

void ServerSession::ping()
{
    aolib::CH ping;
    ping.char_id = m_members.front().player->characterId();
    m_pingTime = ServerClock::Clock::now();
    send(ping);
}

void ServerSession::handle(const aolib::CHECK & /*packet*/)
{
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

void ServerSession::handle(aolib::TI packet)
{
    if (packet.command == aolib::TimerCommand::start && packet.time > 0) {
        // The packet was on its way for half of the time that a ping and its answer take.
        packet.time = std::max(1, packet.time - static_cast<int>(m_roundTrip.count() / 2));
    }
    passOn(packet);
}

} // namespace ao::courtroom

#include "moc_serversession.cpp"
