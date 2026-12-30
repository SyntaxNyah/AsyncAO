// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/movement.h"

#include <QEasingCurve>
#include <QRandomGenerator>

#include <algorithm>

namespace ao::viewport {

namespace {

// AO2-Client's do_screenshake (courtroom.cpp).
constexpr images::Time joltTime{20};
constexpr qsizetype jolts = 15;
constexpr double farthestJolt = 7.0 / 192;

} // namespace

Shake randomShake(images::Time start)
{
    Shake shake{.start = start, .jolts = {}};
    shake.jolts.reserve(jolts);
    const auto random = [] {
        constexpr int steps = 1000;
        return farthestJolt * QRandomGenerator::global()->bounded(-steps, steps) / steps;
    };
    for (qsizetype i = 0; i < jolts; ++i) {
        const double x = random();
        shake.jolts.append({x, random()});
    }
    return shake;
}

images::Time lengthOf(const Shake &shake)
{
    return joltTime * static_cast<double>(shake.jolts.size());
}

QPointF slidTo(const Slide &slide, const QPointF &place, images::Time time)
{
    static const QEasingCurve curve(QEasingCurve::InOutCubic);
    if (slide.length <= images::Time(0)) {
        return time < slide.start ? slide.from : place;
    }
    const double share = std::clamp((time - slide.start) / slide.length, 0.0, 1.0);
    return slide.from + ((place - slide.from) * curve.valueForProgress(share));
}

QPointF joltAt(const Shake &shake, images::Time time)
{
    if (time < shake.start || time >= shake.start + lengthOf(shake)) {
        return {};
    }
    const double step = (time - shake.start) / joltTime;
    const auto last = std::min(static_cast<qsizetype>(step), shake.jolts.size() - 1);
    const QPointF from = shake.jolts.at(last);
    return from + ((shake.jolts.value(last + 1) - from) * (step - static_cast<double>(last)));
}

} // namespace ao::viewport
