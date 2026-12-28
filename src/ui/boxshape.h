// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"

#include <QRectF>
#include <QSizeF>
#include <QVector4D>

namespace ao::ui {

// As in CSS, a line gets no wider than asked for and never vanishes.
[[nodiscard]] double lineOnPixels(double width, double pixelRatio);
[[nodiscard]] Sides<double> bordersOnPixels(const Sides<double> &border, double pixelRatio);

// An element without its border, which is what background pictures fill.
struct PaddingBox
{
    QRectF rect;
    Corners<Radius> radii{};
};
[[nodiscard]] PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size, double pixelRatio);

// The radii in pixels, made smaller together when two corners would overlap.
[[nodiscard]] Corners<Radius> resolvedRadii(const Corners<CornerRadius> &radius, QSizeF size);

// The two directions as vectors, in the order of roundedbox.glsl.
[[nodiscard]] QVector4D acrossOf(const Corners<Radius> &radii);
[[nodiscard]] QVector4D downOf(const Corners<Radius> &radii);
// Smaller by the width of the border beside each corner.
[[nodiscard]] Corners<Radius> insideBorder(const Corners<Radius> &radii, const Sides<double> &border);

} // namespace ao::ui
