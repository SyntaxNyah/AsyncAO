// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"
#include "ui/stylesheet.h"

#include <QList>
#include <QStringList>

#include <chrono>
#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// Time since the screen started.
using ScreenTime = std::chrono::duration<double, std::milli>;

// A keyframe with its values worked out for one element.
struct StyledKeyframe
{
    double position = 0;
    QStringList properties;
    ComputedStyle style;
    // How the animation goes from here to the next keyframe, when this one says so itself.
    std::optional<Timing> timing{}; // NOLINT(readability-redundant-member-init)
};

// How the style of one element moves over time: from the old style to a new one, and through its animations.
class Motion
{
public:
    [[nodiscard]] const ComputedStyle &target() const { return m_target; }

    // The first style appears at once; later ones move there as their transitions say.
    void setTarget(const ComputedStyle &style, ScreenTime now);
    [[nodiscard]] bool hasAnimation(const QString &name) const;
    // Whether one of its keyframes has to be worked out again for a new size of the window.
    [[nodiscard]] bool dependsOnViewport(const QString &name) const;
    void setKeyframes(const QString &name, const QList<StyledKeyframe> &keyframes);
    void addAnimation(const Animation &animation, const QList<StyledKeyframe> &keyframes, ScreenTime now);

    [[nodiscard]] ComputedStyle styleAt(ScreenTime now) const;
    // Forgets transitions that have ended; true while something still moves.
    bool removeEnded(ScreenTime now);
    [[nodiscard]] bool changesLayout() const { return m_changesLayout; }
    // Whether there is anything that can still change its look.
    [[nodiscard]] bool isRunning() const { return !m_transitions.empty() || !m_animations.empty(); }
    // Whether nothing that runs can move it or anything else.
    [[nodiscard]] bool staysInPlace() const { return m_staysInPlace; }

private:
    struct RunningTransition
    {
        const AnimatableProperty *property = nullptr;
        std::shared_ptr<const ComputedStyle> from;
        Transition transition;
        ScreenTime start{0};
    };

    struct RunningAnimation
    {
        Animation animation;
        QList<StyledKeyframe> keyframes;
        ScreenTime start{0};
        // How far it had come when it was paused.
        std::optional<ScreenTime> pausedAt;
    };

    void updateAnimations(ScreenTime now);
    // Whether a property like this changes with a transition or an animation.
    [[nodiscard]] bool runs(bool (*isMeant)(const AnimatableProperty &)) const;
    void noteWhatRuns();
    static void apply(const RunningAnimation &running, ScreenTime now, ComputedStyle &style);

    ComputedStyle m_target;
    bool m_hasTarget = false;
    bool m_changesLayout = false;
    bool m_staysInPlace = true;
    std::vector<RunningTransition> m_transitions;
    std::vector<RunningAnimation> m_animations;
};

} // namespace ao::ui
