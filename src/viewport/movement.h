// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"

#include <QList>
#include <QPointF>

namespace ao::viewport {

// Brings a layer from another place to its own, slowly at both ends.
struct Slide
{
    // Where the layer comes from, as shares of the stage.
    QPointF from;
    images::Time start{0};
    images::Time length{0};
};

// Jolts a layer around its place for a moment.
struct Shake
{
    images::Time start{0};
    // As shares of the height of the stage.
    QList<QPointF> jolts;
};

// As AO2-Client does it, with other jolts each time.
[[nodiscard]] Shake randomShake(images::Time start);
[[nodiscard]] images::Time lengthOf(const Shake &shake);

// What is added to the place, as a share of the stage.
[[nodiscard]] QPointF slidTo(const Slide &slide, const QPointF &place, images::Time time);
// How far the layer is moved, as a share of the stage's height.
[[nodiscard]] QPointF joltAt(const Shake &shake, images::Time time);

} // namespace ao::viewport
