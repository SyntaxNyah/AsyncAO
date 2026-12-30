// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/messageplan.h"

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::courtroom {

namespace {

using std::chrono::milliseconds;

// The moments that everything else depends on.
struct Times
{
    milliseconds stageStart{0};
    milliseconds textStart{0};
    milliseconds textEnd{0};
    // The start of the stage when there is no preanimation.
    milliseconds preanimationEnd{0};
    // The end of the text when nothing is played after it.
    milliseconds afterTextEnd{0};
    bool hasPreanimation = false;
    // A zoom begins whenever the speaker is asked to speak: first here,
    std::optional<milliseconds> zoomStart;
    // and later here. Only this one hides a desk that came with the text.
    std::optional<milliseconds> laterZoom;
};

bool isSpeaking(const MessageText &text, milliseconds time)
{
    const auto next = std::ranges::upper_bound(text.letters, time, {}, &Letter::time);
    return next != text.letters.begin() && std::prev(next)->isSpoken;
}

// As AO2-Client does it, a preanimation that was cut brings no zoom; only what is played after the text does then.
void setZoom(Times &times, bool isCut, bool textWaits)
{
    if (!isCut) {
        // Without a wait it comes at once, and again after the preanimation.
        times.zoomStart = textWaits ? times.preanimationEnd : times.textStart;
        if (times.preanimationEnd > times.textStart) {
            times.laterZoom = times.preanimationEnd;
        }
    }
    if (times.afterTextEnd > times.textEnd) {
        times.zoomStart = times.zoomStart.value_or(times.afterTextEnd);
        times.laterZoom = times.laterZoom.value_or(times.afterTextEnd);
    }
}

Times timesOf(milliseconds stageStart, const ChatMessage &message, const PictureLengths &lengths,
              std::optional<milliseconds> textDelay, const MessageText &text)
{
    Times times;
    times.stageStart = stageStart;
    times.textStart = times.stageStart;
    times.preanimationEnd = times.stageStart;
    const bool hasSpeaker = !message.emote.isEmpty();
    bool isCut = false;
    times.hasPreanimation = hasSpeaker && message.preanimation && lengths.preanimation;
    if (times.hasPreanimation) {
        times.preanimationEnd += *lengths.preanimation;
        if (message.preanimation->textWaits) {
            times.textStart += std::min(*lengths.preanimation, textDelay.value_or(milliseconds::max()));
            // The first letter ends a preanimation that still plays.
            isCut = times.textStart < times.preanimationEnd && !text.letters.isEmpty();
            if (isCut) {
                times.preanimationEnd = times.textStart;
            }
        }
    }
    times.textEnd = times.textStart + text.length;
    times.afterTextEnd = times.textEnd;
    // Only someone whose mouth still moves goes on to it.
    if (hasSpeaker && lengths.afterText && times.preanimationEnd <= times.textEnd && isSpeaking(text, text.length)) {
        times.afterTextEnd += *lengths.afterText;
    }
    if (hasSpeaker && message.zooms) {
        setZoom(times, isCut, times.hasPreanimation && message.preanimation->textWaits);
    }
    return times;
}

Pose poseAt(milliseconds time, const ChatMessage &message, const Times &times, const MessageText &text)
{
    if (message.emote.isEmpty()) {
        return Pose::Unchanged;
    }
    if (time < times.preanimationEnd) {
        return Pose::Preanimation;
    }
    if (time < times.textEnd) {
        return isSpeaking(text, time - times.textStart) ? Pose::Talking : Pose::Idle;
    }
    return time < times.afterTextEnd ? Pose::AfterText : Pose::Idle;
}

bool hasDesk(ao2::DeskModifier desk, bool isText)
{
    switch (desk) {
    case ao2::DeskModifier::hidden:
        return false;
    case ao2::DeskModifier::shown:
        return true;
    case ao2::DeskModifier::hide_during_preanim:
    case ao2::DeskModifier::hide_and_center_during_preanim:
        return isText;
    case ao2::DeskModifier::show_during_preanim:
    case ao2::DeskModifier::show_during_preanim_then_center:
        return !isText;
    }
    return true;
}

StageMoment momentAt(milliseconds time, const ChatMessage &message, const Times &times, const MessageText &text)
{
    using enum ao2::DeskModifier;
    const bool isText = time >= times.textStart;
    const bool isZoomed = times.zoomStart && time >= *times.zoomStart;
    const bool isZoomedAgain = times.laterZoom && time >= *times.laterZoom;
    const bool isCentered
        = isText ? message.desk == show_during_preanim_then_center : message.desk == hide_and_center_during_preanim;
    // A speaker who was only centered for the preanimation goes back to the side with the text, even in a zoom.
    const bool isBackAtSide = isText && message.desk == hide_and_center_during_preanim && !isZoomedAgain;
    // The partner who is sent away for the preanimation does not come back.
    const bool isPartnerAway
        = isZoomed || isCentered || (message.desk == hide_and_center_during_preanim && times.hasPreanimation);
    return {.time = time,
            .pose = poseAt(time, message, times, text),
            .poseStart = time,
            .offset = isCentered || (isZoomed && !isBackAtSide) ? ao2::Offset() : message.offset,
            .hasDesk = hasDesk(message.desk, isText) && !isZoomedAgain,
            .hasPartner = !isPartnerAway,
            .hasSpeedLines = isZoomed,
            // An additive message without text shows the text before it again.
            .hasChatbox = isText && (!message.text.isEmpty() || message.isAdditive)};
}

QList<StageMoment> momentsOf(const ChatMessage &message, const Times &times, const MessageText &text)
{
    QList<milliseconds> changes{times.stageStart, times.preanimationEnd, times.textStart, times.textEnd,
                                times.afterTextEnd};
    bool wasSpoken = true;
    for (const Letter &letter : text.letters) {
        if (std::exchange(wasSpoken, letter.isSpoken) != letter.isSpoken) {
            changes.append(times.textStart + letter.time);
        }
    }
    std::ranges::sort(changes);
    const auto repeated = std::ranges::unique(changes);
    changes.erase(repeated.begin(), repeated.end());

    QList<StageMoment> moments;
    moments.reserve(changes.size());
    for (const milliseconds time : std::as_const(changes)) {
        StageMoment moment = momentAt(time, message, times, text);
        if (!moments.isEmpty() && moments.constLast().pose == moment.pose) {
            moment.poseStart = moments.constLast().poseStart;
        }
        moments.append(moment);
    }
    return moments;
}

QList<TimedEffect> effectsOf(const ChatMessage &message, const Times &times, const MessageText &text)
{
    QList<TimedEffect> effects;
    for (const milliseconds shake : message.shakes) {
        effects.append({.time = times.stageStart + shake, .effect = TextEffect::Shake});
    }
    if (message.hasRealization) {
        effects.append({.time = times.textStart, .effect = TextEffect::Flash});
    }
    for (const TimedEffect &effect : text.effects) {
        effects.append({.time = times.textStart + effect.time, .effect = effect.effect});
    }
    std::ranges::stable_sort(effects, {}, &TimedEffect::time);
    return effects;
}

} // namespace

std::optional<StageMoment> MessagePlan::at(milliseconds time) const
{
    const auto next = std::ranges::upper_bound(moments, time, {}, &StageMoment::time);
    return next == moments.begin() ? std::nullopt : std::optional(*std::prev(next));
}

MessagePlan planMessage(const ChatMessage &message, const PictureLengths &lengths,
                        std::optional<milliseconds> textDelay, const TextSpeed &speed,
                        std::optional<milliseconds> slideTime)
{
    // AO2-Client's TRANSITION_BOOKEND_DELAY.
    constexpr milliseconds rest{300};
    const milliseconds shoutEnd = lengths.shout.value_or(milliseconds(0));
    const auto slide
        = slideTime ? std::optional(MessagePlan::Slide{.start = shoutEnd + rest, .length = *slideTime}) : std::nullopt;
    const milliseconds stageStart = slide ? slide->start + slide->length + rest : shoutEnd;
    MessageText text = readMessageText(message.text, message.textColor, speed, message.letterEffects);
    const Times times = timesOf(stageStart, message, lengths, textDelay, text);
    MessagePlan plan{.shoutEnd = shoutEnd,
                     .slide = slide,
                     .moments = momentsOf(message, times, text),
                     .textStart = times.textStart,
                     .effects = effectsOf(message, times, text),
                     .end = times.textEnd};
    if (message.sound) {
        plan.sound = times.stageStart + message.sound->delay;
    }
    plan.text = std::move(text);
    return plan;
}

} // namespace ao::courtroom
