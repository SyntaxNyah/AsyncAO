// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"
#include "ui/tiling.h"

#include <QObject>
#include <QPointer>
#include <QRectF>
#include <QSGGeometryNode>
#include <QSGMaterialShader>
#include <QSGTextureProvider>
#include <QVector4D>

#include <array>
#include <vector>

namespace ao::ui {

// Writes the matrix and the opacity that every uniform block of ours starts with; false when nothing changed.
bool writeMatrixAndOpacity(QSGMaterialShader::RenderState &state);

enum class Shader {
    Gradient,
    Blur,
    DropShadow,
    Composite,
};

// The values of a shader's uniform block after the matrix and the opacity, in the order the shader lists them.
using ShaderValues = std::vector<QVector4D>;

[[nodiscard]] QVector4D toVector(double x, double y, double z, double w);

// Draws a rectangle with one of our shaders. It belongs to the render thread, like every node.
class ShaderNode : public QObject, public QSGGeometryNode
{
    Q_OBJECT

public:
    // As many as the shader with the most pictures reads.
    static constexpr std::size_t maximumTextures = 3;
    using Providers = std::array<QSGTextureProvider *, maximumTextures>;

    explicit ShaderNode(Shader shader);

    void setRect(const QRectF &rect);
    void setValues(const ShaderValues &values);
    void setProviders(const Providers &providers);

    void preprocess() override;

private Q_SLOTS:
    void onTextureChanged();

private:
    QSGGeometry m_geometry;
    std::array<QPointer<QSGTextureProvider>, maximumTextures> m_providers;
};

// A gradient that fills a whole rectangle with rounded corners.
[[nodiscard]] ShaderValues gradientValues(const Gradient &gradient, QSizeF size, const Corners<Radius> &radii);
// A gradient in the tiles of a background layer, which the shader draws in the tiling's area.
[[nodiscard]] ShaderValues gradientValues(const Gradient &gradient, const Tiling &tiling, const BackgroundAreas &areas);

} // namespace ao::ui
