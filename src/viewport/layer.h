// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "look/look.h"
#include "viewport/movement.h"
#include "viewport/shownlook.h"

#include <QPointF>
#include <QRectF>
#include <QSizeF>

#include <optional>

namespace ao::viewport {

enum class Fit {
    // As high as the stage, in the middle of it, with its own proportions.
    Height,
    // Exactly as large as the stage.
    Stretch,
};

enum class Scaling {
    // As AO2 does it: pictures that are made larger keep hard pixels unless they are stretched.
    Automatic,
    Smooth,
    Pixels,
};

// One picture of the scene, still or moving.
struct Layer
{
    images::Animation picture;
    // When it starts to play, on the viewport's clock.
    images::Time start{0};
    Fit fit = Fit::Height;
    Scaling scaling = Scaling::Automatic;
    // How far it is moved, as shares of the stage.
    QPointF offset{}; // NOLINT(readability-redundant-member-init)
    bool isMirrored = false;
    look::Look look{}; // NOLINT(readability-redundant-member-init)
    std::optional<Slide> slide{}; // NOLINT(readability-redundant-member-init)
    std::optional<Shake> shake{}; // NOLINT(readability-redundant-member-init)
};

// When the layer is to be drawn again because it moves or its look does; nothing when it rests from then on.
[[nodiscard]] std::optional<images::Time> nextMovementAfter(const Layer &layer, images::Time time);

// A layer as it looks at one moment on a stage of a certain size.
struct ShownLayer
{
    images::Animation picture;
    qsizetype frame = 0;
    // Where the whole picture lies on the stage, in pixels.
    QRectF place;
    bool isMirrored = false;
    bool hasHardPixels = false;
    // Nothing for the usual one.
    std::optional<ShownLook> look;

    [[nodiscard]] const QImage &image() const { return picture.image(frame); }
    // It is drawn smaller than it is, which needs smaller copies of the picture to look smooth.
    [[nodiscard]] bool isReduced() const;
    // Where a part of the picture lies on the stage before the look turns or copies it.
    [[nodiscard]] QRectF unturnedAreaOf(const QRectF &part) const;
    // Everything on the stage that the part covers, with the turning and the copies of the look.
    [[nodiscard]] QRectF areaOf(const QRectF &part) const;
};

// The layer must have at least one frame.
[[nodiscard]] ShownLayer shownAt(const Layer &layer, images::Time time, QSizeF stage);

} // namespace ao::viewport
