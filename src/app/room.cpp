// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/room.h"

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

namespace {

// Joining a full server brings hundreds of changes.
constexpr std::chrono::milliseconds playersPause{50};

} // namespace

Room::Room(Server::Dial dial, ServerInfo info) : Room(std::make_shared<Server>(std::move(dial), std::move(info)), true)
{
}

Room::Room(std::shared_ptr<Server> server, bool isFirst) : m_server(std::move(server)), m_isFirst(isFirst)
{
    m_playersTimer.setSingleShot(true);
    m_playersTimer.setInterval(playersPause);
    connect(&m_playersTimer, &QTimer::timeout, this, &Room::playersChanged);
    m_pairInvitationEnd.setSingleShot(true);
    connect(&m_pairInvitationEnd, &QTimer::timeout, this, [this] { setPairInvitation({}); });
    connectServer();
    connectPlayerSession();
}

Room::~Room()
{
    disconnect(m_server.get(), nullptr, this, nullptr);
    if (m_isFirst) {
        m_server->close();
    } else {
        m_server->removePlayer(m_player);
    }
}

void Room::open()
{
    if (m_isFirst) {
        m_server->open();
    } else {
        m_server->addPlayer(m_player);
    }
}

std::shared_ptr<Room> Room::createAnotherPlayer() const
{
    return std::shared_ptr<Room>(new Room(m_server, false));
}

void Room::connectServer()
{
    const Server *server = m_server.get();
    connect(server, &Server::packetReceived, this, [this](const protocol::ReceivedPacket &received) {
        if (!received.player || received.player == m_number) {
            Q_EMIT packetReceived(received.packet);
        }
    });
    connect(server, &Server::changed, this, &Room::changed);
    connect(server, &Server::playersChanged, this, [this] {
        if (!m_playersTimer.isActive()) {
            m_playersTimer.start();
        }
    });
    connect(server, &Server::moderatorChanged, this, &Room::playersChanged);
    connect(server, &Server::loginRefused, this, &Room::loginRefused);
    connect(server, &Server::ended, this, &Room::end);
    connect(server, &Server::lost, this, &Room::onLost);
    connect(server, &Server::connectionMade, this, &Room::onConnectionMade);
    connect(server, &Server::joined, this, [this] {
        if (m_isAway && !m_isFirst) {
            m_server->addPlayer(m_player);
        }
    });
}

void Room::connectPlayerSession()
{
    const Connection *connection = m_server->connection();
    m_player = m_isFirst ? connection->firstPlayer() : connection->createPlayer();
    m_number = 0;
    connectPlayer(*m_player);
    connectScenery(*m_player);
    connectLists(*m_player);
    connectPairing(*m_player);
    connectMessages(*m_player);
    connectCourt(*m_player);
    sendRequests();
}

void Room::connectPlayer(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::numberGiven, this, [this](int number) {
        m_number = number;
        Q_EMIT playersChanged();
    });
    connect(&player, &courtroom::PlayerSession::takenCharactersChanged, this, [this](const QList<bool> &taken) {
        m_taken = taken;
        Q_EMIT changed();
        restoreCharacter();
    });
    connect(&player, &courtroom::PlayerSession::characterPicked, this, &Room::onPicked);
    connect(&player, &courtroom::PlayerSession::mutedChanged, this, [this](bool isMuted) {
        m_isMuted = isMuted;
        Q_EMIT mutedChanged();
    });
    connect(&player, &courtroom::PlayerSession::noticeReceived, this, &Room::noticeReceived);
    connect(&player, &courtroom::PlayerSession::ready, this, &Room::onReady);
    connect(&player, &courtroom::PlayerSession::refused, this,
            [this](const QString &reason) { end(tr("%1 refused you: %2").arg(server().name, reason)); });
}

void Room::connectScenery(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::backgroundChanged, this,
            [this](const courtroom::AreaBackground &background) {
                m_background = background;
                m_positions.clear();
                Q_EMIT backgroundChanged();
                if (!background.position.value_or(QString()).isEmpty()) {
                    Q_EMIT positionForced(*background.position);
                }
            });
    connect(&player, &courtroom::PlayerSession::subthemeWanted, this, [this](const QString &name) {
        m_subtheme = name;
        Q_EMIT subthemeChanged();
    });
    connect(&player, &courtroom::PlayerSession::positionForced, this, &Room::positionForced);
    connect(&player, &courtroom::PlayerSession::positionsGiven, this, [this](const QStringList &positions) {
        m_positions = positions;
        m_positions.removeAll(QString());
        m_positions.removeDuplicates();
        // Each has a picture to look for.
        constexpr qsizetype maximumPositions = 100;
        m_positions.resize(std::min(m_positions.size(), maximumPositions));
        Q_EMIT positionsChanged();
    });
}

void Room::connectLists(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::musicListChanged, this, [this](const QStringList &music) {
        m_musicList = music;
        Q_EMIT musicListChanged();
    });
    connect(&player, &courtroom::PlayerSession::commandsChanged, this, [this](const courtroom::CommandList &commands) {
        m_commands = commands;
        Q_EMIT commandsChanged();
    });
    connect(&player, &courtroom::PlayerSession::serverSettingsChanged, this,
            [this](const QList<courtroom::SettingPage> &pages) {
                m_serverSettings = pages;
                Q_EMIT serverSettingsChanged();
            });
    connect(&player, &courtroom::PlayerSession::areasChanged, this, &Room::setAreas);
    connect(&player, &courtroom::PlayerSession::evidenceChanged, this,
            [this](const QList<ao2::LEEvidenceItem> &evidence) {
                m_evidence = evidence;
                Q_EMIT evidenceChanged();
            });
}

void Room::connectPairing(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::pairGroupChanged, this, [this](const courtroom::PairGroup &group) {
        using courtroom::PairLayout;
        const courtroom::PairGroup before = std::exchange(m_pairGroup, group);
        Q_EMIT pairGroupChanged();
        if (!before.members.isEmpty() && group.layout == PairLayout::Commentary
            && (before.layout != group.layout || before.focus != group.focus)) {
            Q_EMIT commentaryBegan(group.focus);
        }
        // Whoever has joined has no invitation any more.
        if (!group.members.isEmpty()) {
            setPairInvitation({});
        }
    });
    connect(&player, &courtroom::PlayerSession::pairInvitationChanged, this, &Room::setPairInvitation);
}

void Room::connectMessages(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::chatMessageReceived, this, &Room::chatMessageReceived);
    connect(&player, &courtroom::PlayerSession::oocReceived, this, &Room::oocReceived);
    connect(&player, &courtroom::PlayerSession::moderatorCalled, this, &Room::moderatorCalled);
    connect(&player, &courtroom::PlayerSession::songChanged, this, [this](const courtroom::Song &song) {
        m_songs.at(static_cast<std::size_t>(song.channel)) = song;
        Q_EMIT songChanged(song);
    });
}

void Room::connectCourt(const courtroom::PlayerSession &player)
{
    connect(&player, &courtroom::PlayerSession::healthChanged, this, [this](ao2::PenaltyBar bar, int value) {
        if (value >= 0 && value <= courtroom::highestHealth) {
            const auto before = std::exchange(m_health.at(static_cast<std::size_t>(bar)), value);
            if (before && *before != value) {
                Q_EMIT healthChanged(bar, *before);
            }
            Q_EMIT courtChanged();
        }
    });
    connect(&player, &courtroom::PlayerSession::judgeControlsChanged, this, [this](ao2::JudgeState state) {
        m_judgeState = state;
        Q_EMIT courtChanged();
    });
    connect(&player, &courtroom::PlayerSession::testimonyChanged, this, [this](bool isRecording) {
        m_recordsTestimony = isRecording;
        Q_EMIT courtChanged();
    });
    connect(&player, &courtroom::PlayerSession::clockChanged, this,
            [this](int index, const courtroom::ServerClock &clock) {
                m_clocks.at(static_cast<std::size_t>(index)) = clock;
                Q_EMIT clocksChanged();
            });
    connect(&player, &courtroom::PlayerSession::animationPlayed, this, &Room::animationPlayed);
}

void Room::setPairInvitation(const std::optional<courtroom::PairInvitation> &invitation)
{
    if (!invitation && !m_pairInvitation) {
        return;
    }
    m_pairInvitation = invitation;
    if (invitation) {
        m_pairInvitationEnd.start(invitation->time);
    } else {
        m_pairInvitationEnd.stop();
    }
    Q_EMIT pairInvitationChanged();
}

std::chrono::seconds Room::pairInvitationTime() const
{
    return std::chrono::ceil<std::chrono::seconds>(
        std::max(m_pairInvitationEnd.remainingTimeAsDuration(), std::chrono::milliseconds(0)));
}

void Room::sendRequests()
{
    const courtroom::PlayerSession *player = m_player.get();
    connect(this, &Room::pickRequested, player, &courtroom::PlayerSession::pickCharacter);
    connect(this, &Room::sayRequested, player, &courtroom::PlayerSession::sendChatMessage);
    connect(this, &Room::sayOocRequested, player, &courtroom::PlayerSession::sendOoc);
    connect(this, &Room::playSongRequested, player, &courtroom::PlayerSession::playSong);
    connect(this, &Room::goToAreaRequested, player, &courtroom::PlayerSession::goToArea);
    connect(this, &Room::setHealthRequested, player, &courtroom::PlayerSession::setHealth);
    connect(this, &Room::sendPairPlaceRequested, player, &courtroom::PlayerSession::sendPairPlace);
    connect(this, &Room::playAnimationRequested, player, &courtroom::PlayerSession::playAnimation);
    connect(this, &Room::addEvidenceRequested, player, &courtroom::PlayerSession::addEvidence);
    connect(this, &Room::editEvidenceRequested, player, &courtroom::PlayerSession::editEvidence);
    connect(this, &Room::removeEvidenceRequested, player, &courtroom::PlayerSession::removeEvidence);
    connect(this, &Room::reportRequested, player, &courtroom::PlayerSession::callModerator);
    connect(this, &Room::logInRequested, player, &courtroom::PlayerSession::logIn);
    connect(this, &Room::kickRequested, player, &courtroom::PlayerSession::kick);
    connect(this, &Room::banRequested, player, &courtroom::PlayerSession::ban);
}

void Room::end(const QString &reason)
{
    if (!std::exchange(m_hasEnded, true)) {
        Q_EMIT ended(reason);
    }
}

void Room::onLost(const QString &reason)
{
    if (!m_wasReady) {
        end(reason);
        return;
    }
    if (!std::exchange(m_isAway, true)) {
        // One who was still waiting for their character waits on.
        if (m_hasEntered && !m_lostState) {
            m_lostState = LostState{.character = characterName(), .worn = m_worn};
        }
        Q_EMIT oocReceived(server().name, tr("%1 Trying to connect again.").arg(reason), true);
    }
    Q_EMIT awayChanged();
}

void Room::onConnectionMade()
{
    m_player->disconnect(this);
    disconnect(m_player.get());
    // The rest comes again with the new connection; this is what it only tells when there is something to tell.
    m_isMuted = false;
    m_commands = {};
    m_serverSettings.clear();
    m_pairGroup = {};
    m_health.fill(std::nullopt);
    m_recordsTestimony = false;
    m_clocks.fill({});
    connectPlayerSession();
    Q_EMIT commandsChanged();
    Q_EMIT serverSettingsChanged();
    Q_EMIT pairGroupChanged();
    setPairInvitation({});
    Q_EMIT courtChanged();
    Q_EMIT clocksChanged();
    Q_EMIT mutedChanged();
}

void Room::onReady()
{
    m_wasReady = true;
    if (!m_isAway) {
        Q_EMIT ready();
        return;
    }
    m_isAway = false;
    Q_EMIT oocReceived(server().name, tr("Connected again."), true);
    Q_EMIT awayChanged();
    restoreCharacter();
}

void Room::restoreCharacter()
{
    if (!m_lostState || m_isAway) {
        return;
    }
    const auto character = static_cast<int>(characters().indexOf(m_lostState->character));
    // The server can take a while to notice that the old connection is gone, and the character is taken until then.
    if (character < 0 || isTaken(character)) {
        if (!m_lostState->isWatching) {
            m_lostState->isWatching = true;
            Q_EMIT pickRequested(courtroom::noCharacter, QPrivateSignal());
        }
        return;
    }
    m_wearNext.emplace(character, m_lostState->worn);
    Q_EMIT pickRequested(character, QPrivateSignal());
}

void Room::onPicked(int character)
{
    m_character = character >= 0 && character < characters().size() ? std::optional(character) : std::nullopt;
    m_hasEntered = true;
    const auto next = std::exchange(m_wearNext, std::nullopt);
    m_worn = next && next->first == character ? next->second : QString();
    if (m_lostState) {
        // The player has asked for nothing and stays on their screen.
        if (m_character || m_lostState->character.isEmpty()) {
            m_lostState.reset();
        }
        Q_EMIT changed();
        return;
    }
    Q_EMIT changed();
    Q_EMIT entered();
}

void Room::setAreas(const QList<courtroom::Area> &areas)
{
    // Busy servers repeat what they have said.
    if (areas == m_areas) {
        return;
    }
    if (!std::ranges::equal(areas, m_areas, {}, &courtroom::Area::name, &courtroom::Area::name)) {
        ++m_areaList;
    }
    m_areas = areas;
    Q_EMIT areasChanged();
}

bool Room::canInvite() const
{
    return features().has(courtroom::feature::pairGroups)
        && (m_pairGroup.members.isEmpty() || m_pairGroup.admin == m_number);
}

int Room::characterNamed(const QString &name) const
{
    return name.isEmpty() ? -1 : static_cast<int>(characters().indexOf(name, 0, Qt::CaseInsensitive));
}

QList<courtroom::PlayerInfo> Room::playersHere() const
{
    QList<courtroom::PlayerInfo> here = players();
    const auto ownPlayer = std::ranges::find(std::as_const(here), m_number, &courtroom::PlayerInfo::id);
    if (ownPlayer != here.cend()) {
        here.removeIf(
            [area = ownPlayer->areaId](const courtroom::PlayerInfo &player) { return player.areaId != area; });
    }
    return here;
}

std::optional<qsizetype> Room::playerCount() const
{
    if (!players().isEmpty()) {
        return players().size();
    }
    // Servers without a player list still count the players of each area.
    std::optional<qsizetype> count;
    for (const courtroom::Area &area : areas()) {
        if (area.playerCount) {
            count = count.value_or(0) + *area.playerCount;
        }
    }
    return count;
}

QString Room::areaName() const
{
    const auto ownPlayer = std::ranges::find(players(), m_number, &courtroom::PlayerInfo::id);
    return ownPlayer != players().cend() ? m_areas.value(ownPlayer->areaId).name : QString();
}

void Room::callModerator(const QString &reason)
{
    Q_EMIT reportRequested(reason, std::nullopt, QPrivateSignal());
}

void Room::report(int player, const QString &reason)
{
    Q_EMIT reportRequested(reason, player, QPrivateSignal());
}

void Room::logIn(const QStringList &credentials)
{
    Q_EMIT logInRequested(credentials, QPrivateSignal());
}

void Room::kick(int player, const QString &reason)
{
    Q_EMIT kickRequested(player, reason, QPrivateSignal());
}

void Room::ban(int player, std::optional<int> minutes, const QString &reason)
{
    Q_EMIT banRequested(player, minutes, reason, QPrivateSignal());
}

void Room::goToArea(const QString &area)
{
    Q_EMIT goToAreaRequested(area, QPrivateSignal());
}

void Room::addEvidence(const ao2::LEEvidenceItem &item)
{
    Q_EMIT addEvidenceRequested(item, QPrivateSignal());
}

void Room::editEvidence(qsizetype index, const ao2::LEEvidenceItem &item)
{
    Q_EMIT editEvidenceRequested(static_cast<int>(index), item, QPrivateSignal());
}

void Room::removeEvidence(qsizetype index)
{
    Q_EMIT removeEvidenceRequested(static_cast<int>(index), QPrivateSignal());
}

void Room::sendPairPlace(ao2::Offset offset, bool isFlipped)
{
    Q_EMIT sendPairPlaceRequested(offset, isFlipped, QPrivateSignal());
}

void Room::setHealth(ao2::PenaltyBar bar, int value)
{
    Q_EMIT setHealthRequested(bar, value, QPrivateSignal());
}

void Room::playAnimation(ao2::RTAnimation animation)
{
    Q_EMIT playAnimationRequested(animation, {}, QPrivateSignal());
}

void Room::pick(int character)
{
    m_wearNext.reset();
    m_lostState.reset();
    Q_EMIT pickRequested(character, QPrivateSignal());
}

void Room::watch()
{
    pick(courtroom::noCharacter);
}

void Room::wear(const QString &character)
{
    m_worn = character;
    Q_EMIT changed();
}

void Room::pickAndWear(int character, const QString &worn)
{
    pick(character);
    m_wearNext.emplace(character, worn);
}

void Room::takeOff()
{
    wear({});
}

void Room::say(courtroom::OutgoingChatMessage message)
{
    if (m_character) {
        message.characterId = *m_character;
        Q_EMIT sayRequested(message, QPrivateSignal());
    }
}

void Room::playSong(const QString &track, const QString &showname, const ao2::MusicEffects &effects)
{
    Q_EMIT playSongRequested(track, showname, effects, QPrivateSignal());
}

void Room::sayOoc(const QString &name, const QString &text)
{
    Q_EMIT sayOocRequested(name, text, QPrivateSignal());
}

} // namespace ao::app

#include "moc_room.cpp"
