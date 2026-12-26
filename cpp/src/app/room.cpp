#include "app/room.h"

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

namespace {

// Joining a full server brings hundreds of changes.
constexpr std::chrono::milliseconds playersPause{50};
// Before the first new connection. It doubles each time, up to the longest.
constexpr std::chrono::milliseconds firstPause{2000};
constexpr std::chrono::milliseconds longestPause{30000};

} // namespace

Room::Room(Dial dial, RoomServer server)
    : m_server(std::move(server)), m_dial(std::move(dial)), m_connection(m_dial()), m_pause(firstPause)
{
    m_retryTimer.setSingleShot(true);
    connect(&m_retryTimer, &QTimer::timeout, this, &Room::reconnect);
    m_playersTimer.setSingleShot(true);
    m_playersTimer.setInterval(playersPause);
    connect(&m_playersTimer, &QTimer::timeout, this, &Room::playersChanged);
    followConnection();
}

void Room::followConnection()
{
    const courtroom::ServerSession *session = m_connection->server();
    const courtroom::PlayerSession *player = m_connection->firstPlayer().get();
    connect(session, &courtroom::ServerSession::received, this,
            [this](const protocol::ReceivedPacket &received) { Q_EMIT packetReceived(received.packet); });
    connect(session, &courtroom::ServerSession::assetAddressChanged, this, [this](const QString &address) {
        m_assets = courtroom::AssetAddresses(address);
        Q_EMIT changed();
    });
    connect(session, &courtroom::ServerSession::featuresChanged, this,
            [this](const courtroom::ServerFeatures &features) {
                m_features = features;
                Q_EMIT changed();
            });
    connect(session, &courtroom::ServerSession::charactersChanged, this,
            [this](const QList<courtroom::Character> &characters) {
                m_characters.clear();
                for (const courtroom::Character &character : characters) {
                    m_characters.append(character.name);
                }
                Q_EMIT changed();
            });
    connect(session, &courtroom::ServerSession::playersChanged, this, [this](const QList<courtroom::Player> &players) {
        m_players = players;
        if (!m_playersTimer.isActive()) {
            m_playersTimer.start();
        }
    });
    connect(session, &courtroom::ServerSession::numberGiven, this, [this](int number) {
        m_number = number;
        Q_EMIT playersChanged();
    });
    connect(session, &courtroom::ServerSession::moderatorStateChanged, this, [this](ao2::AuthState state) {
        // A login that fails does not end an earlier one.
        if (state != ao2::AuthState::failed) {
            m_isModerator = state == ao2::AuthState::success;
            Q_EMIT playersChanged();
        }
    });
    connect(player, &courtroom::PlayerSession::takenCharactersChanged, this, [this](const QList<bool> &taken) {
        m_taken = taken;
        Q_EMIT changed();
        takePlace();
    });
    connect(player, &courtroom::PlayerSession::characterPicked, this, &Room::onPicked);
    connect(player, &courtroom::PlayerSession::backgroundChanged, this,
            [this](const courtroom::Background &background) {
                m_background = background;
                m_positions.clear();
                Q_EMIT backgroundChanged();
                if (!background.position.value_or(QString()).isEmpty()) {
                    Q_EMIT positionForced(*background.position);
                }
            });
    connect(player, &courtroom::PlayerSession::subthemeWanted, this, [this](const QString &name) {
        m_subtheme = name;
        Q_EMIT subthemeChanged();
    });
    connect(player, &courtroom::PlayerSession::musicListChanged, this, [this](const QStringList &music) {
        m_musicList = music;
        Q_EMIT musicListChanged();
    });
    connect(player, &courtroom::PlayerSession::commandsChanged, this, [this](const courtroom::CommandList &commands) {
        m_commands = commands;
        Q_EMIT commandsChanged();
    });
    connect(player, &courtroom::PlayerSession::songChanged, this, [this](const courtroom::Song &song) {
        m_songs.at(static_cast<std::size_t>(song.channel)) = song;
        Q_EMIT songChanged(song);
    });
    connect(player, &courtroom::PlayerSession::positionForced, this, &Room::positionForced);
    connect(player, &courtroom::PlayerSession::positionsGiven, this, [this](const QStringList &positions) {
        m_positions = positions;
        m_positions.removeAll(QString());
        m_positions.removeDuplicates();
        // Each has a picture to look for.
        constexpr qsizetype most = 100;
        m_positions.resize(std::min(m_positions.size(), most));
        Q_EMIT positionsChanged();
    });
    connect(player, &courtroom::PlayerSession::chatMessageReceived, this, &Room::chatMessageReceived);
    connect(player, &courtroom::PlayerSession::oocReceived, this, &Room::oocReceived);
    connect(player, &courtroom::PlayerSession::moderatorCalled, this, &Room::moderatorCalled);
    connect(player, &courtroom::PlayerSession::ready, this, &Room::onReady);
    connect(player, &courtroom::PlayerSession::areasChanged, this, &Room::takeAreas);
    connect(player, &courtroom::PlayerSession::evidenceChanged, this,
            [this](const QList<ao2::LEEvidenceItem> &evidence) {
                m_evidence = evidence;
                Q_EMIT evidenceChanged();
            });
    connect(player, &courtroom::PlayerSession::healthChanged, this, [this](ao2::PenaltyBar bar, int value) {
        if (value >= 0 && value <= courtroom::highestHealth) {
            const auto before = std::exchange(m_health.at(static_cast<std::size_t>(bar)), value);
            if (before && *before != value) {
                Q_EMIT healthChanged(bar, *before);
            }
            Q_EMIT courtChanged();
        }
    });
    connect(player, &courtroom::PlayerSession::judgeControlsChanged, this, [this](ao2::JudgeState state) {
        m_judgeState = state;
        Q_EMIT courtChanged();
    });
    connect(player, &courtroom::PlayerSession::testimonyChanged, this, [this](bool isRecording) {
        m_recordsTestimony = isRecording;
        Q_EMIT courtChanged();
    });
    connect(player, &courtroom::PlayerSession::clockChanged, this,
            [this](int index, const courtroom::ServerClock &clock) {
                m_clocks.at(static_cast<std::size_t>(index)) = clock;
                Q_EMIT clocksChanged();
            });
    connect(player, &courtroom::PlayerSession::mutedChanged, this, [this](bool isMuted) {
        m_isMuted = isMuted;
        Q_EMIT mutedChanged();
    });
    connect(player, &courtroom::PlayerSession::noticeReceived, this, &Room::noticeReceived);
    connect(player, &courtroom::PlayerSession::animationPlayed, this, &Room::animationPlayed);
    connect(this, &Room::setHealthRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::setHealth);
    connect(this, &Room::playAnimationRequested, m_connection->firstPlayer().get(),
            &courtroom::PlayerSession::playAnimation);
    connect(this, &Room::addEvidenceRequested, m_connection->firstPlayer().get(),
            &courtroom::PlayerSession::addEvidence);
    connect(this, &Room::editEvidenceRequested, m_connection->firstPlayer().get(),
            &courtroom::PlayerSession::editEvidence);
    connect(this, &Room::removeEvidenceRequested, m_connection->firstPlayer().get(),
            &courtroom::PlayerSession::removeEvidence);
    connect(this, &Room::reportRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::callModerator);
    connect(this, &Room::kickRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::kick);
    connect(this, &Room::banRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::ban);
    connect(this, &Room::goToAreaRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::goToArea);
    connect(player, &courtroom::PlayerSession::refused, this,
            [this](const QString &reason) { end(tr("%1 refused you: %2").arg(m_server.name, reason)); });
    connect(session, &courtroom::ServerSession::removed, this,
            [this](courtroom::RemovalKind kind, const QString &reason) {
                end((kind == courtroom::RemovalKind::Banned ? tr("%1 has banned you: %2") : tr("%1 has kicked you: %2"))
                        .arg(m_server.name, reason));
            });
    const Connection *closing = m_connection.get();
    connect(closing, &Connection::closed, this, [this](const QString &error) {
        onClosed(error.isEmpty() ? tr("%1 closed the connection.").arg(m_server.name)
                                 : tr("%1: %2").arg(m_server.name, error));
    });
    connect(this, &Room::pickRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::pickCharacter);
    connect(this, &Room::sayOocRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::sendOoc);
    connect(this, &Room::playSongRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::playSong);
    connect(this, &Room::sayRequested, m_connection->firstPlayer().get(), &courtroom::PlayerSession::sendChatMessage);
}

Room::~Room() = default;

void Room::end(const QString &reason)
{
    // The first reason is the real one; the end of the connection comes after it.
    if (!std::exchange(m_hasEnded, true)) {
        Q_EMIT ended(reason);
    }
}

void Room::setReconnects(bool reconnects)
{
    m_reconnects = reconnects;
    if (!reconnects && m_isAway) {
        m_retryTimer.stop();
        end(m_problem);
    }
}

void Room::onClosed(const QString &reason)
{
    if (m_hasEnded) {
        return;
    }
    if (!m_reconnects || !m_wasReady) {
        end(reason);
        return;
    }
    m_problem = reason;
    m_isDialing = false;
    if (!std::exchange(m_isAway, true)) {
        // One who was still waiting for their character waits on.
        if (m_hasEntered && !m_place) {
            m_place = Place{.character = characterName(), .worn = m_worn};
        }
        Q_EMIT oocReceived(m_server.name, tr("%1 Trying to connect again.").arg(reason), true);
    }
    m_retryTimer.start(m_pause);
    m_pause = std::min(2 * m_pause, longestPause);
    Q_EMIT awayChanged();
}

void Room::reconnect()
{
    if (!m_isAway || std::exchange(m_isDialing, true)) {
        return;
    }
    m_retryTimer.stop();
    disconnect(m_connection->firstPlayer().get());
    // The new server state comes with the new connection; this is what it only tells when there is something to tell.
    m_isModerator = false;
    m_isMuted = false;
    m_players.clear();
    m_commands = {};
    m_health.fill(std::nullopt);
    m_recordsTestimony = false;
    m_clocks.fill({});
    m_connection = m_dial();
    followConnection();
    Q_EMIT playersChanged();
    Q_EMIT commandsChanged();
    Q_EMIT courtChanged();
    Q_EMIT clocksChanged();
    Q_EMIT mutedChanged();
    m_connection->open();
}

void Room::onReady()
{
    m_wasReady = true;
    if (!m_isAway) {
        Q_EMIT ready();
        return;
    }
    m_isAway = false;
    m_isDialing = false;
    m_problem.clear();
    m_pause = firstPause;
    Q_EMIT oocReceived(m_server.name, tr("Connected again."), true);
    Q_EMIT awayChanged();
    takePlace();
}

void Room::takePlace()
{
    if (!m_place || m_isAway) {
        return;
    }
    const auto character = static_cast<int>(m_characters.indexOf(m_place->character));
    // The server can take a while to notice that the old connection is gone, and the character is taken until then.
    if (character < 0 || isTaken(character)) {
        if (!m_place->isWatching) {
            m_place->isWatching = true;
            Q_EMIT pickRequested(courtroom::noCharacter, QPrivateSignal());
        }
        return;
    }
    m_wearNext.emplace(character, m_place->worn);
    Q_EMIT pickRequested(character, QPrivateSignal());
}

void Room::onPicked(int character)
{
    m_character = character >= 0 && character < m_characters.size() ? std::optional(character) : std::nullopt;
    m_hasEntered = true;
    const auto next = std::exchange(m_wearNext, std::nullopt);
    m_worn = next && next->first == character ? next->second : QString();
    if (m_place) {
        // The player has asked for nothing and stays on their screen.
        if (m_character || m_place->character.isEmpty()) {
            m_place.reset();
        }
        Q_EMIT changed();
        return;
    }
    Q_EMIT changed();
    Q_EMIT entered();
}

void Room::takeAreas(const QList<courtroom::Area> &areas)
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

QString Room::areaName() const
{
    const auto own = std::ranges::find(m_players, m_number, &courtroom::Player::id);
    return own != m_players.cend() ? m_areas.value(own->areaId).name : QString();
}

void Room::callModerator(const QString &reason)
{
    Q_EMIT reportRequested(reason, std::nullopt, QPrivateSignal());
}

void Room::report(int player, const QString &reason)
{
    Q_EMIT reportRequested(reason, player, QPrivateSignal());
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
    m_place.reset();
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
