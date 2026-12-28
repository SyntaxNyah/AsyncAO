// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QPointF>
#include <QRectF>
#include <QSGGeometry>

#include <algorithm>
#include <array>
#include <limits>
#include <vector>

namespace ao::ui {

// The attribute at this place of a shader, for the table that describes a vertex.
[[nodiscard]] inline QSGGeometry::Attribute fourFloats(int location)
{
    constexpr int count = 4;
    return QSGGeometry::Attribute::createWithAttributeType(location, count, QSGGeometry::FloatType,
                                                           QSGGeometry::UnknownAttribute);
}

// The place of the corner, which the scene graph has to know.
[[nodiscard]] inline QSGGeometry::Attribute cornerPosition(int location)
{
    constexpr int count = 2;
    return QSGGeometry::Attribute::createWithAttributeType(location, count, QSGGeometry::FloatType,
                                                           QSGGeometry::PositionAttribute);
}

// Rectangles that are drawn all at once. Vertex is what the shader reads for each corner.
template<typename Vertex> class Quads
{
public:
    // The table outlives the geometry, which belongs to the caller.
    [[nodiscard]] static QSGGeometry *newGeometry(const QSGGeometry::AttributeSet &layout)
    {
        auto *geometry = new QSGGeometry(layout, 0, 0);
        geometry->setDrawingMode(QSGGeometry::DrawTriangles);
        // They change while something is hovered or animated.
        geometry->setVertexDataPattern(QSGGeometry::DynamicPattern);
        return geometry;
    }

    void clear()
    {
        m_vertices.clear();
        m_indices.clear();
    }

    [[nodiscard]] bool isEmpty() const { return m_vertices.empty(); }

    [[nodiscard]] bool hasRoomFor(std::size_t quads) const
    {
        // The scene graph only draws nodes together that use short indices.
        constexpr std::size_t mostCorners = std::numeric_limits<quint16>::max();
        constexpr std::size_t cornersPerQuad = 4;
        return m_vertices.size() + (quads * cornersPerQuad) <= mostCorners;
    }

    // The function returns the vertex for a corner of the area.
    template<typename MakeVertex> void add(const QRectF &area, const MakeVertex &vertexAt)
    {
        constexpr auto twoTriangles = std::to_array<std::size_t>({0, 1, 2, 2, 1, 3});
        for (const std::size_t corner : twoTriangles) {
            m_indices.push_back(static_cast<quint16>(m_vertices.size() + corner));
        }
        for (const QPointF corner : {area.topLeft(), area.topRight(), area.bottomLeft(), area.bottomRight()}) {
            m_vertices.push_back(vertexAt(corner));
        }
    }

    void copyTo(QSGGeometry &geometry) const
    {
        const auto vertexCount = static_cast<int>(m_vertices.size());
        if (geometry.vertexCount() != vertexCount) {
            geometry.allocate(vertexCount, static_cast<int>(m_indices.size()));
        }
        std::ranges::copy(m_vertices, static_cast<Vertex *>(geometry.vertexData()));
        std::ranges::copy(m_indices, geometry.indexDataAsUShort());
        geometry.markVertexDataDirty();
        geometry.markIndexDataDirty();
    }

private:
    std::vector<Vertex> m_vertices;
    std::vector<quint16> m_indices;
};

} // namespace ao::ui
