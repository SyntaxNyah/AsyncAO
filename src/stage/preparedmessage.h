// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/assetaddresses.h"
#include "courtroom/characterfile.h"
#include "courtroom/chatboxlook.h"
#include "courtroom/chatmessage.h"
#include "courtroom/frameevents.h"
#include "courtroom/messageplan.h"
#include "courtroom/picturescaling.h"
#include "stage/sceneeffects.h"
#include "stage/sounds.h"
#include "stage/sprites.h"

#include <QHash>
#include <QList>
#include <QObject>

#include <memory>
#include <vector>

namespace ao::stage {

// The chatbox that a character brings.
struct PreparedChatbox
{
    // Where its picture is, with the format.
    QUrl picture;
    courtroom::ChatboxLook look;
};

// One message with every file it needs. They are asked for as soon as it is made, so that it can play without a pause
// when its turn comes.
class PreparedMessage : public QObject
{
    Q_OBJECT

public:
    struct Pictures
    {
        // A message without a speaker has none of these. Null is one that the message does not use.
        SpritePointer shout;
        SpritePointer preanimation;
        SpritePointer idle;
        SpritePointer talking;
        SpritePointer afterText;
        SpritePointer speedLines;
        // The message does not wait for it.
        SpritePointer sticker;
    };
    struct SoundSet
    {
        audio::SoundPointer shout;
        audio::SoundPointer message;
        audio::SoundPointer blip;
        // Comes with the effect or the flash.
        audio::SoundPointer effect;
    };

    // Somebody next to the speaker, with their pictures.
    struct PreparedCompanion
    {
        courtroom::Companion companion;
        SpritePointer picture;
        courtroom::CharacterFile file;
    };

    // What a character may bring besides.
    struct Extras
    {
        bool chatbox = false;
        bool sticker = false;
    };

    PreparedMessage(std::shared_ptr<const courtroom::ChatMessage> message, const Extras &extras,
                    courtroom::AssetAddresses assets, media::MediaManager &media, Sprites &sprites, Sounds &sounds,
                    QObject *parent = nullptr);

    [[nodiscard]] const courtroom::ChatMessage &message() const { return *m_message; }
    [[nodiscard]] const courtroom::CharacterFile &speakerFile() const { return m_speakerFile; }
    // From the farthest to the nearest.
    [[nodiscard]] const std::vector<PreparedCompanion> &companions() const { return m_companions; }
    [[nodiscard]] const Pictures &pictures() const { return m_pictures; }
    [[nodiscard]] const SoundSet &sounds() const { return m_soundSet; }
    // Without a picture when there is no such effect.
    [[nodiscard]] const PreparedEffect &effect() const { return m_effect; }
    // The effect that every flash in the message uses.
    [[nodiscard]] const PreparedEffect &flash() const { return m_flash; }
    // What happens on single frames, and the sounds for it as far as they are there.
    [[nodiscard]] const QList<courtroom::FrameEvent> &frameEvents() const { return m_frameEvents; }
    [[nodiscard]] audio::SoundPointer frameSound(const QString &name) const { return m_frameSounds.value(name); }
    [[nodiscard]] QString showname() const;
    // Nothing when the character brings none.
    [[nodiscard]] std::optional<PreparedChatbox> chatbox() const;
    [[nodiscard]] courtroom::PictureScaling stickerScaling() const { return m_stickerScaling; }

    // Everything is there that it cannot start without, or is known to be missing.
    [[nodiscard]] bool isReady() const;
    // The lengths of the pictures that are complete.
    [[nodiscard]] courtroom::PictureLengths lengths() const;

Q_SIGNALS:
    // A file has come. Of pictures the Sprites tell.
    void changed();

private:
    void askForPictures();
    // Asks for the files that depend on the char.ini of the speaker.
    void useSpeakerFile();
    void askForSound(audio::SoundPointer SoundSet::*target, const QList<QUrl> &names, media::Group group);
    void readFile(courtroom::CharacterFile &target, const QString &character);
    void askForEffects();
    void askForEffect(PreparedEffect &target, const QString &folder, const QString &name);
    void askForFrameSounds();
    void askForChatbox();
    void askForSticker();
    // The folder of the chatbox that the speaker brings; empty for that of the theme.
    [[nodiscard]] QString chatboxFolder() const;
    void askForChatboxFile(QByteArray courtroom::ChatboxFiles::*target, const QList<QUrl> &names);
    // To be called once the files of the chatbox are there.
    void useChatboxFiles();
    void finishOne();

    std::shared_ptr<const courtroom::ChatMessage> m_message;
    Extras m_extras;
    courtroom::AssetAddresses m_assets;
    media::MediaManager &m_media;
    Sprites &m_sprites;
    Sounds &m_sounds;
    courtroom::CharacterFile m_speakerFile;
    // Never longer once it is made, as files are read into it.
    std::vector<PreparedCompanion> m_companions;
    Pictures m_pictures;
    SoundSet m_soundSet;
    PreparedEffect m_effect;
    PreparedEffect m_flash;
    QList<courtroom::FrameEvent> m_frameEvents;
    QHash<QString, audio::SoundPointer> m_frameSounds;
    struct Chatbox
    {
        courtroom::ChatboxFiles files;
        int missingFiles = 0;
        courtroom::ChatboxLook look;
        SpritePointer usual;
        // Only for names that need them.
        SpritePointer wide;
        SpritePointer widest;
    };
    Chatbox m_chatbox;
    courtroom::PictureScaling m_stickerScaling = courtroom::PictureScaling::Automatic;
    // Files and sounds that have not been answered yet.
    int m_missing = 0;
};

} // namespace ao::stage
