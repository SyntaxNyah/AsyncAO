#pragma once

#include "ui/style.h"

#include <QRectF>
#include <QSGGeometry>
#include <QSizeF>

#include <vector>

namespace ao::ui {

// Triangles with a colour at every corner.
struct Mesh
{
    std::vector<QSGGeometry::ColoredPoint2D> vertices;
    std::vector<quint16> indices;
};

// An element without its border, which is what backgrounds fill.
struct PaddingBox
{
    QRectF rect;
    Corners<double> radii{};
};
[[nodiscard]] PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size);

// The radii in pixels; no corner takes more than half of the shorter side.
[[nodiscard]] Corners<double> resolvedRadii(const Corners<Length> &radius, QSizeF size);

// The shadows, border and background colour of an element.
[[nodiscard]] Mesh makeBoxMesh(const ComputedStyle &style, QSizeF size);

} // namespace ao::ui
