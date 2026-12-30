// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/motion.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Whether a name in transition-property, which can be a shorthand or "all", means this property.
bool covers(const QString &name, const QString &property)
{
    return name == u"all" || name == property
        || parseDeclarations(name + u": 0").value_or(DeclarationBlock()).normal.contains(property);
}

const Transition *transitionFor(const ComputedStyle &style, const QString &property)
{
    // The last one that matches wins.
    for (qsizetype i = style.transitions.size() - 1; i >= 0; --i) {
        const Transition &transition = style.transitions.at(i);
        if (covers(transition.property, property)) {
            return &transition;
        }
    }
    return nullptr;
}

// How far through its keyframes an animation is, or nothing while it has no effect.
std::optional<double> keyframePosition(const Animation &animation, ScreenTime elapsed)
{
    const ScreenTime duration(animation.duration);
    // Without a duration, even endless rounds are over at once.
    const bool hasDuration = duration.count() > 0;
    const double iterations = hasDuration ? animation.iterations : std::min(animation.iterations, 1.0);
    const double rounds = hasDuration ? elapsed / duration : iterations;
    const bool isBefore = elapsed.count() < 0;
    const bool isAfter = !isBefore && rounds >= iterations;
    if ((isBefore && !animation.fillsBefore) || (isAfter && !animation.fillsAfter)) {
        return std::nullopt;
    }

    const double done = isBefore ? 0 : std::min(rounds, iterations);
    // The end of the last round is its own end, not the start of another one.
    const double round = isAfter && done > 0 ? std::ceil(done) - 1 : std::floor(done);
    const double share = done - round;
    const bool isOddRound = std::fmod(round, 2) == 1;
    const bool isReversed = animation.startsReversed != (animation.alternates && isOddRound);
    return isReversed ? 1 - share : share;
}

} // namespace

void Motion::setTarget(const ComputedStyle &style, ScreenTime now)
{
    std::shared_ptr<const ComputedStyle> shown;
    for (const AnimatableProperty &property : animatableProperties()) {
        if (!m_hasTarget || property.isEqual(m_target, style)) {
            continue;
        }
        if (shown == nullptr) {
            shown = std::make_shared<const ComputedStyle>(styleAt(now));
        }
        std::erase_if(m_transitions,
                      [&property](const RunningTransition &running) { return running.property == &property; });
        const Transition *transition = transitionFor(style, property.name);
        if (transition != nullptr && transition->duration.count() + transition->delay.count() > 0) {
            m_transitions.push_back({.property = &property, .from = shown, .transition = *transition, .start = now});
        }
    }
    m_target = style;
    m_hasTarget = true;
    updateAnimations(now);
    noteWhatRuns();
}

void Motion::updateAnimations(ScreenTime now)
{
    const auto find
        = [this](const QString &name) { return std::ranges::find(m_target.animations, name, &Animation::name); };
    std::erase_if(m_animations, [this, &find](const RunningAnimation &running) {
        return find(running.animation.name) == m_target.animations.end();
    });
    for (RunningAnimation &running : m_animations) {
        running.animation = *find(running.animation.name);
        if (running.animation.isPaused && !running.pausedAt) {
            running.pausedAt = now - running.start;
        } else if (!running.animation.isPaused && running.pausedAt) {
            running.start = now - *running.pausedAt;
            running.pausedAt.reset();
        }
    }
}

bool Motion::hasAnimation(const QString &name) const
{
    return std::ranges::any_of(m_animations,
                               [&name](const RunningAnimation &running) { return running.animation.name == name; });
}

bool Motion::dependsOnViewport(const QString &name) const
{
    return std::ranges::any_of(m_animations, [&name](const RunningAnimation &running) {
        const auto depends = [](const StyledKeyframe &keyframe) { return keyframe.style.dependsOnViewport; };
        return running.animation.name == name && std::ranges::any_of(running.keyframes, depends);
    });
}

void Motion::setKeyframes(const QString &name, const QList<StyledKeyframe> &keyframes)
{
    for (RunningAnimation &running : m_animations) {
        if (running.animation.name == name) {
            running.keyframes = keyframes;
        }
    }
    noteWhatRuns();
}

void Motion::addAnimation(const Animation &animation, const QList<StyledKeyframe> &keyframes, ScreenTime now)
{
    RunningAnimation running{.animation = animation, .keyframes = keyframes, .start = now, .pausedAt = {}};
    if (animation.isPaused) {
        running.pausedAt = ScreenTime(0);
    }
    m_animations.push_back(running);
    noteWhatRuns();
}

ComputedStyle Motion::styleAt(ScreenTime now) const
{
    ComputedStyle style = m_target;
    for (const RunningTransition &running : m_transitions) {
        const ScreenTime elapsed = now - running.start - running.transition.delay;
        const ScreenTime duration(running.transition.duration);
        const double share = duration.count() > 0 ? elapsed / duration : 1;
        const double progress = running.transition.timing.at(std::clamp(share, 0.0, 1.0));
        running.property->mix(*running.from, m_target, progress, style);
    }
    for (const RunningAnimation &running : m_animations) {
        apply(running, now, style);
    }
    return style;
}

void Motion::apply(const RunningAnimation &running, ScreenTime now, ComputedStyle &style)
{
    const Animation &animation = running.animation;
    const ScreenTime elapsed = running.pausedAt.value_or(now - running.start) - animation.delay;
    const auto position = keyframePosition(animation, elapsed);
    if (!position) {
        return;
    }

    // Without a keyframe at the start or the end, the element's own style stands there.
    const StyledKeyframe ownStart{.position = 0, .properties = {}, .style = style};
    const StyledKeyframe ownEnd{.position = 1, .properties = {}, .style = style};
    for (const AnimatableProperty &property : animatableProperties()) {
        const StyledKeyframe *before = nullptr;
        const StyledKeyframe *after = nullptr;
        for (const StyledKeyframe &keyframe : running.keyframes) {
            if (!keyframe.properties.contains(property.name)) {
                continue;
            }
            if (keyframe.position <= *position) {
                before = &keyframe;
            } else if (after == nullptr) {
                after = &keyframe;
            }
        }
        if (before == nullptr && after == nullptr) {
            continue;
        }
        const StyledKeyframe &start = before == nullptr ? ownStart : *before;
        const StyledKeyframe &end = after != nullptr ? *after : start.position < 1 ? ownEnd : start;
        const double distance = end.position - start.position;
        const Timing &timing = start.timing ? *start.timing : animation.timing;
        const double progress = distance > 0 ? timing.at((*position - start.position) / distance) : 1;
        property.mix(start.style, end.style, progress, style);
    }
}

bool Motion::removeEnded(ScreenTime now)
{
    const auto ended = std::erase_if(m_transitions, [now](const RunningTransition &running) {
        return now - running.start >= running.transition.delay + running.transition.duration;
    });
    if (ended > 0) {
        noteWhatRuns();
    }
    const auto isMoving = [now](const RunningAnimation &running) {
        const Animation &animation = running.animation;
        const ScreenTime duration(animation.duration);
        const ScreenTime end = animation.delay + (duration.count() > 0 ? duration * animation.iterations : duration);
        return !running.pausedAt && now - running.start < end;
    };
    return !m_transitions.empty() || std::ranges::any_of(m_animations, isMoving);
}

bool Motion::runs(bool (*isMeant)(const AnimatableProperty &)) const
{
    const auto isIn = [isMeant](const StyledKeyframe &keyframe) {
        return std::ranges::any_of(animatableProperties(), [&keyframe, isMeant](const AnimatableProperty &property) {
            return isMeant(property) && keyframe.properties.contains(property.name);
        });
    };
    return std::ranges::any_of(m_transitions,
                               [isMeant](const RunningTransition &running) { return isMeant(*running.property); })
        || std::ranges::any_of(m_animations, [&isIn](const RunningAnimation &running) {
               return std::ranges::any_of(running.keyframes, isIn);
           });
}

void Motion::noteWhatRuns()
{
    m_changesLayout = runs([](const AnimatableProperty &property) { return property.changesLayout; });
    m_staysInPlace = !runs([](const AnimatableProperty &property) {
        return property.changesLayout || (property.name != u"opacity" && !property.name.contains(u"color"));
    });
}

} // namespace ao::ui
