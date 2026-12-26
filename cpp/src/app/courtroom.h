#pragma once

#include "app/announcements.h"
#include "app/courtview.h"
#include "app/evidence.h"
#include "app/evidencepictures.h"
#include "app/inventory.h"
#include "app/messagesound.h"
#include "app/pairplacesender.h"
#include "app/positions.h"
#include "app/room.h"
#include "app/stagevalues.h"
#include "audio/player.h"
#include "config/settings.h"
#include "courtroom/characterfile.h"
#include "courtroom/effectfile.h"
#include "courtroom/emote.h"
#include "courtroom/messagetext.h"
#include "look/look.h"
#include "look/texteffects.h"
#include "media/mediamanager.h"
#include "stage/music.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "stage/stage.h"
#include "viewport/viewport.h"

#include <QDateTime>
#include <QElapsedTimer>
#include <QList>
#include <QObject>
#include <QSet>
#include <QString>
#include <QStringList>
#include <QTimer>

#include <array>
#include <memory>
#include <optional>

namespace ao::app {

// A line of the out-of-character chat.
struct OocLine
{
    // Counts all lines of the room.
    int number = 0;
    QString name;
    QString text;
    bool isFromServer = false;
    QDateTime time{};
};

// A line of the log of what happens on the stage.
struct LogLine
{
    enum class Kind {
        Message,
        Shout,
        // The text is its name.
        Evidence,
        Song,
        // Somebody stopped the music.
        Silence,
    };

    // Counts all lines of the courtroom.
    int number = 0;
    Kind kind = Kind::Message;
    // As it shows, and the character behind it.
    QString name;
    QString character;
    QString text;
    // Of a message; together they cover the whole text.
    QList<courtroom::StyledPart> styles;
    bool isOwn = false;
    // The player's own message, before its turn on the stage.
    bool isWaiting = false;
    // One of the player's words is in it.
    bool hasCallword = false;
    QDateTime time{};
};

// Who stands next to the player, and where both of them stand. It stays until the player changes it.
struct Pairing
{
    // The partner's place in the list of characters.
    std::optional<int> partner;
    // Tells whether that place still means the same character.
    QString partnerName;
    bool isSpeakerInFront = true;
    // In percent of the stage, as servers take it: y grows downwards.
    ao2::Offset offset;
    // A locked one stays as it is until the player centres themselves.
    bool isXLocked = false;
    bool isYLocked = false;
    bool isFlipped = false;
};

// Somebody who appears next to the player.
struct PairFigure
{
    // Their character, by its place in the list.
    int character = 0;
    ao2::Offset offset;
    bool isFlipped = false;
    bool isInFront = false;
};

// How a character of the list has last been on the stage.
struct SeenFigure
{
    // In the list; the folder can be another one.
    QString name;
    QString folder;
    QString emote;
    ao2::Offset offset;
    bool isFlipped = false;
    look::Look look;
};

// What the next message does to the scene.
struct SceneExtras
{
    bool flashes = false;
    bool shakes = false;
    bool slides = false;
    // By its name in effects.ini; empty for none.
    QString effect{}; // NOLINT(readability-redundant-member-init)
    bool operator==(const SceneExtras &) const = default;
};

// The courtroom of a room: its stage, and what the player is about to say. It goes on while another screen is open.
class Courtroom : public QObject
{
    Q_OBJECT

public:
    Courtroom(std::shared_ptr<Room> room, config::Settings &settings, Inventory &inventory, media::MediaManager &media,
              audio::Player &player);
    Q_DISABLE_COPY_MOVE(Courtroom)
    ~Courtroom() override;

    [[nodiscard]] const Room &room() const { return *m_room; }
    [[nodiscard]] const stage::Stage &stage() const { return m_stage; }
    // For the screen that shows it.
    [[nodiscard]] viewport::Viewport &viewport() { return m_viewport; }
    // What lies before the chatbox.
    [[nodiscard]] viewport::Viewport &overChatbox() { return m_overChatbox; }
    // The picture of whoever speaks, over the chatbox.
    [[nodiscard]] viewport::Viewport &sticker() { return m_sticker; }

    // Whoever comments from the corner.
    [[nodiscard]] viewport::Viewport &comment() { return m_comment; }

    // The folder of the character the player looks like; empty while they only watch.
    [[nodiscard]] const QString &character() const { return m_character; }
    [[nodiscard]] const QList<courtroom::Emote> &emotes() const { return m_emotes; }
    [[nodiscard]] qsizetype emote() const { return m_emote; }
    [[nodiscard]] std::optional<qsizetype> lookedAtEmote() const { return m_lookedAtEmote; }
    [[nodiscard]] bool playsPreanimation() const { return m_playsPreanimation; }
    // The text appears while the preanimation plays instead of after it.
    [[nodiscard]] bool isImmediate() const { return m_isImmediate; }
    void setImmediate(bool isImmediate);
    // The text goes on after that of the player's last message.
    [[nodiscard]] bool isAdditive() const
    {
        return m_isAdditive && m_room->features().has(courtroom::feature::additiveText);
    }
    void setAdditive(bool isAdditive);
    // Of the whole message.
    [[nodiscard]] ao2::TextColor textColor() const { return m_textColor; }
    // For what is selected, or else for the whole message.
    void pickColor(ao2::TextColor color);
    // Those of what is written so far; empty while all of it has the usual one.
    [[nodiscard]] const QList<courtroom::ColoredPart> &writtenColors() const { return m_writtenColors; }
    // What is written so far.
    [[nodiscard]] const QString &text() const { return m_text; }

    // The shout that the next message begins with.
    [[nodiscard]] ao2::ShoutModifier shout() const { return m_shout; }
    // The character's, none where the server does not have them.
    [[nodiscard]] QList<courtroom::CustomShout> customShouts() const;
    // Which of them a custom shout is.
    [[nodiscard]] qsizetype customShout() const;
    // The same shout again turns it off.
    void chooseShout(ao2::ShoutModifier shout);
    void chooseCustomShout(qsizetype shout);

    [[nodiscard]] const SceneExtras &sceneExtras() const { return m_sceneExtras; }
    void setSceneExtras(const SceneExtras &extras);
    // The names of those that the character and the server bring, none where the server does not take them.
    [[nodiscard]] QStringList effects() const;

    [[nodiscard]] MessageSound &messageSound() { return m_messageSound; }

    void goToArea(const QString &area) { m_room->goToArea(area); }
    void callModerator(const QString &reason) { m_room->callModerator(reason); }
    void report(int player, const QString &reason) { m_room->report(player, reason); }
    void kick(int player, const QString &reason) { m_room->kick(player, reason); }
    void ban(int player, std::optional<int> minutes, const QString &reason) { m_room->ban(player, minutes, reason); }

    [[nodiscard]] const stage::Music &music() const { return m_music; }
    // How the song the player asks for next should begin.
    [[nodiscard]] const ao2::MusicEffects &songEffects() const { return m_songEffects; }
    void setSongEffects(const ao2::MusicEffects &effects) { m_songEffects = effects; }
    // Asks the server to play it for everyone.
    void playSong(const QString &track);
    // For everyone too.
    void stopSong(const ao2::MusicEffects &effects);

    // The characters whose messages the player does not want, by their places in the list. It is over with the visit.
    [[nodiscard]] const QSet<int> &mutedCharacters() const { return m_mutedCharacters; }
    // The player's own cannot be muted.
    void muteCharacter(int character, bool isMuted);

    // What the server has told the player, the oldest first, until they have read it.
    [[nodiscard]] const QStringList &notices() const { return m_notices; }
    void closeNotice();

    [[nodiscard]] const Pairing &pairing() const { return m_pairing; }
    // The character next to the player: the chosen one, or on servers with pair groups that of the other player.
    [[nodiscard]] std::optional<int> partner() const;
    // Everyone who stands next to the player with their next message, from back to front.
    [[nodiscard]] QList<PairFigure> pairFigures() const;
    // The same partner again ends pairing.
    void choosePartner(int character);
    void setSpeakerInFront(bool isInFront);
    // Without what is locked.
    void setOffset(ao2::Offset offset);
    // Also what is locked, which stays locked.
    void center();
    void setLocked(bool isXLocked, bool isYLocked);
    void setFlipped(bool isFlipped);

    // By its place in the list; nothing for one that has not been there.
    [[nodiscard]] std::optional<SeenFigure> lastSeen(int character) const;

    [[nodiscard]] look::Look look() const { return look::readLook(m_settings.look()); }
    void setLook(const look::Look &look);
    // Of the whole text.
    [[nodiscard]] look::LetterEffect letterEffect() const { return look::letterEffectNamed(m_settings.letterEffect()); }
    void setLetterEffect(look::LetterEffect effect);
    // Of single words, the one given last first.
    [[nodiscard]] const QList<look::EffectRange> &wordEffects() const { return m_wordEffects; }
    [[nodiscard]] look::LetterEffect selectedEffect() const;
    // For what is selected.
    void setSelectedEffect(look::LetterEffect effect);
    void removeWordEffect(qsizetype index);
    [[nodiscard]] QString position() const { return m_position.isEmpty() ? usualPosition() : m_position; }
    [[nodiscard]] QString usualPosition() const { return m_characterFile.position(); }
    // Empty for the usual one.
    void stand(const QString &position);
    // Also tells the server, which otherwise only learns of it with the next message.
    void moveTo(const QString &position);
    [[nodiscard]] Inventory &inventory() { return m_inventory; }
    [[nodiscard]] Positions &positions() { return m_positions; }
    [[nodiscard]] media::MediaManager &media() const { return m_media; }
    [[nodiscard]] stage::Sprites &sprites() { return m_sprites; }

    [[nodiscard]] Evidence &evidence() { return m_evidence; }
    [[nodiscard]] EvidencePictures &evidencePictures() { return m_evidencePictures; }
    [[nodiscard]] const std::optional<ShownEvidence> &shownEvidence() const { return m_shownEvidence; }

    // Whether the player may use the controls of a judge.
    [[nodiscard]] bool isJudge() const;
    // Asks the server to change it for everyone.
    void changeHealth(ao2::PenaltyBar bar, int by);
    void announce(ao2::RTAnimation animation);
    // For a few seconds after it came.
    [[nodiscard]] const Announcements &announcements() const { return m_announcements; }

    [[nodiscard]] CourtState courtState() const;

    // A sound of the server, by its name.
    void playSound(const QString &name);

    // The same emote again turns its preanimation on or off.
    void chooseEmote(qsizetype emote);
    // The one whose pictures the player looks at; nothing for none. It goes along when they choose another one.
    void lookAtEmote(std::optional<qsizetype> emote);
    void setPlaysPreanimation(bool plays);
    void write(const QString &text);
    // The part of it that the player has selected.
    [[nodiscard]] QString selectedText() const { return m_text.mid(m_selection.start, m_selection.length); }
    void select(qsizetype start, qsizetype length);
    // As the player wrote it, empty for the character's own.
    [[nodiscard]] QString showname() const { return m_settings.showname(); }
    void setShowname(const QString &name) { m_settings.showname.set(name); }
    // What char.ini calls the character.
    [[nodiscard]] QString usualShowname() const
    {
        return m_characterFile.showname(m_character, m_emotes.value(m_emote));
    }
    // What has begun to play, and after it the player's messages that wait for their turn.
    [[nodiscard]] QList<LogLine> log() const;
    [[nodiscard]] const QList<OocLine> &oocLines() const { return m_oocLines; }
    [[nodiscard]] config::Settings &settings() const { return m_settings; }
    [[nodiscard]] QString oocName() const { return m_settings.oocName(); }
    [[nodiscard]] const QString &oocText() const { return m_oocText; }
    void setOocName(const QString &name) { m_settings.oocName.set(name); }
    void writeOoc(const QString &text) { m_oocText = text; }
    // False without a name, which servers want.
    [[nodiscard]] bool sayOoc();
    // Leaves what the player is writing as it is, as say(text) does.
    [[nodiscard]] bool sayOoc(const QString &text);

    // One of the server, also without a name.
    void command(const QString &command);

    // The text stays until the server has sent the message to everyone.
    void say();
    void say(const QString &text);

Q_SIGNALS:
    // Something has happened; the log can leave it out again later.
    void logged(const ao::app::LogLine &line);
    void oocLogged(const ao::app::OocLine &line);
    void changed();
    void oocChanged();
    void mutedCharactersChanged();
    void noticesChanged();
    // The window should show that something waits for the player.
    void playerCalled(const QString &text);
    void logChanged();

private:
    struct WaitingLine
    {
        std::shared_ptr<const courtroom::ChatMessage> message;
        LogLine line;
    };

    void followRoom();
    // False when it is too early, or without a character.
    bool send(const QString &text, const QList<look::EffectRange> &wordEffects);
    void useSettings();
    void findEffects();
    void useCharacterFile(const courtroom::CharacterFile &file);
    void receiveOoc(const QString &name, const QString &text, bool isFromServer);
    void receive(const std::shared_ptr<const courtroom::ChatMessage> &received);
    void logWaiting(const std::shared_ptr<const courtroom::ChatMessage> &message);
    void logMessage(const courtroom::ChatMessage &message, const courtroom::CharacterFile &speaker);
    void logSong(const courtroom::Song &song);
    void addToLog(LogLine line);
    void remember(const courtroom::ChatMessage &message);
    // The character of a player, by its place in the list.
    [[nodiscard]] std::optional<int> characterOf(int player) const;
    void shortenLogs();
    [[nodiscard]] bool hasCallword(const QString &text) const;
    // Gets the player's attention.
    void call(const QString &sound, const QString &text);
    void followShownEvidence();
    [[nodiscard]] bool isUnwanted(int character) const;
    // False when they are the same as before.
    bool colorWritten();

    std::shared_ptr<Room> m_room;
    config::Settings &m_settings;
    media::MediaManager &m_media;
    stage::Sprites m_sprites;
    stage::Sounds m_sounds;
    stage::Music m_music;
    // AO2-Client begins with these.
    ao2::MusicEffects m_songEffects{.fade_in = false, .fade_out = true, .sync_position = false};
    viewport::Viewport m_viewport;
    viewport::Viewport m_overChatbox{nullptr, viewport::Viewport::Ground::Clear};
    viewport::Viewport m_sticker{nullptr, viewport::Viewport::Ground::Clear};
    viewport::Viewport m_comment{nullptr, viewport::Viewport::Ground::Clear};
    stage::Stage m_stage;

    QString m_character;
    courtroom::CharacterFile m_characterFile;
    QList<courtroom::Emote> m_emotes;
    qsizetype m_emote = 0;
    std::optional<qsizetype> m_lookedAtEmote;
    bool m_playsPreanimation = false;
    bool m_isImmediate = false;
    bool m_isAdditive = false;
    ao2::TextColor m_textColor = ao2::TextColor::white;
    QList<courtroom::ColoredPart> m_writtenColors;
    QSet<int> m_mutedCharacters;
    QStringList m_notices;
    // Picked by the player or the server since the player has this character; otherwise it is the usual one.
    QString m_position;
    ao2::ShoutModifier m_shout = ao2::ShoutModifier::none;
    // The file of the custom shout that was chosen last.
    QString m_customShout;
    SceneExtras m_sceneExtras;
    // Of the server and of the character; the folder they are in tells whether they still belong to it.
    QList<courtroom::EffectFile> m_effectFiles;
    QString m_effectFolder;
    MessageSound m_messageSound;
    Pairing m_pairing;
    PairPlaceSender m_pairPlace{*m_room, m_pairing};
    // By their places in the list of characters.
    QHash<int, SeenFigure> m_seen;
    Inventory &m_inventory;
    Evidence m_evidence;
    EvidencePictures m_evidencePictures;
    Positions m_positions;
    Announcements m_announcements;
    std::optional<ShownEvidence> m_shownEvidence;
    // What the last message has presented.
    std::optional<qsizetype> m_lastPresented;
    std::array<std::optional<HealthChange>, 2> m_healthChanges;
    int m_healthChangeCount = 0;
    QTimer m_healthChangeEnd{this};
    audio::Player &m_player;
    QString m_text;
    // Its effect is never used.
    look::EffectRange m_selection;
    QList<look::EffectRange> m_wordEffects;
    QElapsedTimer m_sinceSaid;
    // The last message was not the text that the player is writing.
    bool m_wasSaidApart = false;
    QList<LogLine> m_log;
    // One for each message of the player that the stage has not begun.
    QList<WaitingLine> m_waiting;
    int m_logCount = 0;
    QList<OocLine> m_oocLines;
    int m_oocCount = 0;
    QString m_oocText;
    // For commands of the program while the player has no OOC name.
    QString m_spareOocName;
};

} // namespace ao::app
