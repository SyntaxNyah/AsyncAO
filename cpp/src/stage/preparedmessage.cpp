#include "stage/preparedmessage.h"

#include <algorithm>
#include <array>
#include <utility>

namespace ao::stage {

using courtroom::EmotePicture;

namespace {

// How long it takes to play once. A still picture takes no time, as in AO2-Client.
std::optional<std::chrono::milliseconds> lengthOf(const SpritePointer &sprite)
{
    if (sprite == nullptr || !sprite->isDone || sprite->picture.isEmpty()) {
        return std::nullopt;
    }
    constexpr std::chrono::milliseconds none{0};
    return sprite->picture.size() == 1 ? none : std::chrono::ceil<std::chrono::milliseconds>(sprite->picture.length());
}

bool isComplete(const SpritePointer &sprite)
{
    return sprite == nullptr || sprite->isDone;
}

bool canBeShown(const SpritePointer &sprite)
{
    return isComplete(sprite) || !sprite->picture.isEmpty();
}

} // namespace

PreparedMessage::PreparedMessage(std::shared_ptr<const courtroom::ChatMessage> message,
                                 courtroom::AssetAddresses assets, media::MediaManager &media, Sprites &sprites,
                                 Sounds &sounds, QObject *parent)
    : QObject(parent), m_message(std::move(message)), m_assets(std::move(assets)), m_media(media), m_sprites(sprites),
      m_sounds(sounds)
{
    readFile(m_speakerFile, m_message->character);
    if (m_message->partner) {
        readFile(m_partnerFile, m_message->partner->folder);
    }
    askForPictures();
    if (m_message->sound) {
        askForSound(&Heard::message, {m_assets.sound(m_message->sound->name)}, media::Group::Sound);
    }
}

void PreparedMessage::readFile(courtroom::CharacterFile &target, const QString &character)
{
    ++m_missing;
    const auto take = [this, &target](const media::MediaResult &found) {
        if (found) {
            target = courtroom::CharacterFile(found->bytes);
        }
        if (&target == &m_speakerFile) {
            useSpeakerFile();
        }
        finishOne();
    };
    if (character.isEmpty() || m_assets.isEmpty()) {
        QtFuture::makeReadyValueFuture(media::MediaResult(std::unexpected(media::MediaError()))).then(this, take);
        return;
    }
    m_media
        .get({.name = m_assets.characterFile(character), .otherSpellings = {}, .group = media::Group::Exact},
             media::Urgency::Now)
        .then(this, take);
}

void PreparedMessage::askForPictures()
{
    const courtroom::ChatMessage &message = *m_message;
    if (message.emote.isEmpty()) {
        return;
    }
    const auto emote = [this](const QString &character, const QString &name, EmotePicture picture) {
        return m_sprites.get(m_assets.emote(character, name, picture), media::Group::Sprite);
    };
    if (message.preanimation) {
        m_pictures.preanimation = m_sprites.get({m_assets.preanimation(message.character, message.preanimation->name)},
                                                media::Group::Sprite);
    }
    m_pictures.idle = emote(message.character, message.emote, EmotePicture::Idle);
    if (!message.text.isEmpty()) {
        m_pictures.talking = emote(message.character, message.emote, EmotePicture::Talking);
        m_pictures.afterText = emote(message.character, message.emote, EmotePicture::AfterText);
    }
    if (message.partner) {
        m_pictures.partner = emote(message.partner->folder, message.partner->emote, EmotePicture::Idle);
    }
}

void PreparedMessage::useSpeakerFile()
{
    const courtroom::ChatMessage &message = *m_message;
    const QString chatbox = m_speakerFile.chatbox();
    if (message.shout != ao2::ShoutModifier::none) {
        m_pictures.shout
            = m_sprites.get(m_assets.shoutPicture(message.character, chatbox, message.shout, message.customShout),
                            media::Group::Picture);
        askForSound(&Heard::shout, m_assets.shoutSound(message.character, chatbox, message.shout, message.customShout),
                    media::Group::Sound);
    }
    if (message.zooms) {
        m_pictures.speedLines
            = m_sprites.get(m_assets.speedLines(message.character, chatbox, message.position), media::Group::Picture);
    }
    if (!message.text.isEmpty()) {
        askForSound(&Heard::blip, m_assets.blips(message.blipName.isEmpty() ? m_speakerFile.blips() : message.blipName),
                    media::Group::Blip);
    }
}

void PreparedMessage::askForSound(audio::SoundPointer Heard::*target, const QList<QUrl> &names, media::Group group)
{
    ++m_missing;
    m_sounds.get(names, group).then(this, [this, target](const audio::SoundPointer &sound) {
        m_heard.*target = sound;
        finishOne();
    });
}

void PreparedMessage::finishOne()
{
    --m_missing;
    Q_EMIT changed();
}

QString PreparedMessage::showname() const
{
    return m_message->showname.isEmpty() ? m_speakerFile.showname(m_message->character) : m_message->showname;
}

bool PreparedMessage::isReady() const
{
    const std::array complete{&m_pictures.shout, &m_pictures.preanimation};
    const std::array begun{&m_pictures.idle, &m_pictures.talking, &m_pictures.partner, &m_pictures.speedLines};
    return m_missing == 0 && std::ranges::all_of(complete, [](const auto *sprite) { return isComplete(*sprite); })
        && std::ranges::all_of(begun, [](const auto *sprite) { return canBeShown(*sprite); });
}

courtroom::PictureLengths PreparedMessage::lengths() const
{
    return {.shout = lengthOf(m_pictures.shout),
            .preanimation = lengthOf(m_pictures.preanimation),
            .afterText = lengthOf(m_pictures.afterText)};
}

} // namespace ao::stage

#include "moc_preparedmessage.cpp"
