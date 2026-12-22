#pragma once

#include "ui/style.h"

#include <QRectF>
#include <QSGGeometryNode>
#include <QSizeF>

namespace ao::ui {

// An element without its border, which is what background pictures fill.
struct PaddingBox
{
    QRectF rect;
    Corners<double> radii{};
};
[[nodiscard]] PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size);

// The radii in pixels; no corner takes more than half of the shorter side.
[[nodiscard]] Corners<double> resolvedRadii(const Corners<Length> &radius, QSizeF size);

// Draws the shadows, background colour and border of an element. All of these nodes share one material that has no
// settings of its own, so the scene graph draws many of them in one go.
class BoxNode : public QSGGeometryNode
{
public:
    BoxNode();

    void setBox(const ComputedStyle &style, QSizeF size);
};

} // namespace ao::ui
