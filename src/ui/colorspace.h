// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QColor>

#include <array>

namespace ao::ui {

// The spaces of CSS in which colours can be written and mixed.
enum class ColorSpace {
    Srgb,
    SrgbLinear,
    Hsl,
    Hwb,
    Lab,
    Lch,
    Oklab,
    Oklch,
};

constexpr std::size_t colorCoordinates = 3;

// The coordinates in the order of the CSS function: hues in degrees, lightness of "lab" and "lch" up to 100,
// every other share up to 1.
struct SpaceColor
{
    std::array<double, colorCoordinates> parts{};
    double alpha = 1;
};

// What cannot be shown in sRGB is cut off at its edges.
[[nodiscard]] QColor toColor(ColorSpace space, const SpaceColor &color);
[[nodiscard]] SpaceColor fromColor(ColorSpace space, const QColor &color);

// As CSS color-mix() does, with shares up to 1; a sum below 1 makes the result more transparent.
[[nodiscard]] QColor mixColors(ColorSpace space, const QColor &first, double firstShare, const QColor &second,
                               double secondShare);

} // namespace ao::ui
