// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/lettermotion.h"

#include <cmath>
#include <numbers>

// The numbers are those of AsyncAO 2, so that everyone sees the same.
namespace ao::app {

using look::LetterEffect;

namespace {

// A swing back and forth, a little later or earlier for each letter.
struct Swing
{
    // Per second.
    double pace = 0;
    // In radians.
    double perLetter = 0;

    [[nodiscard]] double angleAt(LetterTime time, qsizetype number) const
    {
        return (time.count() * pace * 2 * std::numbers::pi) + (static_cast<double>(number) * perLetter);
    }
};

QColor hue(double degrees)
{
    constexpr double wholeTurn = 360;
    constexpr float saturation = 0.85F;
    return QColor::fromHsvF(static_cast<float>(std::fmod(degrees, wholeTurn) / wholeTurn), saturation, 1);
}

QColor dimmed(const QColor &color, double amount)
{
    return QColor::fromRgbF(static_cast<float>(color.redF() * amount), static_cast<float>(color.greenF() * amount),
                            static_cast<float>(color.blueF() * amount), color.alphaF());
}

} // namespace

bool movesLetters(LetterEffect effect)
{
    switch (effect) {
    case LetterEffect::Shake:
    case LetterEffect::Wave:
    case LetterEffect::Bounce:
    case LetterEffect::Sway:
    case LetterEffect::Shiver:
    case LetterEffect::Wobble:
    case LetterEffect::Tremble:
    case LetterEffect::Float:
        return true;
    case LetterEffect::None:
    case LetterEffect::Rainbow:
    case LetterEffect::Pulse:
    case LetterEffect::Gradient:
    case LetterEffect::Blink:
    case LetterEffect::Sparkle:
        break;
    }
    return false;
}

bool changesInTime(LetterEffect effect)
{
    return effect != LetterEffect::None && effect != LetterEffect::Gradient;
}

QPointF letterOffset(LetterEffect effect, LetterTime time, qsizetype number)
{
    switch (effect) {
    case LetterEffect::Shake: {
        constexpr Swing swing{.pace = 21, .perLetter = 1.7};
        constexpr double size = 1.6;
        constexpr double unevenness = 1.37;
        const double angle = swing.angleAt(time, number);
        return {size * std::sin(angle), size * std::cos(angle * unevenness)};
    }
    case LetterEffect::Wave: {
        constexpr Swing swing{.pace = 4.4, .perLetter = 0.55};
        constexpr double size = 2.6;
        return {0, size * std::sin(swing.angleAt(time, number))};
    }
    case LetterEffect::Bounce: {
        constexpr Swing swing{.pace = 3, .perLetter = -0.6};
        constexpr double size = 3;
        return {0, -size * std::abs(std::sin(swing.angleAt(time, number)))};
    }
    case LetterEffect::Sway: {
        constexpr Swing swing{.pace = 3.6, .perLetter = 0.5};
        constexpr double size = 2.4;
        return {size * std::sin(swing.angleAt(time, number)), 0};
    }
    case LetterEffect::Shiver: {
        constexpr Swing swing{.pace = 30, .perLetter = 2.4};
        constexpr double size = 1.2;
        return {size * std::sin(swing.angleAt(time, number)), 0};
    }
    case LetterEffect::Wobble: {
        constexpr Swing swing{.pace = 1.6, .perLetter = 0.9};
        constexpr double size = 1.8;
        const double angle = swing.angleAt(time, number);
        return {size * std::cos(angle), size * std::sin(angle)};
    }
    case LetterEffect::Tremble: {
        constexpr Swing swing{.pace = 27, .perLetter = 2.1};
        constexpr double size = 1.1;
        return {0, size * std::sin(swing.angleAt(time, number))};
    }
    case LetterEffect::Float: {
        constexpr Swing swing{.pace = 0.9, .perLetter = 0};
        constexpr double size = 2;
        return {0, size * std::sin(swing.angleAt(time, number))};
    }
    case LetterEffect::None:
    case LetterEffect::Rainbow:
    case LetterEffect::Pulse:
    case LetterEffect::Gradient:
    case LetterEffect::Blink:
    case LetterEffect::Sparkle:
        break;
    }
    return {};
}

QColor letterColor(LetterEffect effect, const QColor &usual, LetterTime time, qsizetype number)
{
    const auto index = static_cast<double>(number);
    switch (effect) {
    case LetterEffect::Rainbow: {
        constexpr double perSecond = 95;
        constexpr double perLetter = 16;
        return hue((time.count() * perSecond) + (index * perLetter));
    }
    case LetterEffect::Gradient: {
        constexpr double perLetter = 26;
        return hue(index * perLetter);
    }
    case LetterEffect::Pulse: {
        constexpr Swing swing{.pace = 2.2, .perLetter = -0.35};
        constexpr double darkest = 0.6;
        return dimmed(usual, darkest + ((1 - darkest) * (1 + std::sin(swing.angleAt(time, number))) / 2));
    }
    case LetterEffect::Blink: {
        constexpr Swing swing{.pace = 2.6, .perLetter = 0};
        constexpr double darkest = 0.35;
        return dimmed(usual, darkest + ((1 - darkest) * std::pow(std::sin(swing.angleAt(time, number)), 2)));
    }
    case LetterEffect::Sparkle: {
        constexpr Swing swing{.pace = 1.3, .perLetter = 1.7};
        constexpr double sharpness = 6;
        const double share = std::pow((1 + std::sin(swing.angleAt(time, number))) / 2, sharpness);
        const auto lit = [share](float part) { return static_cast<float>(part + ((1 - part) * share)); };
        return QColor::fromRgbF(lit(usual.redF()), lit(usual.greenF()), lit(usual.blueF()), usual.alphaF());
    }
    case LetterEffect::None:
    case LetterEffect::Shake:
    case LetterEffect::Wave:
    case LetterEffect::Bounce:
    case LetterEffect::Sway:
    case LetterEffect::Shiver:
    case LetterEffect::Wobble:
    case LetterEffect::Tremble:
    case LetterEffect::Float:
        break;
    }
    return usual;
}

} // namespace ao::app
