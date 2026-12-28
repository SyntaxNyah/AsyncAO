// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QColor>
#include <QList>
#include <QPoint>
#include <QString>

#include <optional>

// How a player wants their character and their text to look, as the MEX packet carries it. Its format is in
// docs/PROTOCOL.md.
namespace ao::look {

enum class Filter {
    None,
    Grayscale,
    Invert,
    Sepia,
    Posterize,
    Red,
    Green,
    Blue,
    Solarize,
    Threshold,
    Duotone,
    Warm,
    Cool,
    Neon,
    Infrared,
    PixelArt,
};

enum class Motion {
    None,
    Orbit,
    Bounce,
    Sway,
    Drift,
    Shake,
    Spiral,
    Pendulum,
};

enum class Glitch {
    None,
    Classic,
    Heavy,
    Torn,
    Static,
    Echo,
};

// Another color for the lower part of a character that is painted.
struct Split
{
    // Where it begins, in percent from the top.
    int from = 0;
    QColor color;
    bool operator==(const Split &) const = default;
};

struct GlitchColors
{
    QColor left;
    QColor right;
    bool operator==(const GlitchColors &) const = default;
};

// Points of a path lie on a square of this many places on each side.
inline constexpr int pathGrid = 16;
inline constexpr qsizetype mostPathPoints = 16;

struct Look
{
    std::optional<QColor> tint;
    Filter filter = Filter::None;
    // Only seen with a tint and the filter for greys, which together paint the character.
    std::optional<Split> split;
    bool isRainbow = false;
    // In percent.
    static constexpr int usual = 100;
    int opacity = usual;
    int brightness = usual;
    int scale = usual;
    // In degrees.
    int rotation = 0;
    bool isMirrored = false;
    bool glows = false;
    bool wobbles = false;
    bool spins = false;
    bool hasShadow = false;
    std::optional<QColor> outline;
    Motion motion = Motion::None;
    // Points from -8 to 7 around the usual place, in place of the motion.
    QList<QPoint> path{}; // NOLINT(readability-redundant-member-init)
    Glitch glitch = Glitch::None;
    std::optional<GlitchColors> glitchColors;

    bool operator==(const Look &) const = default;
    [[nodiscard]] bool isUsual() const { return *this == Look(); }
    // Whether it goes on changing by itself.
    [[nodiscard]] bool moves() const
    {
        return isRainbow || wobbles || spins || motion != Motion::None || !path.isEmpty() || glitch != Glitch::None;
    }
};

// Options and values that are not known are left out, and numbers are brought into their range.
[[nodiscard]] Look readLook(const QString &text);
// Empty for the usual look.
[[nodiscard]] QString writeLook(const Look &look);

// One option by its name in the format, with its value; nothing or "false" takes it back.
[[nodiscard]] Look withOption(const Look &look, const QString &name, const QString &value);
// "true" for one without a value, and empty for one that is not set. Numbers always have a value.
[[nodiscard]] QString optionOf(const Look &look, const QString &name);

// The same without anything that moves or flickers.
[[nodiscard]] Look atRest(Look look);

// By their names in the format; None for one that is not known, and an empty name for None.
[[nodiscard]] Filter filterNamed(const QString &name);
[[nodiscard]] Motion motionNamed(const QString &name);
[[nodiscard]] Glitch glitchNamed(const QString &name);
[[nodiscard]] QString nameOf(Filter filter);
[[nodiscard]] QString nameOf(Motion motion);
[[nodiscard]] QString nameOf(Glitch glitch);
// Six hexadecimal digits; nothing for any other text.
[[nodiscard]] std::optional<QColor> colorNamed(const QString &digits);

} // namespace ao::look
