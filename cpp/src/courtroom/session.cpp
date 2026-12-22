#include "courtroom/session.h"

#include <QByteArray>
#include <QLoggingCategory>
#include <QString>

#include <algorithm>
#include <memory>
#include <utility>
#include <vector>

namespace ao::courtroom {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSession, "ao.courtroom.session", QtInfoMsg)

constexpr int highestHealth = 10;
// AO2-Client's number for "no character".
constexpr int noCharacter = -1;

std::string trimmed(const std::string &text)
{
    return QByteArray::fromStdString(text).trimmed().toStdString();
}

bool startsWith(const std::string &text, QLatin1StringView start)
{
    return QString::fromStdString(text).startsWith(start, Qt::CaseInsensitive);
}

bool isWebAddress(const std::string &track)
{
    return startsWith(track, QLatin1StringView("http://")) || startsWith(track, QLatin1StringView("https://"));
}

// Older servers count the fields of a packet, so it only gets as many as AO2-Client would send.
template<typename Packet> struct Shortened : Packet
{
    std::size_t fieldCount = 0;

    [[nodiscard]] std::vector<std::string> args() const override
    {
        std::vector<std::string> fields = Packet::args();
        fields.resize(std::min(fields.size(), fieldCount));
        return fields;
    }
};

} // namespace

Session::Session(std::string hardwareId, std::chrono::milliseconds pingInterval) : m_hardwareId(std::move(hardwareId))
{
    m_pingTimer.setInterval(pingInterval);
    connect(&m_pingTimer, &QTimer::timeout, this, &Session::ping);
}

void Session::receive(const protocol::ServerPacket &packet)
{
    std::visit([this](const auto &received) { handle(received); }, packet);
}

template<typename Packet> void Session::handle(const Packet &packet)
{
    qCDebug(lcSession) << "ignored" << packet.header();
}

template<typename Packet> void Session::send(Packet packet)
{
    Q_EMIT packetReady(std::make_shared<const Packet>(std::move(packet)));
}

// Joining a server, in the order of AO2-Client: every answer makes the server send the next part.

void Session::handle(const aolib::decryptor & /*packet*/)
{
    aolib::HI hello;
    hello.hdid = m_hardwareId;
    send(hello);
}

void Session::handle(const aolib::IDToClient &packet)
{
    m_playerId = packet.player_id;
    qCInfo(lcSession) << "server software" << packet.software << packet.version;

    aolib::IDToServer client;
    // Servers read the start of the version as the AO2 version whose features the client has.
    client.software = "AsyncAO";
    client.version = "2.11.0-asyncao";
    send(client);
    m_pingTimer.start();
}

void Session::handle(const aolib::FL &packet)
{
    m_features = ServerFeatures(packet.features);
}

void Session::handle(const aolib::PN & /*packet*/)
{
    // Servers wait for this request before they send anything, and repeat PN whenever someone joins.
    if (m_phase == Phase::Greeting) {
        send(aolib::askchaa());
    }
}

void Session::handle(const aolib::ASS &packet)
{
    const QByteArray address = QByteArray::fromPercentEncoding(QByteArray::fromStdString(packet.asset_url));
    Q_EMIT assetAddressChanged(address.toStdString());
}

void Session::handle(const aolib::SI & /*packet*/)
{
    m_phase = Phase::Loading;
    m_characters.clear();
    send(aolib::RC());
}

void Session::handle(const aolib::SC &packet)
{
    for (const aolib::SCCharDataItem &item : packet.char_data) {
        m_characters.append(Character{.name = item.name, .description = item.desc});
    }
    Q_EMIT charactersChanged(m_characters);
    send(aolib::RM());
}

void Session::handle(const aolib::CharsCheck &packet)
{
    const qsizetype count = std::min(m_characters.size(), static_cast<qsizetype>(packet.taken.size()));
    for (qsizetype i = 0; i < count; ++i) {
        m_characters[i].isTaken = packet.taken.at(static_cast<std::size_t>(i)) == aolib::CharAvailability::taken;
    }
    Q_EMIT charactersChanged(m_characters);
}

void Session::handle(const aolib::SM &packet)
{
    const AreasAndMusic lists = splitAreasAndMusic(packet.music_list);
    setAreas(lists.areas);
    Q_EMIT musicListChanged(QList<std::string>(lists.music.begin(), lists.music.end()));
    send(aolib::RD());
}

void Session::handle(const aolib::DONE & /*packet*/)
{
    m_phase = Phase::Ready;
    Q_EMIT ready();
}

// Lists that change later.

void Session::handle(const aolib::FM &packet)
{
    QList<std::string> music;
    for (const aolib::FMMusicListItem &item : packet.music_list) {
        music.append(item.name);
    }
    Q_EMIT musicListChanged(music);
}

void Session::handle(const aolib::FA &packet)
{
    setAreas(packet.areas);
}

void Session::setAreas(const std::vector<std::string> &names)
{
    m_areas.clear();
    for (const std::string &name : names) {
        Area area;
        area.name = name;
        m_areas.append(area);
    }
    Q_EMIT areasChanged(m_areas);
}

void Session::handle(const aolib::ARUP &packet)
{
    const qsizetype count = std::min(m_areas.size(), static_cast<qsizetype>(packet.update_data.size()));
    for (qsizetype i = 0; i < count; ++i) {
        const std::string &value = packet.update_data.at(static_cast<std::size_t>(i));
        Area &area = m_areas[i];
        switch (packet.update_type) {
        case aolib::AreaUpdateType::player_count: {
            bool isNumber = false;
            const int players = QByteArray::fromStdString(value).toInt(&isNumber);
            area.playerCount = isNumber && players >= 0 ? std::optional(players) : std::nullopt;
            break;
        }
        case aolib::AreaUpdateType::status:
            area.status = value;
            break;
        case aolib::AreaUpdateType::case_manager:
            area.caseManager = value;
            break;
        case aolib::AreaUpdateType::locked:
            area.lock = value;
            break;
        }
    }
    Q_EMIT areasChanged(m_areas);
}

void Session::handle(const aolib::PR &packet)
{
    if (packet.type == aolib::PlayerListUpdate::remove) {
        m_players.erase(packet.id);
    } else {
        m_players[packet.id].id = packet.id;
    }
    announcePlayers();
}

void Session::handle(const aolib::PU &packet)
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
    }
    announcePlayers();
}

void Session::announcePlayers()
{
    QList<Player> players;
    std::ranges::transform(m_players, std::back_inserter(players), &std::pair<const int, Player>::second);
    Q_EMIT playersChanged(players);
}

void Session::handle(const aolib::LE &packet)
{
    Q_EMIT evidenceChanged(QList<aolib::LEEvidenceItem>(packet.evidence.begin(), packet.evidence.end()));
}

// The court.

void Session::handle(const aolib::HPToClient &packet)
{
    Q_EMIT healthChanged(packet.bar, packet.value);
}

void Session::handle(const aolib::BN &packet)
{
    // AO2-Client clears the stage for a background that comes with a position.
    const bool clearsStage = !packet.position.empty();
    if (clearsStage) {
        setTestimony(false);
    }
    Q_EMIT backgroundChanged({.name = packet.background, .position = packet.position, .clearsStage = clearsStage});
}

void Session::handle(const aolib::MCToClient &packet)
{
    // Ambience plays next to the music, and nothing plays it yet.
    if (packet.channel != aolib::MusicChannel::music) {
        return;
    }
    const std::string track = trimmed(packet.name);
    const bool stops = startsWith(track, QLatin1StringView("~stop"));
    // Servers send the name of an area here when someone goes there.
    if (!stops && !isWebAddress(track) && !isAudioFile(track)) {
        return;
    }
    Q_EMIT songChanged({.track = stops ? std::string() : track,
                        .characterId = packet.char_id,
                        .showname = packet.showname,
                        .loops = packet.looping,
                        .effects = packet.effects});
}

void Session::handle(const aolib::RTToClient &packet)
{
    switch (packet.animation) {
    case aolib::RTAnimation::witness_testimony:
        setTestimony(true);
        break;
    case aolib::RTAnimation::end_animation:
        // It only ends the recording and shows nothing.
        setTestimony(false);
        return;
    case aolib::RTAnimation::cross_examination:
    case aolib::RTAnimation::guilty:
    case aolib::RTAnimation::not_guilty:
        setTestimony(false);
        break;
    case aolib::RTAnimation::custom:
        break;
    }
    Q_EMIT animationPlayed(packet.animation, packet.name);
}

void Session::setTestimony(bool isRecording)
{
    if (std::exchange(m_recordsTestimony, isRecording) != isRecording) {
        Q_EMIT testimonyChanged(isRecording);
    }
}

void Session::handle(const aolib::TI &packet)
{
    if (packet.timer_id < 0 || static_cast<std::size_t>(packet.timer_id) >= m_clocks.size()) {
        return;
    }
    ServerClock &clock = m_clocks.at(static_cast<std::size_t>(packet.timer_id));
    const std::chrono::milliseconds time(std::max(0, packet.time));
    switch (packet.command) {
    case aolib::TimerCommand::start:
        clock.end.reset();
        clock.rest = std::chrono::milliseconds(0);
        if (time.count() > 0) {
            // The packet was on its way for half of the time that a ping and its answer take.
            clock.end = ServerClock::Clock::now() + time - (m_roundTrip / 2);
        }
        break;
    case aolib::TimerCommand::pause:
        clock.end.reset();
        clock.rest = time;
        break;
    case aolib::TimerCommand::show:
        clock.isVisible = true;
        break;
    case aolib::TimerCommand::hide:
        clock.isVisible = false;
        break;
    }
    Q_EMIT clockChanged(packet.timer_id, clock);
}

// Ourselves.

void Session::handle(const aolib::PV &packet)
{
    m_characterId = packet.char_id;
    Q_EMIT characterPicked(packet.char_id);
}

void Session::handle(const aolib::JD &packet)
{
    Q_EMIT judgeControlsChanged(packet.state);
}

void Session::handle(const aolib::SP &packet)
{
    Q_EMIT positionForced(aolib::side_to_string(packet.side));
}

void Session::handle(const aolib::AUTH &packet)
{
    if (m_features.has(feature::authPacket)) {
        Q_EMIT moderatorStateChanged(packet.auth_state);
    }
}

// What people say.

void Session::handle(const aolib::CTToClient &packet)
{
    Q_EMIT oocReceived(packet.name, packet.message, packet.is_from_server);
    // How servers without AUTH confirm a login.
    if (!m_features.has(feature::authPacket) && packet.message == "Logged in as a moderator.") {
        Q_EMIT moderatorStateChanged(aolib::AuthState::success);
    }
}

void Session::handle(const aolib::ZZToClient &packet)
{
    if (!packet.reason.empty()) {
        Q_EMIT moderatorCalled(packet.reason);
    }
}

void Session::handle(const aolib::BB &packet)
{
    if (!packet.message.empty()) {
        Q_EMIT noticeReceived(packet.message);
    }
}

void Session::handle(const aolib::CASEAToClient &packet)
{
    Q_EMIT caseAnnounced(packet);
}

void Session::handle(const aolib::KK &packet)
{
    Q_EMIT removed(RemovalKind::Kicked, packet.reason);
}

void Session::handle(const aolib::KB &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

void Session::handle(const aolib::BD &packet)
{
    Q_EMIT removed(RemovalKind::Banned, packet.reason);
}

// Staying connected.

void Session::ping()
{
    aolib::CH ping;
    ping.char_id = m_characterId.value_or(noCharacter);
    m_pingTime = ServerClock::Clock::now();
    send(ping);
}

void Session::handle(const aolib::CHECK & /*packet*/)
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

// What the player does.

void Session::pickCharacter(int characterId)
{
    aolib::CC pick;
    pick.player_id = m_playerId;
    pick.char_id = characterId;
    pick.char_password = m_hardwareId;
    send(pick);
}

void Session::sendOoc(const std::string &name, const std::string &text)
{
    aolib::CTToServer message;
    message.name = name;
    message.message = text;
    send(message);
}

void Session::goToArea(const std::string &area)
{
    // Servers take the name of an area as a song.
    Shortened<aolib::MCToServer> request;
    request.name = area;
    request.char_id = m_characterId.value_or(noCharacter);
    request.fieldCount = 2;
    send(request);
}

void Session::playSong(const std::string &track, const std::string &showname, const aolib::MusicEffects &effects)
{
    constexpr std::size_t withShowname = 3;
    constexpr std::size_t withEffects = 4;
    const bool sendsShowname = !showname.empty() && m_features.has(feature::shownames);

    Shortened<aolib::MCToServer> request;
    request.name = track;
    request.char_id = m_characterId.value_or(noCharacter);
    request.showname = showname;
    request.effects = effects;
    request.fieldCount = m_features.has(feature::effects) ? withEffects : sendsShowname ? withShowname : 2;
    send(request);
}

void Session::callModerator(const std::string &reason)
{
    const bool takesReason = m_features.has(feature::modcallReason);
    Shortened<aolib::ZZToServer> call;
    call.reason = reason;
    call.fieldCount = takesReason ? 2 : 0;
    send(call);
}

void Session::setHealth(aolib::PenaltyBar bar, int value)
{
    if (value < 0 || value > highestHealth) {
        return;
    }
    aolib::HPToServer health;
    health.bar = bar;
    health.value = value;
    send(health);
}

void Session::playAnimation(aolib::RTAnimation animation, const std::string &name)
{
    const bool isVerdict = animation == aolib::RTAnimation::guilty || animation == aolib::RTAnimation::not_guilty;
    const bool isEnd = animation == aolib::RTAnimation::end_animation;
    Shortened<aolib::RTToServer> packet;
    packet.animation = animation;
    packet.name = name;
    // Only these come in more than one variant.
    packet.fieldCount = isVerdict || isEnd ? 2 : 1;
    send(packet);
}

void Session::addEvidence(const aolib::LEEvidenceItem &item)
{
    aolib::PE packet;
    packet.name = item.name;
    packet.description = item.description;
    packet.image = item.image;
    send(packet);
}

void Session::editEvidence(int index, const aolib::LEEvidenceItem &item)
{
    aolib::EE packet;
    packet.id = index;
    packet.name = item.name;
    packet.description = item.description;
    packet.image = item.image;
    send(packet);
}

void Session::removeEvidence(int index)
{
    aolib::DE packet;
    packet.id = index;
    send(packet);
}

} // namespace ao::courtroom

#include "moc_session.cpp"
