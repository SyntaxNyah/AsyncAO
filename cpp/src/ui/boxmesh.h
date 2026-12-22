#pragma once

#include "ui/style.h"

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

// The shadows, border and background of an element.
[[nodiscard]] Mesh makeBoxMesh(const ComputedStyle &style, QSizeF size);

} // namespace ao::ui
