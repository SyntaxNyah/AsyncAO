#include "courtroom/playersession.h"

#include <QByteArray>
#include <QLoggingCategory>
#include <QString>

#include <algorithm>
#include <memory>
#include <utility>
#include <vector>

namespace ao::courtroom {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcPlayer, "ao.courtroom.player", QtInfoMsg)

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

std::shared_ptr<PlayerSession> PlayerSession::create(QThread *courtroomThread)
{
    // The constructor is private, so that no other kind of owner can delete it on a wrong thread.
    const std::shared_ptr<PlayerSession> player(new PlayerSession, [](PlayerSession *old) { old->deleteLater(); });
    player->moveToThread(courtroomThread);
    return player;
}

void PlayerSession::setServer(int number, std::shared_ptr<const ServerDetails> server)
{
    m_number = number;
    m_server = std::move(server);
}

int PlayerSession::characterId() const
{
    return m_characterId.value_or(noCharacter);
}

void PlayerSession::receive(const protocol::ServerPacket &packet)
{
    std::visit([this](const auto &received) { handle(received); }, packet);
}

template<typename Packet> void PlayerSession::handle(const Packet &packet)
{
    qCDebug(lcPlayer) << "ignored" << packet.header();
}

template<typename Packet> void PlayerSession::send(Packet packet)
{
    Q_EMIT packetReady(std::make_shared<const Packet>(std::move(packet)));
}

void PlayerSession::handle(const aolib::DONE & /*packet*/)
{
    Q_EMIT ready();
}

// Lists.

void PlayerSession::handle(const aolib::CharsCheck &packet)
{
    QList<bool> isTaken;
    std::ranges::transform(packet.taken, std::back_inserter(isTaken),
                           [](aolib::CharAvailability state) { return state == aolib::CharAvailability::taken; });
    Q_EMIT takenCharactersChanged(isTaken);
}

void PlayerSession::handle(const aolib::SM &packet)
{
    const AreasAndMusic lists = splitAreasAndMusic(packet.music_list);
    setAreas(lists.areas);
    Q_EMIT musicListChanged(QList<std::string>(lists.music.begin(), lists.music.end()));
}

void PlayerSession::handle(const aolib::FM &packet)
{
    QList<std::string> music;
    for (const aolib::FMMusicListItem &item : packet.music_list) {
        music.append(item.name);
    }
    Q_EMIT musicListChanged(music);
}

void PlayerSession::handle(const aolib::FA &packet)
{
    setAreas(packet.areas);
}

void PlayerSession::setAreas(const std::vector<std::string> &names)
{
    m_areas.clear();
    for (const std::string &name : names) {
        Area area;
        area.name = name;
        m_areas.append(area);
    }
    Q_EMIT areasChanged(m_areas);
}

void PlayerSession::handle(const aolib::ARUP &packet)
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

void PlayerSession::handle(const aolib::LE &packet)
{
    Q_EMIT evidenceChanged(QList<aolib::LEEvidenceItem>(packet.evidence.begin(), packet.evidence.end()));
}

// The court.

void PlayerSession::handle(const aolib::HPToClient &packet)
{
    Q_EMIT healthChanged(packet.bar, packet.value);
}

void PlayerSession::handle(const aolib::BN &packet)
{
    // AO2-Client redraws the scene for a background that comes with a position, even an empty one.
    if (packet.position) {
        setTestimony(false);
    }
    Q_EMIT backgroundChanged({.name = packet.background, .position = packet.position});
}

void PlayerSession::handle(const aolib::MCToClient &packet)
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

void PlayerSession::handle(const aolib::RTToClient &packet)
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

void PlayerSession::setTestimony(bool isRecording)
{
    if (std::exchange(m_recordsTestimony, isRecording) != isRecording) {
        Q_EMIT testimonyChanged(isRecording);
    }
}

void PlayerSession::handle(const aolib::TI &packet)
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
            clock.end = ServerClock::Clock::now() + time;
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

void PlayerSession::handle(const aolib::PV &packet)
{
    m_characterId = packet.char_id;
    Q_EMIT characterPicked(packet.char_id);
}

void PlayerSession::handle(const aolib::JD &packet)
{
    Q_EMIT judgeControlsChanged(packet.state);
}

void PlayerSession::handle(const aolib::SP &packet)
{
    Q_EMIT positionForced(aolib::side_to_string(packet.side));
}

// What people say.

void PlayerSession::handle(const aolib::MSToClient &packet)
{
    if (auto message = toChatMessage(packet, m_server->features, m_server->characterCount)) {
        Q_EMIT chatMessageReceived(std::make_shared<const ChatMessage>(std::move(*message)));
    }
}

void PlayerSession::handle(const aolib::CTToClient &packet)
{
    Q_EMIT oocReceived(packet.name, packet.message, packet.is_from_server);
}

void PlayerSession::handle(const aolib::ZZToClient &packet)
{
    if (!packet.reason.empty()) {
        Q_EMIT moderatorCalled(packet.reason);
    }
}

void PlayerSession::handle(const aolib::BB &packet)
{
    if (!packet.message.empty()) {
        Q_EMIT noticeReceived(packet.message);
    }
}

void PlayerSession::handle(const aolib::CASEAToClient &packet)
{
    Q_EMIT caseAnnounced(packet);
}

// What the player does.

void PlayerSession::pickCharacter(int characterId)
{
    aolib::CC pick;
    pick.player_id = m_number;
    pick.char_id = characterId;
    pick.char_password = m_server->hardwareId;
    send(pick);
}

void PlayerSession::sendOoc(const std::string &name, const std::string &text)
{
    aolib::CTToServer message;
    message.name = name;
    message.message = text;
    send(message);
}

void PlayerSession::sendChatMessage(const OutgoingChatMessage &message)
{
    Q_EMIT packetReady(toPacket(message, m_server->features));
}

void PlayerSession::goToArea(const std::string &area)
{
    // Servers take the name of an area as a song.
    Shortened<aolib::MCToServer> request;
    request.name = area;
    request.char_id = this->characterId();
    request.fieldCount = 2;
    send(request);
}

void PlayerSession::playSong(const std::string &track, const std::string &showname, const aolib::MusicEffects &effects)
{
    constexpr std::size_t withShowname = 3;
    constexpr std::size_t withEffects = 4;
    const bool sendsShowname = !showname.empty() && m_server->features.has(feature::shownames);

    Shortened<aolib::MCToServer> request;
    request.name = track;
    request.char_id = this->characterId();
    request.showname = showname;
    request.effects = effects;
    request.fieldCount = m_server->features.has(feature::effects) ? withEffects : sendsShowname ? withShowname : 2;
    send(request);
}

void PlayerSession::callModerator(const std::string &reason)
{
    const bool takesReason = m_server->features.has(feature::modcallReason);
    Shortened<aolib::ZZToServer> call;
    call.reason = reason;
    call.fieldCount = takesReason ? 2 : 0;
    send(call);
}

void PlayerSession::setHealth(aolib::PenaltyBar bar, int value)
{
    if (value < 0 || value > highestHealth) {
        return;
    }
    aolib::HPToServer health;
    health.bar = bar;
    health.value = value;
    send(health);
}

void PlayerSession::playAnimation(aolib::RTAnimation animation, const std::string &name)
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

void PlayerSession::addEvidence(const aolib::LEEvidenceItem &item)
{
    aolib::PE packet;
    packet.name = item.name;
    packet.description = item.description;
    packet.image = item.image;
    send(packet);
}

void PlayerSession::editEvidence(int index, const aolib::LEEvidenceItem &item)
{
    aolib::EE packet;
    packet.id = index;
    packet.name = item.name;
    packet.description = item.description;
    packet.image = item.image;
    send(packet);
}

void PlayerSession::removeEvidence(int index)
{
    aolib::DE packet;
    packet.id = index;
    send(packet);
}

} // namespace ao::courtroom

#include "moc_playersession.cpp"
