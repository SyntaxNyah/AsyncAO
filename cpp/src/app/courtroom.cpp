#include "app/courtroom.h"

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

namespace {

// AO2-Client's chat_ratelimit: a second Enter within this time is the same one.
constexpr std::chrono::milliseconds shortestPause{300};
constexpr qsizetype mostOocLines = 200;
// As far as AO2-Client lets a character be moved, in percent of the stage.
constexpr int farthestOffset = 100;

} // namespace

Courtroom::Courtroom(std::shared_ptr<Room> room, config::Settings &settings, media::MediaManager &media,
                     audio::Player &player)
    : m_room(std::move(room)), m_settings(settings), m_media(media), m_sprites(media), m_sounds(media),
      m_music(media, player), m_stage(m_viewport, media, m_sprites, m_sounds, player)
{
    connect(m_room.get(), &Room::changed, this, &Courtroom::followRoom);
    connect(m_room.get(), &Room::backgroundChanged, this, [this] { m_stage.setBackground(m_room->background()); });
    connect(m_room.get(), &Room::positionForced, this, [this](const QString &position) { m_position = position; });
    connect(m_room.get(), &Room::chatMessageReceived, this, &Courtroom::receive);
    connect(m_room.get(), &Room::oocReceived, this, &Courtroom::receiveOoc);
    connect(m_room.get(), &Room::songChanged, this,
            [this](const courtroom::Song &song) { m_music.play(song, m_room->assets()); });
    followRoom();
    m_stage.setBackground(m_room->background());
    // Those the server asked for while the player was joining.
    for (const ao2::MusicChannel channel : {ao2::MusicChannel::music, ao2::MusicChannel::ambience}) {
        if (const auto song = m_room->song(channel)) {
            m_music.play(*song, m_room->assets());
        }
    }
}

Courtroom::~Courtroom() = default;

void Courtroom::followRoom()
{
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
    useCharacterFile({});
    if (character.isEmpty() || m_room->assets().isEmpty()) {
        return;
    }
    m_media
        .get({.name = m_room->assets().characterFile(character), .otherSpellings = {}, .group = media::Group::Exact},
             media::Urgency::Now)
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

void Courtroom::useCharacterFile(const courtroom::CharacterFile &file)
{
    m_characterFile = file;
    m_position = file.position();
    m_emotes = file.emotes();
    m_emote = 0;
    m_playsPreanimation = false;
    Q_EMIT changed();
}

void Courtroom::receive(const std::shared_ptr<const courtroom::ChatMessage> &message)
{
    m_stage.add(message);
    if (m_room->character() == message->characterId) {
        m_text.clear();
        m_shout = ao2::ShoutModifier::none;
        m_playsPreanimation = false;
        Q_EMIT changed();
    }
}

void Courtroom::receiveOoc(const QString &name, const QString &text, bool isFromServer)
{
    if (m_oocLines.size() >= mostOocLines) {
        m_oocLines.removeFirst();
    }
    m_oocLines.append({.number = ++m_oocCount, .name = name, .text = text, .isFromServer = isFromServer});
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

void Courtroom::chooseEmote(qsizetype emote)
{
    if (emote < 0 || emote >= m_emotes.size()) {
        return;
    }
    m_playsPreanimation = emote == m_emote ? !m_playsPreanimation : m_emotes.at(emote).wantsPreanimation();
    m_emote = emote;
    Q_EMIT changed();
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
    m_pairing.offset = {.x = std::clamp(offset.x, -farthestOffset, farthestOffset),
                        .y = std::clamp(offset.y, -farthestOffset, farthestOffset)};
    Q_EMIT changed();
}

void Courtroom::setFlipped(bool isFlipped)
{
    m_pairing.isFlipped = isFlipped;
    Q_EMIT changed();
}

void Courtroom::say()
{
    if (m_emotes.isEmpty() || (m_sinceSaid.isValid() && m_sinceSaid.durationElapsed() < shortestPause)) {
        return;
    }
    m_sinceSaid.start();
    courtroom::OutgoingChatMessage message = courtroom::messageWith(m_emotes.at(m_emote), m_playsPreanimation);
    message.character = m_character;
    message.text = m_text;
    message.position = m_position;
    message.shout = m_shout;
    if (m_shout == ao2::ShoutModifier::custom) {
        message.customShout = m_customShout;
    }
    message.showname = m_characterFile.showname(m_character);
    message.partnerId = m_pairing.partner;
    message.isSpeakerInFront = m_pairing.isSpeakerInFront;
    message.offset = m_pairing.offset;
    message.isFlipped = m_pairing.isFlipped;
    m_room->say(message);
}

} // namespace ao::app

#include "moc_courtroom.cpp"
