#pragma once

#include "app/room.h"
#include "audio/player.h"
#include "courtroom/characterfile.h"
#include "courtroom/emote.h"
#include "media/mediamanager.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "stage/stage.h"
#include "viewport/viewport.h"

#include <QElapsedTimer>
#include <QList>
#include <QObject>
#include <QString>

#include <memory>

namespace ao::app {

// The courtroom of a room: its stage, and what the player is about to say. It goes on while another screen is open.
class Courtroom : public QObject
{
    Q_OBJECT

public:
    Courtroom(std::shared_ptr<Room> room, media::MediaManager &media, audio::Player &player);
    Q_DISABLE_COPY_MOVE(Courtroom)
    ~Courtroom() override;

    [[nodiscard]] const Room &room() const { return *m_room; }
    [[nodiscard]] const stage::Stage &stage() const { return m_stage; }
    // For the screen that shows it.
    [[nodiscard]] viewport::Viewport &viewport() { return m_viewport; }

    // The folder of the character the player looks like; empty while they only watch.
    [[nodiscard]] const QString &character() const { return m_character; }
    [[nodiscard]] const QList<courtroom::Emote> &emotes() const { return m_emotes; }
    [[nodiscard]] qsizetype emote() const { return m_emote; }
    [[nodiscard]] bool playsPreanimation() const { return m_playsPreanimation; }
    // What is written so far.
    [[nodiscard]] const QString &text() const { return m_text; }

    // The same emote again turns its preanimation on or off.
    void chooseEmote(qsizetype emote);
    void togglePreanimation();
    void write(const QString &text) { m_text = text; }
    // The text stays until the server has sent the message to everyone.
    void say();

Q_SIGNALS:
    void changed();

private:
    void followRoom();
    void useCharacterFile(const courtroom::CharacterFile &file);
    void receive(const std::shared_ptr<const courtroom::ChatMessage> &message);

    std::shared_ptr<Room> m_room;
    media::MediaManager &m_media;
    stage::Sprites m_sprites;
    stage::Sounds m_sounds;
    viewport::Viewport m_viewport;
    stage::Stage m_stage;

    QString m_character;
    courtroom::CharacterFile m_characterFile;
    QList<courtroom::Emote> m_emotes;
    qsizetype m_emote = 0;
    bool m_playsPreanimation = false;
    QString m_position;
    QString m_text;
    QElapsedTimer m_sinceSaid;
};

} // namespace ao::app
