// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/audioplayer.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/backgroundfile.h"
#include "courtroom/messageplan.h"
#include "courtroom/picturescaling.h"
#include "courtroom/serverstate.h"
#include "stage/backgroundloader.h"
#include "stage/comments.h"
#include "stage/preparedmessage.h"
#include "stage/sceneeffects.h"
#include "stage/shown.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "stage/viewports.h"

#include <QList>
#include <QObject>
#include <QString>

#include <chrono>
#include <deque>
#include <functional>
#include <memory>
#include <optional>

namespace ao::stage {

// The evidence that a message presents. It is shown from the start of its text until the next message.
struct PresentedEvidence
{
    // Its place in the list of the area.
    int index = 0;
    bool isOnTheLeft = true;
};

// What the player wants to see.
struct StageOptions
{
    bool shakes = true;
    // Flashes and pictures over the scene. Their sounds are heard anyway.
    bool effects = true;
    // What others say to do on single frames of their characters.
    bool frameEffects = true;
    bool slides = true;
    // Whether characters may bring chatboxes of their own.
    bool ownChatboxes = true;
    // Members of a pair group who comment from the corner.
    bool comments = true;
    // Pictures of characters over the chatbox.
    bool stickers = true;
    // For everything that does not say how it wants to be made larger or smaller.
    courtroom::PictureScaling usualScaling = courtroom::PictureScaling::Automatic;
    // From the next message on.
    courtroom::TextSpeed textSpeed{};
    // How long a text stays before the next message; 0 lets messages interrupt each other.
    static constexpr std::chrono::milliseconds usualTextStay{200};
    std::chrono::milliseconds textStay = usualTextStay;
};

// Plays the messages of a courtroom one after the other: pictures in the viewport, sounds in the player, and the text
// for whoever shows the chatbox. It follows AO2-Client (courtroom.cpp).
class Stage : public QObject
{
    Q_OBJECT

public:
    Stage(Viewports &viewports, media::MediaManager &media, Sprites &sprites, Sounds &sounds,
          audio::AudioPlayer &player, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Stage)
    ~Stage() override;

    void setOptions(const StageOptions &options);
    [[nodiscard]] courtroom::PictureScaling usualScaling() const { return m_options.usualScaling; }
    void setAssets(const courtroom::AssetAddresses &assets);
    void setBackground(const courtroom::AreaBackground &background);
    void add(const std::shared_ptr<const courtroom::ChatMessage> &message);
    // The others of the pair group comment from now on, so they leave the stage.
    void giveStageTo(int member);

    // The clock that playback uses.
    [[nodiscard]] timing::TimeSource &time() const { return m_viewport.time(); }
    // Everything stands still, and nothing is heard. What is added or jumped to shows as it is at that moment.
    void setPaused(bool isPaused);
    // To a moment of a message, as if it had begun that long ago, with nothing in the queue. An additive one goes on
    // from the text before it.
    void jumpTo(const std::shared_ptr<const courtroom::ChatMessage> &message, std::chrono::milliseconds played,
                const PastText &before = {});
    // Nobody is there and nothing is said. Only the background stays.
    void clear();
    // All messages are over, and the text of the last one has stayed for its time.
    [[nodiscard]] bool isIdle() const;
    // A file of the background or of a message is not there yet.
    [[nodiscard]] bool isLoading() const;

    [[nodiscard]] const ShownText &text() const { return m_text; }
    // Whoever has the stage stands on the right of it, so that a comment belongs on the left.
    [[nodiscard]] bool isRightTaken() const;
    [[nodiscard]] const Comments &comments() const { return m_comments; }
    [[nodiscard]] const std::optional<PresentedEvidence> &evidence() const { return m_evidence; }
    // The chatbox shakes with the scene.
    [[nodiscard]] bool isShaking() const { return m_isShaking; }
    [[nodiscard]] bool hasEffectOverChatbox() const { return !m_overChatbox.layers().isEmpty(); }
    [[nodiscard]] bool hasSticker() const { return !m_sticker.layers().isEmpty(); }
    // Counts the flashes that the theme shows; 0 for none in this message.
    [[nodiscard]] int flashes() const { return m_effects.flashes(); }
    // An empty one until it is there.
    [[nodiscard]] courtroom::BackgroundFile backgroundFile() const
    {
        return m_background.file().value_or(courtroom::BackgroundFile());
    }
    // The background as it is on the stage now, for another viewport: what is behind the characters, and before them.
    [[nodiscard]] QList<viewport::Layer> background() const;
    [[nodiscard]] QList<viewport::Layer> desk() const;
    // Messages that wait for their turn.
    [[nodiscard]] std::size_t waiting() const { return m_queue.size(); }

Q_SIGNALS:
    // It plays from now on, on the stage or as a comment.
    void began(const ao::stage::PreparedMessage &message);
    // It never plays, because too many wait or the stage is empty now.
    void skipped(const ao::courtroom::ChatMessage &message);
    void textChanged();
    void evidenceChanged();
    void effectsChanged();
    void backgroundFileChanged();
    void sceneryChanged();

private:
    using Time = images::Time;
    using MessagePointer = std::shared_ptr<PreparedMessage>;

    // The message that plays, or the last one that did.
    struct Playing
    {
        MessagePointer message;
        courtroom::PictureLengths lengths;
        courtroom::TextSpeed textSpeed;
        courtroom::MessagePlan plan;
        // On the viewport's clock and on the player's.
        Time start{0};
        audio::Clock::time_point soundStart;
        // Later than its start after a jump. What it did before that is not made up for.
        Time shownSince{0};
        qsizetype sentBlips = 0;
        // How many of the plan's shakes and flashes have been shown.
        qsizetype shownEffects = 0;
        bool hasShownEffect = false;
        bool hasShownEvidence = false;
        // A shout behind it in the queue ends it then.
        std::optional<Time> cut;

        [[nodiscard]] bool isPast(std::chrono::milliseconds time) const { return start + time < shownSince; }
    };

    // Who stands on the stage. A message without a speaker leaves them there.
    struct Figures
    {
        MessagePointer message;
        courtroom::StageMoment moment;
        // When the message began.
        Time start{0};
        // Since when the pose is shown.
        Time poseStart{0};
        // Until when the frames of the pose have been looked at, counted from its start.
        Time seenFrames{0};
    };

    // The one member of a pair group who is still there after a message, as the others comment since then.
    struct RemainingMember
    {
        std::shared_ptr<const courtroom::ChatMessage> message;
        int member = -1;
        bool isSpeaker = false;
    };

    struct Scenery
    {
        BackgroundView view;
        // The positions beside it, in a wide court that is made of the pictures of single positions.
        QList<BackgroundView> sides{}; // NOLINT(readability-redundant-member-init)
        Time start{0};
    };

    // Where the stage looks in a pair group that moves it: at whoever speaks.
    struct CameraView
    {
        QString position;
        // As a share of the stage.
        double offset = 0;
    };
    struct Camera
    {
        courtroom::PairLayout layout = courtroom::PairLayout::Follow;
        CameraView view;
        // Where it comes from; nothing when it is there at once.
        std::optional<CameraView> before;
        Time start{0};
    };

    struct Jump
    {
        Time played{0};
        PastText before;
    };

    struct Queued
    {
        std::shared_ptr<const courtroom::ChatMessage> message;
        // prepared and scenery are only made for the first messages of the queue.
        MessagePointer prepared;
        std::optional<Scenery> scenery;
        std::optional<Jump> jump{}; // NOLINT(readability-redundant-member-init)
        // The comments that came while this message was the last one in the queue.
        QList<std::shared_ptr<const courtroom::ChatMessage>> comments{}; // NOLINT(readability-redundant-member-init)
    };

    // The member of a pair group who has the stage after the newest message, or -1.
    [[nodiscard]] int stageHolder() const;
    // The others go when they are still there.
    [[nodiscard]] bool isForCorner(const courtroom::ChatMessage &message);
    void stopPlaying();
    void skip(const Queued &queued);
    void prepareNext();
    void advance();
    // The same moment on the player's clock.
    [[nodiscard]] audio::Clock::time_point soundTimeOf(Time time) const;
    // When the next message may begin.
    [[nodiscard]] Time nextStart() const;
    [[nodiscard]] bool isNextShout() const;
    // True when a message has begun.
    [[nodiscard]] bool beginNext(Time now);
    void play(const MessagePointer &message, Time now, const std::optional<Jump> &jump);
    [[nodiscard]] static courtroom::MessagePlan planOf(const PreparedMessage &message,
                                                       const courtroom::PictureLengths &lengths,
                                                       const courtroom::TextSpeed &textSpeed,
                                                       std::optional<std::chrono::milliseconds> slideTime);
    // Nothing when the stage does not slide to the speaker.
    [[nodiscard]] std::optional<std::chrono::milliseconds> slideTimeOf(const courtroom::ChatMessage &message) const;
    // A picture came that the plan did not know of.
    void updatePlan(Time now);
    void updatePlayback(Time now);
    void showMoment(const Playing &playing, const courtroom::StageMoment &moment);
    void updateText(const courtroom::MessagePlan &plan, std::chrono::milliseconds time);
    void updateEffects(Playing &playing, std::chrono::milliseconds time, Time now);
    void runFrameEvents(const Playing &playing, Time now);
    void shake(Time now);
    void flash(const PreparedMessage &message, Time now);
    // Calls it with the event and the next moment when its frame shows.
    void forEachFrameEvent(const std::function<void(const courtroom::FrameEvent &, Time)> &use) const;
    void showEvidence(const std::optional<PresentedEvidence> &evidence);
    void sendBlips(Playing &playing, std::chrono::milliseconds time);
    void wakeForNext(Time now);

    void loadBackground(const QString &name);
    void useBackgroundFile(const courtroom::BackgroundFile &file);
    void usePosition(const QString &position, const QStringList &sides);
    // Nothing while the file of the background is on its way.
    [[nodiscard]] std::optional<Scenery> sceneryAt(const QString &position, const QStringList &sides) const;
    [[nodiscard]] bool isReady(Scenery &scenery) const;
    void changeScenery();
    void showLayers();
    [[nodiscard]] QList<viewport::Layer> layers(const Figures &figures) const;
    // The stage on its way from one speaker to the next.
    [[nodiscard]] QList<viewport::Layer> slidingLayers(const Playing &playing,
                                                       const courtroom::MessagePlan::Slide &slide) const;
    // How far the background is moved for a position, as a share of the stage.
    [[nodiscard]] double shiftTo(const QString &position) const;
    void addScenery(QList<viewport::Layer> &layers, const BackgroundView &place, const SpritePointer &picture) const;
    void addSides(QList<viewport::Layer> &layers, SpritePointer BackgroundView::*picture) const;
    void moveCamera(const courtroom::ChatMessage &message, Time now);
    // Whether both can be seen in one court, and how far one is from the other, in widths of the stage.
    [[nodiscard]] bool areConnected(const QString &from, const QString &to, courtroom::PairLayout layout) const;
    [[nodiscard]] double distanceBetween(const QString &from, const QString &to) const;
    // Puts what stands in the court where the camera sees it.
    void seeFromCamera(viewport::Layer &layer) const;
    [[nodiscard]] QPointF offsetOfSpeaker(const courtroom::ChatMessage &message) const;
    [[nodiscard]] QList<viewport::Layer> stickerLayers() const;
    void addFigures(QList<viewport::Layer> &layers, const Figures &figures) const;
    void addSpeaker(QList<viewport::Layer> &layers, const Figures &figures) const;
    // Those next to the speaker, either all in front of them or all behind them.
    void addCompanions(QList<viewport::Layer> &layers, const Figures &figures, bool isInFront) const;
    [[nodiscard]] bool isOnStage(const courtroom::Companion &companion, const Figures &figures) const;
    // Null unless the others of the figures' pair group have left the stage to comment.
    [[nodiscard]] const RemainingMember *remainingMemberOf(const Figures &figures) const;
    [[nodiscard]] static Time poseStartOf(const Figures &before, const Figures &after);

    viewport::Viewport &m_viewport;
    viewport::Viewport &m_overChatbox;
    viewport::Viewport &m_sticker;
    media::MediaManager &m_media;
    Sprites &m_sprites;
    Sounds &m_sounds;
    audio::AudioPlayer &m_player;

    BackgroundLoader m_background;
    QString m_position;
    QStringList m_sides;
    std::optional<Camera> m_camera;
    Scenery m_scenery;
    // Takes its place when it is ready, so that the stage is never without a background in between.
    std::optional<Scenery> m_nextScenery;
    bool m_hasDesk = true;

    std::deque<Queued> m_queue;
    // The newest one for the stage.
    std::shared_ptr<const courtroom::ChatMessage> m_newest;
    std::optional<RemainingMember> m_remainingMember;
    // Since when the next message could play if its files were there.
    std::optional<Time> m_waitingSince;
    std::optional<Playing> m_playing;
    Figures m_figures;
    std::optional<std::chrono::milliseconds> m_shownMoment;
    ShownText m_text;
    // When the chatbox came, on the clock of the sticker's viewport.
    Time m_stickerStart{0};
    std::optional<PresentedEvidence> m_evidence;
    StageOptions m_options;
    SceneEffects m_effects;
    Comments m_comments;
    bool m_isShaking = false;
    bool m_isPaused = false;
    timing::Alarm m_nextStep{m_viewport.time(), this};
};

} // namespace ao::stage
