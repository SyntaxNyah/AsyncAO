#pragma once

#include "courtroom/assetaddresses.h"
#include "courtroom/characterfile.h"
#include "courtroom/chatmessage.h"
#include "courtroom/messageplan.h"
#include "stage/sounds.h"
#include "stage/sprites.h"

#include <QObject>

#include <memory>

namespace ao::stage {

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
        SpritePointer partner;
        SpritePointer speedLines;
    };
    struct Heard
    {
        audio::SoundPointer shout;
        audio::SoundPointer message;
        audio::SoundPointer blip;
    };

    PreparedMessage(std::shared_ptr<const courtroom::ChatMessage> message, courtroom::AssetAddresses assets,
                    media::MediaManager &media, Sprites &sprites, Sounds &sounds, QObject *parent = nullptr);

    [[nodiscard]] const courtroom::ChatMessage &message() const { return *m_message; }
    [[nodiscard]] const courtroom::CharacterFile &speakerFile() const { return m_speakerFile; }
    [[nodiscard]] const courtroom::CharacterFile &partnerFile() const { return m_partnerFile; }
    [[nodiscard]] const Pictures &pictures() const { return m_pictures; }
    [[nodiscard]] const Heard &sounds() const { return m_heard; }
    [[nodiscard]] QString showname() const;

    // Everything is there that it cannot start without, or is known to be missing.
    [[nodiscard]] bool isReady() const;
    // Of the pictures that are complete.
    [[nodiscard]] courtroom::PictureLengths lengths() const;

Q_SIGNALS:
    // A file has come. Of pictures the Sprites tell.
    void changed();

private:
    void askForPictures();
    // For what the speaker's file decides.
    void useSpeakerFile();
    void askForSound(audio::SoundPointer Heard::*target, const QList<QUrl> &names, media::Group group);
    void readFile(courtroom::CharacterFile &target, const QString &character);
    void finishOne();

    std::shared_ptr<const courtroom::ChatMessage> m_message;
    courtroom::AssetAddresses m_assets;
    media::MediaManager &m_media;
    Sprites &m_sprites;
    Sounds &m_sounds;
    courtroom::CharacterFile m_speakerFile;
    courtroom::CharacterFile m_partnerFile;
    Pictures m_pictures;
    Heard m_heard;
    // Files and sounds that have not been answered yet.
    int m_missing = 0;
};

} // namespace ao::stage
