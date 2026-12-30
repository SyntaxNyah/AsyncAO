// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "look/look.h"

#include <QList>
#include <QPointF>
#include <QRectF>
#include <QSizeF>
#include <QVector4D>

#include <optional>

namespace ao::viewport {

// The picture is drawn several times for a shadow, an outline or a glitch.
struct Copy
{
    enum class Kind {
        Usual,
        // Only its shape, in one color.
        Shape,
        // It lights up what is behind it.
        Glowing,
    };

    // In pixels of the stage.
    QPointF moved;
    Kind kind = Kind::Usual;
    // What its colors are multiplied by, and its opacity.
    QVector4D color{1, 1, 1, 1};
    // The part of the picture's height.
    double top = 0;
    double bottom = 1;
    bool operator==(const Copy &) const = default;
};

// From black over this color to white, by how light the picture is.
struct Paint
{
    QColor upper;
    QColor lower;
    // Where the lower color begins, as a share of the height.
    double split = 1;
    bool operator==(const Paint &) const = default;
};

// A look at one moment, on a stage of a certain size.
struct ShownLook
{
    // In degrees, around the middle of each copy.
    double angle = 0;
    look::Filter filter = look::Filter::None;
    std::optional<Paint> paint;
    // From the farthest to the nearest.
    QList<Copy> copies;
    bool operator==(const ShownLook &) const = default;
};

[[nodiscard]] ShownLook lookAt(const look::Look &look, images::Time time, QSizeF stage);
// Where the look brings a picture that would lie there.
[[nodiscard]] QRectF areaWithLook(const look::Look &look, const QRectF &area, images::Time time, QSizeF stage);

} // namespace ao::viewport
