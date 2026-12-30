// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/audioplayer.h"
#include "courtroom/messageplan.h"
#include "courtroom/picturescaling.h"
#include "stage/backgroundloader.h"
#include "stage/preparedmessage.h"
#include "stage/shown.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "viewport/viewport.h"

#include <QObject>
#include <QSet>

#include <chrono>
#include <deque>
#include <memory>
#include <optional>

namespace ao::stage {

// Those who comment from a corner while another member of their pair group has the stage. They wait for each other, but
// not for the stage. All they do is talk: shouts, effects and preanimations are for the stage.
class Comments : public QObject
{
    Q_OBJECT

public:
    struct Options
    {
        // Otherwise they are only told of.
        bool isShown = true;
        courtroom::PictureScaling usualScaling = courtroom::PictureScaling::Automatic;
        courtroom::TextSpeed textSpeed{};
        std::chrono::milliseconds textStay{0};
    };

    // The viewport shows the member who comments.
    Comments(viewport::Viewport &viewport, const BackgroundLoader &background, media::MediaManager &media,
             Sprites &sprites, Sounds &sounds, audio::AudioPlayer &player, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Comments)
    ~Comments() override;

    void setOptions(const Options &options);
    // There is another background, or its file has come.
    void onBackgroundChanged();
    void setPaused(bool isPaused);
    void add(const std::shared_ptr<const courtroom::ChatMessage> &message);
    // The corner is empty. Those who have been in it stay known.
    void emptyCorner();
    // Nobody is known any more.
    void clear();

    // Somebody is in the corner, also while they are silent.
    [[nodiscard]] bool isVisible() const { return m_options.isShown && m_current != nullptr; }
    [[nodiscard]] const ShownText &text() const { return m_text; }
    // The number of the player, and whether they have been in the corner before.
    [[nodiscard]] int player() const { return m_player; }
    [[nodiscard]] bool isKnown() const { return m_isKnown; }
    [[nodiscard]] bool isIdle() const;
    [[nodiscard]] bool isLoading() const;

Q_SIGNALS:
    void began(const ao::stage::PreparedMessage &message);
    // It is never said, because too many wait or the corner is empty now.
    void skipped(const ao::courtroom::ChatMessage &message);
    // Somebody else is in the corner, or nobody.
    void changed();
    void textChanged();

private:
    using Time = images::Time;
    using MessagePointer = std::shared_ptr<PreparedMessage>;

    struct Queued
    {
        MessagePointer message;
        // Where they stand. Nothing while the file of the background is on its way.
        std::optional<BackgroundView> view;
    };

    void advance();
    [[nodiscard]] bool canBegin(Time now);
    void begin(Time now);
    void updatePlayback(Time now);
    void wakeForNext(Time now);
    void changePosition(Time now);
    void showPicture();
    void addBackground(QList<viewport::Layer> &layers, SpritePointer BackgroundView::*picture) const;
    [[nodiscard]] Time nextStart() const;

    viewport::Viewport &m_viewport;
    const BackgroundLoader &m_background;
    media::MediaManager &m_media;
    Sprites &m_sprites;
    Sounds &m_sounds;
    audio::AudioPlayer &m_audio;
    Options m_options;

    std::deque<Queued> m_queue;
    std::optional<Time> m_waitingSince;
    // The one that is said, or the last one that was.
    MessagePointer m_current;
    std::optional<BackgroundView> m_view;
    // Takes its place when it is ready.
    std::optional<BackgroundView> m_nextView;
    Time m_viewStart{0};
    courtroom::MessagePlan m_plan;
    Time m_start{0};
    audio::Clock::time_point m_soundStart;
    qsizetype m_sentBlips = 0;
    ShownText m_text;
    int m_player = -1;
    bool m_isKnown = false;
    QSet<int> m_known;
    bool m_isPaused = false;
    timing::Alarm m_nextStep{m_viewport.time(), this};
};

} // namespace ao::stage
