#pragma once

#include "images/animation.h"

#include <QPointF>
#include <QRectF>
#include <QSizeF>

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
};

// A layer as it looks at one moment on a stage of a certain size.
struct ShownLayer
{
    images::Animation picture;
    qsizetype frame = 0;
    // Where the whole picture lies on the stage, in pixels.
    QRectF place;
    bool isMirrored = false;
    bool hasHardPixels = false;

    [[nodiscard]] const QImage &image() const { return picture.image(frame); }
    // It is drawn smaller than it is, which needs smaller copies of the picture to look smooth.
    [[nodiscard]] bool isReduced() const;
    // Where a part of the picture lies on the stage.
    [[nodiscard]] QRectF placeOf(const QRectF &part) const;
};

// The layer must have at least one frame.
[[nodiscard]] ShownLayer shownAt(const Layer &layer, images::Time time, QSizeF stage);

} // namespace ao::viewport
