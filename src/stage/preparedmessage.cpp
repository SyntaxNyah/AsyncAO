// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/preparedmessage.h"

#include "courtroom/inifile.h"

#include <QFont>
#include <QFontMetricsF>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::stage {

using namespace Qt::StringLiterals;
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

PreparedMessage::PreparedMessage(std::shared_ptr<const courtroom::ChatMessage> message, const Extras &extras,
                                 courtroom::AssetAddresses assets, media::MediaManager &media, Sprites &sprites,
                                 Sounds &sounds, QObject *parent)
    : QObject(parent), m_message(std::move(message)), m_extras(extras), m_assets(std::move(assets)), m_media(media),
      m_sprites(sprites), m_sounds(sounds)
{
    readFile(m_speakerFile, m_message->character);
    for (const courtroom::Companion &companion : courtroom::companionsOf(*m_message)) {
        m_companions.push_back({.companion = companion, .picture = nullptr, .file = {}});
    }
    for (PreparedCompanion &beside : m_companions) {
        readFile(beside.file, beside.companion.folder);
    }
    if (m_message->frameEffects) {
        m_frameEvents = courtroom::readFrameEffects(*m_message->frameEffects);
        askForFrameSounds();
    }
    askForPictures();
    if (m_message->sound) {
        askForSound(&SoundSet::message, {m_assets.sound(m_message->sound->name)}, media::Group::Sound);
    }
}

void PreparedMessage::readFile(courtroom::CharacterFile &target, const QString &character)
{
    ++m_missing;
    const auto useFile = [this, &target](const media::MediaResult &found) {
        if (found) {
            target = courtroom::CharacterFile(found->bytes);
        }
        if (&target == &m_speakerFile) {
            useSpeakerFile();
        }
        finishOne();
    };
    if (character.isEmpty() || m_assets.isEmpty()) {
        QtFuture::makeReadyValueFuture(media::MediaResult(std::unexpected(media::MediaError()))).then(this, useFile);
        return;
    }
    m_media.get({.name = m_assets.characterFile(character)}, media::Urgency::Now).then(this, useFile);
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
    for (PreparedCompanion &beside : m_companions) {
        if (!beside.companion.emote.isEmpty()) {
            beside.picture = emote(beside.companion.folder, beside.companion.emote, EmotePicture::Idle);
        }
    }
}

void PreparedMessage::useSpeakerFile()
{
    const courtroom::ChatMessage &message = *m_message;
    const QString chatbox = m_speakerFile.chatbox();
    askForEffects();
    askForChatbox();
    askForSticker();
    if (message.shout != ao2::ShoutModifier::none) {
        m_pictures.shout
            = m_sprites.get(m_assets.shoutPicture(message.character, chatbox, message.shout, message.customShout),
                            media::Group::Picture);
        askForSound(&SoundSet::shout,
                    m_assets.shoutSound(message.character, chatbox, message.shout, message.customShout),
                    media::Group::Sound);
    }
    if (message.zooms) {
        m_pictures.speedLines
            = m_sprites.get(m_assets.speedLines(message.character, chatbox, message.position), media::Group::Picture);
    }
    if (!message.text.isEmpty()) {
        askForSound(&SoundSet::blip,
                    m_assets.blips(message.blipName.isEmpty() ? m_speakerFile.blips() : message.blipName),
                    media::Group::Blip);
    }
}

void PreparedMessage::askForFrameSounds()
{
    // Names that a message brings can be many.
    constexpr qsizetype mostSounds = 32;
    for (const courtroom::FrameEvent &event : std::as_const(m_frameEvents)) {
        if (!courtroom::isSound(event.sound) || m_frameSounds.contains(event.sound)
            || m_frameSounds.size() == mostSounds) {
            continue;
        }
        m_frameSounds.insert(event.sound, nullptr);
        // The message does not wait for it.
        m_sounds.get({m_assets.sound(event.sound)}, media::Group::Sound)
            .then(this,
                  [this, name = event.sound](const audio::SoundPointer &sound) { m_frameSounds.insert(name, sound); });
    }
}

// Which folders have them follows AO2-Client's do_flash and do_effect.
void PreparedMessage::askForEffects()
{
    const courtroom::ChatMessage &message = *m_message;
    const QString flash = u"realization"_s;
    const courtroom::MessageText text = courtroom::readMessageText(message.text, message.textColor, {});
    const bool flashes = message.hasRealization
        || std::ranges::contains(text.effects, courtroom::TextEffect::Flash, &courtroom::TimedEffect::effect)
        || std::ranges::contains(m_frameEvents, courtroom::FrameEvent::Kind::Flash, &courtroom::FrameEvent::kind);
    if (flashes) {
        const QString chatbox = m_speakerFile.chatbox();
        askForEffect(m_flash, chatbox.isEmpty() ? m_speakerFile.effects() : chatbox, flash);
    }
    if (message.effect) {
        askForEffect(m_effect, message.effect->folder.isEmpty() ? m_speakerFile.effects() : message.effect->folder,
                     message.effect->name);
    }
    QString sound = message.effect ? message.effect->sound : QString();
    if (message.hasRealization) {
        sound = m_speakerFile.realizationSound();
        if (sound.isEmpty()) {
            sound = u"sfx-realization"_s;
        }
    }
    if (courtroom::isSound(sound)) {
        askForSound(&SoundSet::effect, {m_assets.sound(sound)}, media::Group::Sound);
    }
}

void PreparedMessage::askForEffect(PreparedEffect &target, const QString &folder, const QString &name)
{
    target.picture = m_sprites.get(m_assets.effect(folder, name), media::Group::Picture);
    const QList<QUrl> names = m_assets.effectFiles(folder);
    const auto files = std::make_shared<QList<courtroom::EffectFile>>(names.size());
    for (qsizetype i = 0; i < names.size(); ++i) {
        if (names.at(i).isEmpty()) {
            continue;
        }
        ++m_missing;
        m_media.get({.name = names.at(i)}, media::Urgency::Now)
            .then(this, [this, &target, files, name, i](const media::MediaResult &found) {
                if (found) {
                    (*files)[i] = courtroom::EffectFile(found->bytes);
                }
                target.look = courtroom::effectLook(*files, name);
                finishOne();
            });
    }
}

void PreparedMessage::askForSound(audio::SoundPointer SoundSet::*target, const QList<QUrl> &names, media::Group group)
{
    ++m_missing;
    m_sounds.get(names, group).then(this, [this, target](const audio::SoundPointer &sound) {
        m_soundSet.*target = sound;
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

QString PreparedMessage::chatboxFolder() const
{
    const QString folder = m_speakerFile.chatbox();
    return m_extras.chatbox && folder.compare(u"default", Qt::CaseInsensitive) != 0 ? folder : QString();
}

void PreparedMessage::askForSticker()
{
    if (!m_extras.sticker || m_message->text.isEmpty() || m_message->character.isEmpty() || m_assets.isEmpty()) {
        return;
    }
    const QString folder = chatboxFolder();
    m_pictures.sticker = m_sprites.get(m_assets.sticker(m_message->character, folder), media::Group::Picture);
    if (folder.isEmpty()) {
        return;
    }
    m_media.get({.name = m_assets.shared(folder, u"config.ini"_s)}).then(this, [this](const media::MediaResult &found) {
        if (found) {
            m_stickerScaling = courtroom::pictureScaling(courtroom::IniFile(found->bytes).value({}, u"scaling"_s));
            Q_EMIT changed();
        }
    });
}

void PreparedMessage::askForChatbox()
{
    const QString folder = chatboxFolder();
    if (folder.isEmpty() || m_message->text.isEmpty()) {
        return;
    }
    using Picture = courtroom::AssetAddresses::ChatboxPicture;
    const bool hasName = !showname().trimmed().isEmpty();
    m_chatbox.usual
        = m_sprites.get(m_assets.chatbox(folder, hasName ? Picture::Usual : Picture::Nameless), media::Group::Picture);
    askForChatboxFile(&courtroom::ChatboxFiles::design, {m_assets.shared(folder, u"courtroom_design.ini"_s)});
    askForChatboxFile(&courtroom::ChatboxFiles::fonts, {m_assets.shared(folder, u"courtroom_fonts.ini"_s)});
    askForChatboxFile(&courtroom::ChatboxFiles::colors,
                      {m_assets.shared(folder, u"chat_config.ini"_s), m_assets.shared(folder, u"config.ini"_s)});
}

void PreparedMessage::askForChatboxFile(QByteArray courtroom::ChatboxFiles::*target, const QList<QUrl> &names)
{
    ++m_missing;
    ++m_chatbox.missingFiles;
    m_media
        .get({.name = names.constFirst(), .otherSpellings = names.sliced(1), .group = media::Group::Exact},
             media::Urgency::Now)
        .then(this, [this, target](const media::MediaResult &found) {
            if (found) {
                m_chatbox.files.*target = found->bytes;
            }
            if (--m_chatbox.missingFiles == 0) {
                useChatboxFiles();
            }
            finishOne();
        });
}

void PreparedMessage::useChatboxFiles()
{
    using Picture = courtroom::AssetAddresses::ChatboxPicture;
    m_chatbox.look = courtroom::readChatboxLook(m_chatbox.files);
    m_chatbox.files = {};
    const courtroom::ChatboxLook &look = m_chatbox.look;
    QFont font;
    if (!look.nameLetters.font.isEmpty()) {
        font.setFamily(look.nameLetters.font);
    }
    font.setBold(look.nameLetters.isBold);
    font.setPixelSize(std::max(qRound(look.nameLetters.size.value_or(courtroom::usualNameSize)), 1));
    const double needed = QFontMetricsF(font).horizontalAdvance(showname());
    if (look.extraNameWidth > 0 && needed > look.name.width()) {
        m_chatbox.wide = m_sprites.get(m_assets.chatbox(m_speakerFile.chatbox(), Picture::Wide), media::Group::Picture);
        if (needed > look.name.width() + look.extraNameWidth) {
            m_chatbox.widest
                = m_sprites.get(m_assets.chatbox(m_speakerFile.chatbox(), Picture::Widest), media::Group::Picture);
        }
    }
}

std::optional<PreparedChatbox> PreparedMessage::chatbox() const
{
    const auto isThere = [](const SpritePointer &sprite) { return sprite != nullptr && !sprite->picture.isEmpty(); };
    PreparedChatbox chatbox{.picture = {}, .look = m_chatbox.look};
    const SpritePointer *picture = &m_chatbox.usual;
    for (const SpritePointer *wider : {&m_chatbox.wide, &m_chatbox.widest}) {
        if (!isThere(*wider)) {
            break;
        }
        picture = wider;
        chatbox.look.name.setWidth(chatbox.look.name.width() + chatbox.look.extraNameWidth);
    }
    if (!isThere(*picture)) {
        return std::nullopt;
    }
    chatbox.picture = (*picture)->url;
    return chatbox;
}

bool PreparedMessage::isReady() const
{
    const std::array complete{&m_pictures.shout, &m_pictures.preanimation};
    const std::array begun{&m_pictures.idle, &m_pictures.talking, &m_pictures.speedLines, &m_effect.picture,
                           &m_flash.picture, &m_chatbox.usual,    &m_chatbox.wide,        &m_chatbox.widest};
    return m_missing == 0 && std::ranges::all_of(complete, [](const auto *sprite) { return isComplete(*sprite); })
        && std::ranges::all_of(begun, [](const auto *sprite) { return canBeShown(*sprite); })
        && std::ranges::all_of(m_companions, canBeShown, &PreparedCompanion::picture);
}

courtroom::PictureLengths PreparedMessage::lengths() const
{
    return {.shout = lengthOf(m_pictures.shout),
            .preanimation = lengthOf(m_pictures.preanimation),
            .afterText = lengthOf(m_pictures.afterText)};
}

} // namespace ao::stage

#include "moc_preparedmessage.cpp"
