// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtroom.h"

#include "app/stageoptions.h"

#include <QRandomGenerator>

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// AO2-Client's chat_ratelimit: a second Enter within this time is the same one.
constexpr std::chrono::milliseconds shortestPause{300};
// AO2-Client's wtce_max_time and verdict_max_time.
constexpr std::chrono::seconds healthChangeTime{2};
// Two players on a server should not get the same spare name.
constexpr int spareNames = 10000;
// AO2-Client's log_maximum.
// As far as AO2-Client lets a character be moved, in percent of the stage.
constexpr int farthestOffset = 100;

LogLine lineOf(const courtroom::ChatMessage &message, const QString &name)
{
    const courtroom::MessageText text = courtroom::readMessageText(message.text, message.textColor, {});
    return {.kind = LogLine::Kind::Message,
            .name = name,
            .character = message.character,
            .text = text.text,
            .styles = text.styles};
}

} // namespace

Courtroom::Courtroom(std::shared_ptr<Room> room, config::Settings &settings, passwords::PasswordStore &passwords,
                     Inventory &inventory, media::MediaManager &media, audio::AudioPlayer &player)
    : m_room(std::move(room)), m_login(*m_room, settings, passwords), m_settings(settings), m_media(media),
      m_sprites(media), m_sounds(media), m_music(media, player),
      m_stage(m_viewports, media, m_sprites, m_sounds, player), m_messageSound(media), m_inventory(inventory),
      m_evidence(*m_room, inventory), m_evidencePictures(*m_room, media), m_positions(*m_room, m_stage, media),
      m_announcements(m_stage, m_sprites, m_sounds, media, player), m_player(player),
      m_spareOocName(u"AsyncAO%1"_s.arg(QRandomGenerator::global()->bounded(spareNames)))
{
    connect(m_room.get(), &Room::changed, this, &Courtroom::onRoomChanged);
    connect(m_room.get(), &Room::backgroundChanged, this, [this] { m_stage.setBackground(m_room->background()); });
    connect(m_room.get(), &Room::positionForced, this, &Courtroom::setPosition);
    connect(m_room.get(), &Room::courtChanged, this, [this] {
        m_announcements.setTestimony(m_room->recordsTestimony());
        Q_EMIT changed();
    });
    connect(m_room.get(), &Room::animationPlayed, &m_announcements, &Announcements::announce);
    connect(&m_announcements, &Announcements::changed, this, &Courtroom::changed);
    connect(m_room.get(), &Room::healthChanged, this, [this](ao2::PenaltyBar bar, int before) {
        m_healthChanges.at(static_cast<std::size_t>(bar)) = {.number = ++m_healthChangeCount, .before = before};
        m_healthChangeEnd.start();
    });
    connect(this, &Courtroom::changed, &m_pairPlace, &PairPlaceSender::sendIfChanged);
    connect(m_room.get(), &Room::pairGroupChanged, &m_pairPlace, &PairPlaceSender::sendIfChanged);
    connect(m_room.get(), &Room::commentaryBegan, &m_stage, &stage::Stage::giveStageTo);
    m_healthChangeEnd.setSingleShot(true);
    m_healthChangeEnd.setInterval(healthChangeTime);
    connect(&m_healthChangeEnd, &QTimer::timeout, this, [this] {
        m_healthChanges = {};
        Q_EMIT changed();
    });
    connect(&m_stage, &stage::Stage::backgroundFileChanged, this, &Courtroom::changed);
    connect(m_room.get(), &Room::chatMessageReceived, this, &Courtroom::receive);
    connect(m_room.get(), &Room::oocReceived, this, &Courtroom::receiveOoc);
    connect(m_room.get(), &Room::moderatorCalled, this, [this](const QString &text) {
        receiveOoc({}, text, true);
        if (m_settings.moderatorCalls()) {
            alertPlayer(m_settings.moderatorCallSound(), text);
        }
    });
    connect(m_room.get(), &Room::noticeReceived, this, [this](const QString &text) {
        constexpr qsizetype mostNotices = 20;
        if (m_notices.size() < mostNotices) {
            m_notices.append(text);
            Q_EMIT noticesChanged();
            Q_EMIT playerCalled(text);
        }
    });
    connect(m_room.get(), &Room::pairInvitationChanged, this, [this] {
        if (const auto &invitation = m_room->pairInvitation()) {
            Q_EMIT playerCalled(tr("%1 wants to pair with you.").arg(invitation->name));
        }
    });
    connect(&m_stage, &stage::Stage::began, this, [this](const stage::PreparedMessage &message) {
        remember(message.message());
        logMessage(message.message(), message.speakerFile());
    });
    connect(&m_stage, &stage::Stage::skipped, this,
            [this](const courtroom::ChatMessage &message) { logMessage(message, {}); });
    connect(&m_stage, &stage::Stage::evidenceChanged, this, &Courtroom::updateShownEvidence);
    connect(m_room.get(), &Room::songChanged, this, [this](const courtroom::Song &song) {
        m_music.play(song, m_room->assets());
        logSong(song);
    });
    connect(&m_settings, &config::Settings::valueChanged, this, &Courtroom::useSettings);
    useSettings();
    onRoomChanged();
    m_announcements.setTestimony(m_room->recordsTestimony());
    m_stage.setBackground(m_room->background());
    // Those the server asked for while the player was joining.
    for (const ao2::MusicChannel channel : {ao2::MusicChannel::music, ao2::MusicChannel::ambience}) {
        if (const auto song = m_room->song(channel)) {
            m_music.play(*song, m_room->assets());
            logSong(*song);
        }
    }
}

Courtroom::~Courtroom() = default;

void Courtroom::onRoomChanged()
{
    m_announcements.setAssets(m_room->assets());
    m_stage.setAssets(m_room->assets());
    if (!m_room->character()) {
        m_shout = ao2::ShoutModifier::none;
    }
    if (m_pairing.partner && m_room->characters().value(*m_pairing.partner) != m_pairing.partnerName) {
        m_pairing.partner.reset();
        m_pairing.partnerName.clear();
        Q_EMIT changed();
    }
    const QString character = m_room->worn().isEmpty() ? m_room->characterName() : m_room->worn();
    if (character == m_character) {
        return;
    }
    m_character = character;
    m_position.clear();
    useCharacterFile({});
    m_messageSound.setCharacter(m_room->assets(), character);
    if (character.isEmpty() || m_room->assets().isEmpty()) {
        return;
    }
    m_media.get({.name = m_room->assets().characterFile(character)}, media::Urgency::Now)
        .then(this, [this, character](const media::MediaResult &found) {
            if (character != m_character) {
                return;
            }
            if (found) {
                useCharacterFile(courtroom::CharacterFile(found->bytes));
            }
            const bool hasShout = std::ranges::contains(customShouts(), m_customShout, &courtroom::CustomShout::file);
            if (m_shout == ao2::ShoutModifier::custom && !hasShout) {
                m_shout = ao2::ShoutModifier::none;
                Q_EMIT changed();
            }
        });
}

void Courtroom::useSettings()
{
    m_stage.setOptions(stageOptions(m_settings));
}

void Courtroom::findEffects()
{
    const QList<QUrl> names = m_room->assets().effectFiles(m_characterFile.effects());
    m_effectFolder = names.constLast().toString();
    m_effectFiles = QList<courtroom::EffectFile>(names.size());
    m_sceneExtras.effect.clear();
    for (qsizetype i = 0; i < names.size(); ++i) {
        if (names.at(i).isEmpty()) {
            continue;
        }
        m_media.get({.name = names.at(i)})
            .then(this, [this, folder = m_effectFolder, i](const media::MediaResult &found) {
                if (found && folder == m_effectFolder) {
                    m_effectFiles[i] = courtroom::EffectFile(found->bytes);
                    Q_EMIT changed();
                }
            });
    }
}

QStringList Courtroom::effects() const
{
    QStringList names;
    if (m_room->character() && m_room->features().has(courtroom::feature::effects)) {
        for (const courtroom::EffectFile &file : m_effectFiles) {
            names += file.names();
        }
        names.removeDuplicates();
    }
    return names;
}

void Courtroom::setSceneExtras(const SceneExtras &extras)
{
    m_sceneExtras = extras;
    Q_EMIT changed();
}

void Courtroom::useCharacterFile(const courtroom::CharacterFile &file)
{
    m_characterFile = file;
    m_emotes = file.emotes();
    m_emote = 0;
    m_lookedAtEmote.reset();
    m_playsPreanimation = false;
    findEffects();
    Q_EMIT changed();
}

void Courtroom::receive(const std::shared_ptr<const courtroom::ChatMessage> &received)
{
    if (isUnwanted(received->characterId)) {
        return;
    }
    const auto message = asWanted(received, m_settings);
    if (message->characterId >= 0 && m_room->character() == message->characterId) {
        logWaiting(message);
    }
    m_stage.add(message);
    if (m_room->character() == message->characterId) {
        if (!std::exchange(m_lastMessageWasNotDraft, false)) {
            // As in AO2-Client, so that the next text does not stick to this one.
            write(isAdditive() ? u" "_s : QString());
        }
        m_shout = ao2::ShoutModifier::none;
        // As in AO2-Client: not when the message could not play it.
        if (!m_settings.keepsSound() && (m_playsPreanimation || m_settings.soundWithoutPreanimation())) {
            m_messageSound.choose(std::nullopt);
        }
        m_playsPreanimation = false;
        m_evidence.setPresented(false);
        const QString effect = m_sceneExtras.effect;
        const bool stays = courtroom::effectProperty(m_effectFiles, effect, u"sticky"_s).startsWith(u"true");
        m_sceneExtras = {.effect = stays ? effect : QString()};
        Q_EMIT changed();
    }
}

void Courtroom::updateShownEvidence()
{
    m_shownEvidence.reset();
    const auto &evidence = m_stage.evidence();
    if (evidence && evidence->index < m_room->evidence().size()) {
        m_shownEvidence = {.index = evidence->index,
                           .item = m_room->evidence().at(evidence->index),
                           .isOnTheLeft = evidence->isOnTheLeft,
                           .isAgain = m_lastPresented == evidence->index};
        m_lastPresented = evidence->index;
    }
    Q_EMIT changed();
}

CourtState Courtroom::courtState() const
{
    return {.recordsTestimony = m_room->recordsTestimony(),
            .health = {m_room->health(ao2::PenaltyBar::defense), m_room->health(ao2::PenaltyBar::prosecution)},
            .changes = m_healthChanges};
}

bool Courtroom::isJudge() const
{
    switch (m_room->judgeState()) {
    case ao2::JudgeState::shown:
        return true;
    case ao2::JudgeState::hidden:
        return false;
    case ao2::JudgeState::by_position:
        break;
    }
    return m_stage.backgroundFile().isJudge(position());
}

void Courtroom::changeHealth(ao2::PenaltyBar bar, int change)
{
    const int health = m_room->health(bar).value_or(courtroom::highestHealth);
    // What is asked for can be any number.
    const int wanted = std::clamp(health + std::clamp(change, -courtroom::highestHealth, courtroom::highestHealth), 0,
                                  courtroom::highestHealth);
    if (wanted != health) {
        m_room->setHealth(bar, wanted);
    }
}

void Courtroom::playSound(const QString &name)
{
    m_sounds.play(m_room->assets().sound(name), m_player);
}

QList<LogLine> Courtroom::log() const
{
    QList<LogLine> lines = m_log;
    for (const WaitingLine &waiting : m_waiting) {
        lines.append(waiting.line);
    }
    return lines;
}

// There are never more than the stage has in its queue.
void Courtroom::logWaiting(const std::shared_ptr<const courtroom::ChatMessage> &message)
{
    LogLine line = lineOf(*message, message->showname.trimmed().isEmpty() ? usualShowname() : message->showname);
    line.number = ++m_logCount;
    line.isOwn = true;
    line.isWaiting = true;
    line.time = QDateTime::currentDateTime();
    m_waiting.append({.message = message, .line = line});
    Q_EMIT logChanged();
}

// When it begins, as in AO2-Client, so that nobody reads ahead of the stage.
void Courtroom::logMessage(const courtroom::ChatMessage &message, const courtroom::CharacterFile &speaker)
{
    const QString name = message.showname.trimmed().isEmpty() ? speaker.showname(message.character) : message.showname;
    // By the message itself, because the player can have another character by now.
    const bool isOwn
        = m_waiting.removeIf([&message](const WaitingLine &waiting) { return waiting.message.get() == &message; }) > 0;
    if (message.shout != ao2::ShoutModifier::none) {
        addToLog({.kind = LogLine::Kind::Shout,
                  .name = name,
                  .character = message.character,
                  .text = speaker.shoutText(message.shout, message.customShout),
                  .styles = {},
                  .isOwn = isOwn});
    }
    if (message.evidence && *message.evidence < m_room->evidence().size()) {
        addToLog({.kind = LogLine::Kind::Evidence,
                  .name = name,
                  .character = message.character,
                  .text = m_room->evidence().at(*message.evidence).name,
                  .styles = {},
                  .isOwn = isOwn});
    } else {
        m_lastPresented.reset();
    }
    LogLine line = lineOf(message, name);
    line.isOwn = isOwn;
    line.hasCallword = hasCallword(message.text);
    if (line.hasCallword) {
        alertPlayer(m_settings.callwordSound(), u"%1: %2"_s.arg(name, line.text));
    }
    // Somebody who only changes their pose is there once.
    const bool isRepeated = !m_log.isEmpty() && line.text.trimmed().isEmpty() && m_log.constLast().name == name
        && m_log.constLast().kind == LogLine::Kind::Message && m_log.constLast().text.trimmed().isEmpty();
    if (!isRepeated) {
        addToLog(line);
    }
    Q_EMIT logChanged();
}

// Any part of the text counts, as in AO2-Client.
bool Courtroom::hasCallword(const QString &text) const
{
    const QStringList words = m_settings.callwords().split(u',', Qt::SkipEmptyParts);
    return std::ranges::any_of(words, [&text](const QString &word) {
        const QString wanted = word.trimmed();
        return !wanted.isEmpty() && text.contains(wanted, Qt::CaseInsensitive);
    });
}

void Courtroom::alertPlayer(const QString &sound, const QString &text)
{
    if (!sound.isEmpty()) {
        playSound(sound);
    }
    Q_EMIT playerCalled(text);
}

void Courtroom::logSong(const courtroom::Song &song)
{
    // The server's own songs have nobody.
    if (song.characterId < 0 || song.characterId >= m_room->characters().size() || isUnwanted(song.characterId)) {
        return;
    }
    addToLog({.kind = song.track.isEmpty() ? LogLine::Kind::Silence : LogLine::Kind::Song,
              .name = song.showname.isEmpty() || !m_settings.showsShownames()
                  ? m_room->characters().at(song.characterId)
                  : song.showname,
              .character = m_room->characters().at(song.characterId),
              .text = courtroom::songName(song.track),
              .styles = {},
              .isOwn = m_room->character() == song.characterId});
    Q_EMIT logChanged();
}

void Courtroom::addToLog(LogLine line)
{
    line.number = ++m_logCount;
    line.time = QDateTime::currentDateTime();
    m_log.append(line);
    shortenLogs();
    Q_EMIT logged(line);
}

void Courtroom::shortenLogs()
{
    const qsizetype maximumLines = m_settings.logLength();
    m_log.remove(0, std::max<qsizetype>(m_log.size() - maximumLines, 0));
    m_oocLines.remove(0, std::max<qsizetype>(m_oocLines.size() - maximumLines, 0));
}

void Courtroom::receiveOoc(const QString &name, const QString &text, bool isFromServer)
{
    const OocLine line{.number = ++m_oocCount,
                       .name = name,
                       .text = text,
                       .isFromServer = isFromServer,
                       .time = QDateTime::currentDateTime()};
    m_oocLines.append(line);
    shortenLogs();
    Q_EMIT oocLogged(line);
    Q_EMIT oocChanged();
}

bool Courtroom::sayOoc()
{
    if (oocName().trimmed().isEmpty()) {
        return false;
    }
    if (!m_oocText.isEmpty()) {
        m_room->sayOoc(oocName(), m_oocText);
        m_oocText.clear();
        Q_EMIT oocChanged();
    }
    return true;
}

bool Courtroom::sayOoc(const QString &text)
{
    if (oocName().trimmed().isEmpty()) {
        return false;
    }
    m_room->sayOoc(oocName(), text);
    return true;
}

void Courtroom::chooseEmote(qsizetype emote)
{
    if (emote < 0 || emote >= m_emotes.size()) {
        return;
    }
    m_playsPreanimation = emote == m_emote ? !m_playsPreanimation : m_emotes.at(emote).wantsPreanimation();
    m_emote = emote;
    if (m_lookedAtEmote) {
        m_lookedAtEmote = emote;
    }
    Q_EMIT changed();
}

void Courtroom::lookAtEmote(std::optional<qsizetype> emote)
{
    if (emote && (*emote < 0 || *emote >= m_emotes.size())) {
        return;
    }
    if (std::exchange(m_lookedAtEmote, emote) != emote) {
        Q_EMIT changed();
    }
}

QList<courtroom::CustomShout> Courtroom::customShouts() const
{
    if (!m_room->features().has(courtroom::feature::customShouts)) {
        return {};
    }
    return m_characterFile.customShouts();
}

qsizetype Courtroom::customShout() const
{
    const QList<courtroom::CustomShout> shouts = customShouts();
    const auto chosen = std::ranges::find(shouts, m_customShout, &courtroom::CustomShout::file);
    return chosen != shouts.end() ? std::distance(shouts.begin(), chosen) : 0;
}

void Courtroom::chooseShout(ao2::ShoutModifier shout)
{
    if (!m_room->character()) {
        return;
    }
    if (shout == m_shout) {
        m_shout = ao2::ShoutModifier::none;
    } else if (shout == ao2::ShoutModifier::custom) {
        chooseCustomShout(customShout());
        return;
    } else {
        m_shout = shout;
    }
    Q_EMIT changed();
}

void Courtroom::chooseCustomShout(qsizetype shout)
{
    const QList<courtroom::CustomShout> shouts = customShouts();
    if (!m_room->character() || shout < 0 || shout >= shouts.size()) {
        return;
    }
    m_customShout = shouts.at(shout).file;
    m_shout = ao2::ShoutModifier::custom;
    Q_EMIT changed();
}

void Courtroom::setPlaysPreanimation(bool plays)
{
    m_playsPreanimation = plays;
    Q_EMIT changed();
}

void Courtroom::setImmediate(bool isImmediate)
{
    m_isImmediate = isImmediate;
    Q_EMIT changed();
}

void Courtroom::setAdditive(bool isAdditive)
{
    m_isAdditive = isAdditive;
    if (isAdditive) {
        write(u' ' + m_text);
    }
    Q_EMIT changed();
}

void Courtroom::pickColor(ao2::TextColor color)
{
    if (selectedText().isEmpty()) {
        m_textColor = color;
    } else {
        // As in AO2-Client.
        m_textColor = ao2::TextColor::white;
        setDraft(courtroom::withColor(draft(), color));
        return;
    }
    static_cast<void>(colorWritten());
    Q_EMIT changed();
}

bool Courtroom::colorWritten()
{
    QList<courtroom::WrittenPiece> colors;
    const courtroom::MessageText read = courtroom::readMessageText(m_text, m_textColor, {});
    for (const courtroom::WrittenPiece &piece : read.written) {
        if (colors.isEmpty() || colors.constLast().color != piece.color || colors.constLast().isCode != piece.isCode) {
            colors.append(piece);
        } else {
            colors.last().length += piece.length;
        }
    }
    const auto isUsual = [](const courtroom::WrittenPiece &piece) {
        return piece.color == courtroom::LetterColor(ao2::TextColor::white) && !piece.isCode;
    };
    if (std::ranges::all_of(colors, isUsual)) {
        colors.clear();
    }
    return std::exchange(m_writtenColors, colors) != colors;
}

bool Courtroom::isUnwanted(int character) const
{
    return m_mutedCharacters.contains(character) && m_room->character() != character;
}

void Courtroom::muteCharacter(int character, bool isMuted)
{
    if (character < 0 || character >= m_room->characters().size() || (isMuted && m_room->character() == character)) {
        return;
    }
    if (isMuted) {
        m_mutedCharacters.insert(character);
    } else {
        m_mutedCharacters.remove(character);
    }
    Q_EMIT mutedCharactersChanged();
}

void Courtroom::closeNotice()
{
    if (!m_notices.isEmpty()) {
        m_notices.removeFirst();
        Q_EMIT noticesChanged();
    }
}

void Courtroom::announce(ao2::RTAnimation animation)
{
    if (m_room->isListening()) {
        m_room->playAnimation(animation);
    }
}

void Courtroom::playSong(const QString &track)
{
    if (m_room->isListening()) {
        m_room->playSong(track, showname(), m_songEffects);
    }
}

std::optional<int> Courtroom::partner() const
{
    if (!m_room->features().has(courtroom::feature::pairGroups)) {
        return m_pairing.partner;
    }
    const QList<int> pair = m_room->pairGroup().joined();
    if (pair.size() != 2) {
        return std::nullopt;
    }
    const int other = pair.constFirst() == m_room->number() ? pair.constLast() : pair.constFirst();
    return characterOf(other);
}

std::optional<int> Courtroom::characterOf(int player) const
{
    const QList<courtroom::PlayerInfo> &players = m_room->players();
    const auto found = std::ranges::find(players, player, &courtroom::PlayerInfo::id);
    const int character = found != players.end() ? m_room->characterNamed(found->character) : -1;
    return character >= 0 ? std::optional(character) : std::nullopt;
}

QList<PairFigure> Courtroom::pairFigures() const
{
    if (!m_room->features().has(courtroom::feature::pairGroups)) {
        if (!m_pairing.partner || m_pairing.partner == m_room->character()) {
            return {};
        }
        const SeenFigure seen = lastSeen(*m_pairing.partner).value_or(SeenFigure());
        return {{.character = *m_pairing.partner,
                 .offset = seen.offset,
                 .isFlipped = seen.isFlipped,
                 .isInFront = !m_pairing.isSpeakerInFront}};
    }
    const courtroom::PairGroup &group = m_room->pairGroup();
    // There, everybody has the stage for themselves.
    if (group.layout == courtroom::PairLayout::Commentary) {
        return {};
    }
    const bool isPair = group.joined().size() == 2;
    QList<PairFigure> figures;
    bool isInFront = true;
    for (const courtroom::PairGroup::Member &member : group.members) {
        if (member.number == m_room->number()) {
            isInFront = false;
        } else if (const auto character = characterOf(member.number); character && !member.isInvited) {
            figures.prepend({.character = *character,
                             .offset = member.offset,
                             .isFlipped = member.isFlipped,
                             .isInFront = isPair ? !m_pairing.isSpeakerInFront : isInFront});
        }
    }
    return figures;
}

void Courtroom::choosePartner(int character)
{
    if (character < 0 || character >= m_room->characters().size()) {
        return;
    }
    const bool endsPairing = m_pairing.partner == character;
    m_pairing.partner = endsPairing ? std::nullopt : std::optional(character);
    m_pairing.partnerName = endsPairing ? QString() : m_room->characters().at(character);
    Q_EMIT changed();
}

void Courtroom::setSpeakerInFront(bool isInFront)
{
    m_pairing.isSpeakerInFront = isInFront;
    Q_EMIT changed();
}

void Courtroom::setOffset(ao2::Offset offset)
{
    if (!m_pairing.isXLocked) {
        m_pairing.offset.x = std::clamp(offset.x, -farthestOffset, farthestOffset);
    }
    if (!m_pairing.isYLocked) {
        m_pairing.offset.y = std::clamp(offset.y, -farthestOffset, farthestOffset);
    }
    Q_EMIT changed();
}

void Courtroom::centerOffset()
{
    m_pairing.offset = {.x = 0, .y = 0};
    Q_EMIT changed();
}

void Courtroom::setLocked(bool isXLocked, bool isYLocked)
{
    m_pairing.isXLocked = isXLocked;
    m_pairing.isYLocked = isYLocked;
    Q_EMIT changed();
}

std::optional<SeenFigure> Courtroom::lastSeen(int character) const
{
    const auto seen = m_seen.constFind(character);
    // The server can have another list by now.
    const bool isSame = seen != m_seen.cend() && seen->name == m_room->characters().value(character);
    return isSame ? std::optional(*seen) : std::nullopt;
}

void Courtroom::remember(const courtroom::ChatMessage &message)
{
    const QStringList &characters = m_room->characters();
    const auto add = [&](int id, const QString &folder, const QString &emote, ao2::Offset offset, bool isFlipped,
                         const look::Look &look) {
        if (id >= 0 && id < characters.size() && !emote.isEmpty()) {
            m_seen.insert(id,
                          {.name = characters.at(id),
                           .folder = folder,
                           .emote = emote,
                           .offset = offset,
                           .isFlipped = isFlipped,
                           .look = look});
        }
    };
    add(message.characterId, message.character, message.emote, message.offset, message.isFlipped, message.look);
    if (const auto &partner = message.partner) {
        add(partner->characterId, partner->folder, partner->emote, partner->offset, partner->isFlipped, partner->look);
    }
    if (const auto &group = message.group) {
        for (const courtroom::PairScene::Figure &figure : group->figures) {
            add(characterOf(figure.number).value_or(-1), figure.folder, figure.emote, figure.offset, figure.isFlipped,
                figure.look);
        }
    }
}

void Courtroom::setFlipped(bool isFlipped)
{
    m_pairing.isFlipped = isFlipped;
    Q_EMIT changed();
}

void Courtroom::setLook(const look::Look &look)
{
    m_settings.look.set(look::writeLook(look));
    Q_EMIT changed();
}

void Courtroom::setLetterEffect(look::LetterEffect effect)
{
    m_settings.letterEffect.set(look::nameOf(effect));
    Q_EMIT changed();
}

void Courtroom::setPosition(const QString &position)
{
    m_position = position;
    Q_EMIT changed();
}

void Courtroom::moveTo(const QString &position)
{
    setPosition(position);
    // Also when it stays the same here, as the server can have another one.
    if (const QString now = this->position(); !now.isEmpty()) {
        sendServerCommand(u"/pos %1"_s.arg(now));
    }
}

void Courtroom::sendServerCommand(const QString &command)
{
    const QString name = oocName().trimmed();
    m_room->sayOoc(name.isEmpty() ? m_spareOocName : name, command);
}

void Courtroom::write(const QString &text)
{
    const bool hasEffects = !m_wordEffects.isEmpty();
    m_wordEffects = look::afterEdit(m_wordEffects, m_text, text);
    m_text = text;
    if (colorWritten() || hasEffects) {
        Q_EMIT changed();
    }
}

void Courtroom::setDraft(const courtroom::Draft &draft)
{
    m_text = draft.text;
    m_wordEffects = draft.effects;
    static_cast<void>(colorWritten());
    Q_EMIT changed();
    Q_EMIT draftChanged(draft.start, draft.length);
}

bool Courtroom::selectText(qsizetype start, qsizetype length)
{
    const bool isAnother = length != m_selection.length || (length > 0 && start != m_selection.start);
    m_selection.start = start;
    m_selection.length = length;
    // The cursor moves with every letter that is typed.
    if (isAnother) {
        Q_EMIT changed();
    }
    return isAnother;
}

look::LetterEffect Courtroom::selectedEffect() const
{
    const auto found = std::ranges::find_if(m_wordEffects, [this](const look::EffectRange &range) {
        return range.start <= m_selection.start && range.start + range.length >= m_selection.start + m_selection.length;
    });
    return found != m_wordEffects.end() ? found->effect : look::LetterEffect::None;
}

void Courtroom::setSelectedEffect(look::LetterEffect effect)
{
    if (selectedText().isEmpty()) {
        return;
    }
    const qsizetype end = m_selection.start + m_selection.length;
    m_wordEffects.removeIf([this, end](const look::EffectRange &range) {
        return range.start < end && range.start + range.length > m_selection.start;
    });
    // One is left for the whole text.
    if (effect != look::LetterEffect::None && m_wordEffects.size() < look::mostLetterEffects - 1) {
        m_wordEffects.prepend({.start = m_selection.start, .length = m_selection.length, .effect = effect});
    }
    Q_EMIT changed();
}

void Courtroom::removeWordEffect(qsizetype index)
{
    if (index >= 0 && index < m_wordEffects.size()) {
        m_wordEffects.removeAt(index);
        Q_EMIT changed();
    }
}

// AO2-Client takes a heading for silence when the list has no song for it.
void Courtroom::stopSong(const ao2::MusicEffects &effects)
{
    if (!m_room->isListening()) {
        return;
    }
    const QStringList &music = m_room->musicList();
    QString silence = courtroom::stopSong;
    if (!music.contains(silence)) {
        const auto heading = std::ranges::find_if(music, [](const QString &entry) { return !entry.contains(u'.'); });
        if (heading != music.end()) {
            silence = *heading;
        }
    }
    m_room->playSong(silence, showname(), effects);
}

void Courtroom::say()
{
    if (send(m_text, m_wordEffects)) {
        m_lastMessageWasNotDraft = false;
    }
}

void Courtroom::say(const QString &text)
{
    if (send(text, {})) {
        m_lastMessageWasNotDraft = true;
    }
}

courtroom::PreanimationUse Courtroom::preanimationUse() const
{
    if (!m_playsPreanimation) {
        return courtroom::PreanimationUse::None;
    }
    // Servers get the text beside the preanimation in the same field as the showname.
    const bool playsWithText = m_isImmediate && m_room->features().has(courtroom::feature::shownames);
    return playsWithText ? courtroom::PreanimationUse::WithText : courtroom::PreanimationUse::BeforeText;
}

ao2::Effect Courtroom::effectForMessage() const
{
    // As in AO2-Client, a flash is an effect too where there is one.
    const QString flash = u"realization"_s;
    const bool isFlashAnEffect = m_sceneExtras.flashes && effects().contains(flash);
    const QString effect = m_sceneExtras.effect.isEmpty() && isFlashAnEffect ? flash : m_sceneExtras.effect;
    if (effect.isEmpty()) {
        return {};
    }
    QString sound = courtroom::effectProperty(m_effectFiles, effect, u"sound"_s);
    if (effect == flash && !m_characterFile.realizationSound().isEmpty()) {
        sound = m_characterFile.realizationSound();
    }
    if (!m_playsPreanimation && m_messageSound.replacesThatOfEffects()) {
        const QString silence = u"0"_s;
        sound = silence;
    }
    return {.name = effect, .folder = m_characterFile.effects(), .sound = sound};
}

bool Courtroom::send(const QString &text, const QList<look::EffectRange> &wordEffects)
{
    if (!m_room->isListening() || m_emotes.isEmpty()
        || (m_sinceSaid.isValid() && m_sinceSaid.durationElapsed() < shortestPause)) {
        return false;
    }
    m_sinceSaid.start();
    courtroom::OutgoingChatMessage message = courtroom::messageWith(m_emotes.at(m_emote), preanimationUse());
    m_messageSound.addTo(message, m_settings.soundWithoutPreanimation());
    message.textColor = m_textColor;
    message.isAdditive = isAdditive();
    message.character = m_character;
    message.text = text;
    message.position = position();
    message.shout = m_shout;
    if (m_shout == ao2::ShoutModifier::custom) {
        message.customShout = m_customShout;
    }
    if (const auto presented = m_evidence.presented()) {
        message.evidence = static_cast<int>(*presented);
    }
    message.blipName = m_characterFile.blips(m_emotes.at(m_emote));
    message.showname = showname().isEmpty() ? usualShowname() : showname();
    message.partnerId = partner();
    message.isSpeakerInFront = m_pairing.isSpeakerInFront;
    message.offset = m_pairing.offset;
    message.isFlipped = m_pairing.isFlipped;
    message.hasRealization = m_sceneExtras.flashes;
    message.shakesScreen = m_sceneExtras.shakes;
    message.slides = m_sceneExtras.slides;
    message.frameEffects = m_characterFile.frameEffects(m_emotes.at(m_emote), m_settings.frameEffects());
    message.effect = effectForMessage();
    message.look = look();
    // The first one that covers a letter counts.
    message.letterEffects
        = wordEffects + QList<look::EffectRange>{{.start = 0, .length = text.size(), .effect = letterEffect()}};
    if (m_shout == ao2::ShoutModifier::objection && m_settings.objectionStopsMusic()) {
        stopSong({});
    }
    m_room->say(message);
    return true;
}

} // namespace ao::app

#include "moc_courtroom.cpp"
