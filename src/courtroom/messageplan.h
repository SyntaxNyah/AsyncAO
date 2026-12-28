// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/messagetext.h"

#include <QList>

#include <ao2/packets.h>
#include <chrono>
#include <optional>

namespace ao::courtroom {

// How long the pictures of a message play once. Nothing for a picture that is not there.
struct PictureLengths
{
    std::optional<std::chrono::milliseconds> shout;
    std::optional<std::chrono::milliseconds> preanimation;
    // What the speaker does once after the text.
    std::optional<std::chrono::milliseconds> afterText;
};

enum class Pose {
    // A message without a speaker leaves the one before where it stands.
    Unchanged,
    Preanimation,
    Talking,
    Idle,
    AfterText,
};

// What the stage shows from one moment to the next.
struct StageMoment
{
    std::chrono::milliseconds time{0};
    Pose pose = Pose::Unchanged;
    // When the pose began, which may be some moments ago.
    std::chrono::milliseconds poseStart{0};
    ao2::Offset offset{}; // NOLINT(readability-redundant-member-init)
    bool hasDesk = true;
    // Those next to the speaker show, if there are any.
    bool hasPartner = false;
    bool hasSpeedLines = false;
    bool hasChatbox = false;
};

// Everything that happens in one message, by the time since its start. It is known before the message begins, so
// pictures can be loaded and sounds planned in advance.
struct MessagePlan
{
    // Until then the shout is shown over the stage of the message before.
    std::chrono::milliseconds shoutEnd{0};
    // Then the stage may slide to the speaker. AO2-Client rests a moment before and after it.
    struct Slide
    {
        std::chrono::milliseconds start{0};
        std::chrono::milliseconds length{0};
    };
    std::optional<Slide> slide{}; // NOLINT(readability-redundant-member-init)
    // The first moment is the end of both.
    QList<StageMoment> moments{}; // NOLINT(readability-redundant-member-init)
    MessageText text{}; // NOLINT(readability-redundant-member-init)
    // The evidence and the effect come with the text too.
    std::chrono::milliseconds textStart{0};
    std::optional<std::chrono::milliseconds> sound{}; // NOLINT(readability-redundant-member-init)
    // Shakes and flashes of the message and its text, in order.
    QList<TimedEffect> effects{}; // NOLINT(readability-redundant-member-init)
    // The time from which the next message may play.
    std::chrono::milliseconds end{0};

    // What the stage shows at a time; nothing during the shout and the slide.
    [[nodiscard]] std::optional<StageMoment> at(std::chrono::milliseconds time) const;
};

// textDelay is what the character's file says about the preanimation, slideTime what the background says about the way
// from the position before; nothing when the stage does not slide.
[[nodiscard]] MessagePlan planMessage(const ChatMessage &message, const PictureLengths &lengths,
                                      std::optional<std::chrono::milliseconds> textDelay, const TextSpeed &speed,
                                      std::optional<std::chrono::milliseconds> slideTime = std::nullopt);

} // namespace ao::courtroom
