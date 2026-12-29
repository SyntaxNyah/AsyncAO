// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/playersession.h"

#include "values/convert.h"
#include "values/webaddress.h"

#include <QLoggingCategory>
#include <QString>

#include <algorithm>
#include <memory>
#include <utility>

namespace ao::courtroom {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcPlayer, "ao.courtroom.player", QtInfoMsg)

// Older servers count the fields of a packet, so it only gets as many as AO2-Client would send.
protocol::LegacyFields firstFields(qsizetype count)
{
    return {.omitted = {{.first = count}}, .replaced = {}};
}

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
    m_server = std::move(server);
    if (std::exchange(m_number, number) != number) {
        Q_EMIT numberGiven(number);
    }
}

void PlayerSession::copyLists(const PlayerSession &other)
{
    m_areas = other.m_areas;
    Q_EMIT areasChanged(m_areas);
    setMusic(other.m_music);
}

int PlayerSession::characterId() const
{
    return m_characterId.value_or(noCharacter);
}

void PlayerSession::receive(const ao2::PacketToClient &packet)
{
    std::visit([this](const auto &received) { handle(received); }, packet);
    if (!std::holds_alternative<ao2::MEXToClient>(packet) && !std::holds_alternative<ao2::PGS>(packet)) {
        m_extras.reset();
        m_scene.reset();
    }
}

template<typename Packet> void PlayerSession::handle(const Packet & /*packet*/)
{
    qCDebug(lcPlayer) << "ignored a packet";
}

void PlayerSession::handle(const ao2::ST &packet)
{
    // AO2-Client only listens when it is told to show it at once.
    if (packet.reload) {
        Q_EMIT subthemeWanted(packet.subtheme);
    }
}

void PlayerSession::send(ao2::PacketToServer packet, protocol::LegacyFields legacy)
{
    Q_EMIT packetReady({.player = {}, .packet = std::move(packet), .legacy = std::move(legacy)});
}

void PlayerSession::handle(const ao2::DONE & /*packet*/)
{
    if (m_server->features.has(feature::messageExtras)) {
        // Empty, it asks for those of the others.
        send(ao2::MEXToServer{});
    }
    if (m_server->features.has(feature::pairGroups)) {
        send(ao2::PGToServer{});
    }
    if (m_server->features.has(feature::commandPackets)) {
        // From then on the server sends every change by itself.
        send(ao2::CMLToServer{});
    }
    if (m_server->features.has(feature::settingsList)) {
        send(ao2::STLToServer{});
    }
    Q_EMIT ready();
}

// Lists.

void PlayerSession::handle(const ao2::CharsCheck &packet)
{
    QList<bool> isTaken;
    std::ranges::transform(packet.taken, std::back_inserter(isTaken),
                           [](ao2::CharAvailability state) { return state == ao2::CharAvailability::taken; });
    Q_EMIT takenCharactersChanged(isTaken);
}

void PlayerSession::handle(const ao2::SM &packet)
{
    const AreasAndMusic lists = splitAreasAndMusic(packet.music_list);
    setAreas(lists.areas);
    setMusic(lists.music);
}

void PlayerSession::handle(const ao2::FM &packet)
{
    QStringList music;
    for (const ao2::FMMusicListItem &item : packet.music_list) {
        music.append(item.name);
    }
    setMusic(music);
}

void PlayerSession::setMusic(const QStringList &music)
{
    m_music = music;
    Q_EMIT musicListChanged(m_music);
}

void PlayerSession::handle(const ao2::FA &packet)
{
    setAreas(packet.areas);
}

void PlayerSession::setAreas(const QStringList &names)
{
    m_areas.clear();
    for (const QString &name : names) {
        Area area;
        area.name = name;
        m_areas.append(area);
    }
    Q_EMIT areasChanged(m_areas);
}

void PlayerSession::handle(const ao2::ARUP &packet)
{
    const qsizetype count = std::min(m_areas.size(), packet.update_data.size());
    for (qsizetype i = 0; i < count; ++i) {
        const QString &value = packet.update_data.at(i);
        Area &area = m_areas[i];
        switch (packet.update_type) {
        case ao2::AreaUpdateType::player_count: {
            const std::optional<int> players = values::numberIn(value);
            area.playerCount = players.value_or(-1) >= 0 ? players : std::nullopt;
            break;
        }
        case ao2::AreaUpdateType::status:
            area.status = value;
            break;
        case ao2::AreaUpdateType::case_manager:
            area.caseManager = value;
            break;
        case ao2::AreaUpdateType::locked:
            area.lock = value;
            break;
        }
    }
    Q_EMIT areasChanged(m_areas);
}

void PlayerSession::handle(const ao2::LE &packet)
{
    Q_EMIT evidenceChanged(packet.evidence);
}

// The court.

void PlayerSession::handle(const ao2::HPToClient &packet)
{
    Q_EMIT healthChanged(packet.bar, packet.value);
}

void PlayerSession::handle(const ao2::BN &packet)
{
    setTestimony(false);
    Q_EMIT backgroundChanged({.name = packet.background, .position = packet.position});
}

void PlayerSession::handle(const ao2::MCToClient &packet)
{
    const QString track = packet.name.trimmed();
    const bool stops = track.startsWith(QLatin1StringView("~stop"), Qt::CaseInsensitive);
    // Servers send the name of an area here when someone goes there.
    if (!stops && !values::isWebAddress(track) && !isAudioFile(track)) {
        return;
    }
    Q_EMIT songChanged({.track = stops ? QString() : track,
                        .characterId = packet.char_id,
                        .showname = packet.showname,
                        .loops = packet.looping,
                        .effects = packet.effects,
                        .channel = packet.channel});
}

void PlayerSession::handle(const ao2::RTToClient &packet)
{
    switch (packet.animation) {
    case ao2::RTAnimation::witness_testimony:
        setTestimony(true);
        break;
    case ao2::RTAnimation::end_animation:
        // It only ends the recording and shows nothing.
        setTestimony(false);
        return;
    case ao2::RTAnimation::cross_examination:
    case ao2::RTAnimation::guilty:
    case ao2::RTAnimation::not_guilty:
        setTestimony(false);
        break;
    case ao2::RTAnimation::custom:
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

void PlayerSession::handle(const ao2::TI &packet)
{
    if (packet.timer_id < 0 || static_cast<std::size_t>(packet.timer_id) >= m_clocks.size()) {
        return;
    }
    ServerClock &clock = m_clocks.at(static_cast<std::size_t>(packet.timer_id));
    clock.applyPacket(packet, ServerClock::Clock::now());
    Q_EMIT clockChanged(packet.timer_id, clock);
}

// Ourselves.

void PlayerSession::handle(const ao2::PV &packet)
{
    m_characterId = packet.char_id;
    Q_EMIT characterPicked(packet.char_id);
}

void PlayerSession::handle(const ao2::JD &packet)
{
    Q_EMIT judgeControlsChanged(packet.state);
}

void PlayerSession::handle(const ao2::SP &packet)
{
    Q_EMIT positionForced(packet.side);
}

void PlayerSession::handle(const ao2::SD &packet)
{
    Q_EMIT positionsGiven(packet.positions);
}

// What people say.

void PlayerSession::handle(const ao2::MSToClient &packet)
{
    if (auto message = toChatMessage(packet, m_server->features, m_server->characterCount)) {
        if (m_extras) {
            addExtras(*message, *m_extras);
        }
        message->group = m_scene;
        Q_EMIT chatMessageReceived(std::make_shared<const ChatMessage>(std::move(*message)));
    }
}

void PlayerSession::handle(const ao2::MEXToClient &packet)
{
    m_extras = packet;
}

void PlayerSession::handle(const ao2::PGS &packet)
{
    m_scene = readPairScene(packet);
}

void PlayerSession::handle(const ao2::PGToClient &packet)
{
    Q_EMIT pairGroupChanged(readPairGroup(packet));
}

void PlayerSession::handle(const ao2::PGI &packet)
{
    Q_EMIT pairInvitationChanged(readPairInvitation(packet));
}

void PlayerSession::handle(const ao2::CMLToClient &packet)
{
    Q_EMIT commandsChanged(CommandList(packet.commands));
}

void PlayerSession::handle(const ao2::STLToClient &packet)
{
    if (packet.page.isEmpty()) {
        QList<SettingPage> pages = readSettingPages(packet.settings);
        for (SettingPage &page : pages) {
            const auto found = std::ranges::find(m_settingPages, page.id, &SettingPage::id);
            if (found != m_settingPages.end()) {
                page.settings = found->settings;
            } else {
                send(ao2::STLToServer{.page = page.id, .extras = {}});
            }
        }
        m_settingPages = pages;
    } else if (const auto page = std::ranges::find(m_settingPages, packet.page, &SettingPage::id);
               page != m_settingPages.end()) {
        page->settings = readServerSettings(packet.settings);
    } else {
        return;
    }
    Q_EMIT serverSettingsChanged(m_settingPages);
}

void PlayerSession::handle(const ao2::CTToClient &packet)
{
    Q_EMIT oocReceived(packet.name, packet.message, packet.is_from_server);
}

void PlayerSession::handle(const ao2::ZZToClient &packet)
{
    if (!packet.reason.isEmpty()) {
        Q_EMIT moderatorCalled(packet.reason);
    }
}

void PlayerSession::handle(const ao2::BB &packet)
{
    if (!packet.message.isEmpty()) {
        Q_EMIT noticeReceived(packet.message);
    }
}

void PlayerSession::handle(const ao2::MU &packet)
{
    setMuted(packet.char_id, true);
}

void PlayerSession::handle(const ao2::UM &packet)
{
    setMuted(packet.char_id, false);
}

void PlayerSession::setMuted(int characterId, bool isMuted)
{
    constexpr int everyone = -1;
    if (characterId == everyone || characterId == this->characterId()) {
        Q_EMIT mutedChanged(isMuted);
    }
}

// What the player does.

void PlayerSession::pickCharacter(int characterId)
{
    send(ao2::CC{.player_id = m_number, .char_id = characterId, .char_password = m_server->hardwareId, .extras = {}});
}

void PlayerSession::sendOoc(const QString &name, const QString &text)
{
    if (m_server->features.has(feature::commandPackets) && text.size() > 1 && text.startsWith(u'/')
        && text.at(1) != u' ') {
        // Empty parts stay: the server puts the line together again when it is a password that begins with a slash.
        QStringList parts = text.sliced(1).split(u' ');
        const QString command = parts.takeFirst();
        send(ao2::CMD{.name = name, .command = command, .arguments = parts, .extras = {}});
        return;
    }
    send(ao2::CTToServer{.name = name, .message = text, .extras = {}});
}

void PlayerSession::sendChatMessage(const OutgoingChatMessage &message)
{
    if (auto extras = extrasOf(message, m_server->features)) {
        send(std::move(*extras));
    }
    Q_EMIT packetReady(toPacket(message, m_server->features));
}

void PlayerSession::goToArea(const QString &area)
{
    // Servers take the name of an area as a song.
    constexpr qsizetype withCharacter = 2;
    send(ao2::MCToServer{.name = area, .char_id = characterId(), .showname = {}, .effects = {}, .extras = {}},
         firstFields(withCharacter));
}

void PlayerSession::playSong(const QString &track, const QString &showname, const ao2::MusicEffects &effects)
{
    constexpr qsizetype withoutShowname = 2;
    constexpr qsizetype withShowname = 3;
    constexpr qsizetype withEffects = 4;
    const bool sendsShowname = !showname.isEmpty() && m_server->features.has(feature::shownames);

    const qsizetype fieldCount = m_server->features.has(feature::effects) ? withEffects
        : sendsShowname                                                   ? withShowname
                                                                          : withoutShowname;
    send(
        ao2::MCToServer{
            .name = track, .char_id = characterId(), .showname = showname, .effects = effects, .extras = {}},
        firstFields(fieldCount));
}

void PlayerSession::callModerator(const QString &reason, std::optional<int> player)
{
    const bool takesReason = m_server->features.has(feature::modcallReason);
    constexpr qsizetype withReason = 2;
    constexpr qsizetype withoutReason = 0;
    send(ao2::ZZToServer{.reason = reason, .reported_player_id = player.value_or(-1), .extras = {}},
         firstFields(takesReason ? withReason : withoutReason));
}

void PlayerSession::logIn(const QStringList &credentials)
{
    Q_EMIT packetReady({.player = {}, .packet = protocol::LoginPacket{credentials}, .legacy = {}});
}

void PlayerSession::kick(int player, const QString &reason)
{
    send(ao2::MA{.player_id = player, .duration_minutes = 0, .reason = reason, .extras = {}});
}

void PlayerSession::ban(int player, std::optional<int> minutes, const QString &reason)
{
    // Minutes are what servers take, although AO2-Client counts in seconds.
    constexpr int forever = -1;
    send(ao2::MA{.player_id = player, .duration_minutes = minutes.value_or(forever), .reason = reason, .extras = {}});
}

void PlayerSession::setHealth(ao2::PenaltyBar bar, int value)
{
    if (value < 0 || value > highestHealth) {
        return;
    }
    send(ao2::HPToServer{.bar = bar, .value = value, .extras = {}});
}

void PlayerSession::sendPairPlace(ao2::Offset offset, bool isFlipped)
{
    send(ao2::PGP{.offset = offset, .flip = isFlipped ? ao2::Flip::horizontal : ao2::Flip::none, .extras = {}});
}

void PlayerSession::playAnimation(ao2::RTAnimation animation, const QString &name)
{
    const bool isVerdict = animation == ao2::RTAnimation::guilty || animation == ao2::RTAnimation::not_guilty;
    const bool isEnd = animation == ao2::RTAnimation::end_animation;
    // Only these come in more than one variant.
    constexpr qsizetype withVariant = 2;
    constexpr qsizetype withoutVariant = 1;
    send(ao2::RTToServer{.animation = animation, .name = name, .extras = {}},
         firstFields(isVerdict || isEnd ? withVariant : withoutVariant));
}

void PlayerSession::addEvidence(const ao2::LEEvidenceItem &item)
{
    send(ao2::PE{.name = item.name, .description = item.description, .image = item.image, .extras = {}});
}

void PlayerSession::editEvidence(int index, const ao2::LEEvidenceItem &item)
{
    send(ao2::EE{.id = index, .name = item.name, .description = item.description, .image = item.image, .extras = {}});
}

void PlayerSession::removeEvidence(int index)
{
    send(ao2::DE{.id = index, .extras = {}});
}

} // namespace ao::courtroom

#include "moc_playersession.cpp"
