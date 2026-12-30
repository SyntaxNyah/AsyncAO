// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/shadernode.h"

#include "ui/boxshape.h"

#include <QCoreApplication>
#include <QSGMaterial>
#include <QSGMaterialShader>
#include <QSGTexture>
#include <QSurfaceFormat>
#include <QtMath>

#include <algorithm>
#include <bit>
#include <cmath>
#include <iterator>
#include <numbers>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Where the uniform block of every shader has its opacity, and where its own values start (std140 layout).
constexpr qsizetype opacityOffset = 64;
constexpr qsizetype valuesOffset = 80;
constexpr int firstTextureBinding = 1;
constexpr std::size_t shaderCount = static_cast<std::size_t>(Shader::Composite) + 1;
constexpr int cornerCount = 4;

// Qt asks for OpenGL 2.0 otherwise, and some systems take that by its word.
void askForOpenGl()
{
    // The oldest one whose shaders know flat and %.
    constexpr int oldestOpenGl = 3;
    QSurfaceFormat format = QSurfaceFormat::defaultFormat();
    format.setVersion(oldestOpenGl, 0);
    // Qt Quick still uses some of them below 3.2.
    format.setOption(QSurfaceFormat::DeprecatedFunctions);
    QSurfaceFormat::setDefaultFormat(format);
}
Q_COREAPP_STARTUP_FUNCTION(askForOpenGl)

template<typename Value> void write(QByteArray &buffer, qsizetype offset, const Value &value)
{
    const auto bytes = std::bit_cast<std::array<char, sizeof(Value)>>(value);
    std::ranges::copy(bytes, std::next(buffer.begin(), offset));
}

QString shaderFile(Shader shader)
{
    switch (shader) {
    case Shader::Gradient:
        return u":/shaders/gradient.frag.qsb"_s;
    case Shader::Blur:
        return u":/shaders/blur.frag.qsb"_s;
    case Shader::DropShadow:
        return u":/shaders/dropshadow.frag.qsb"_s;
    case Shader::Composite:
        return u":/shaders/composite.frag.qsb"_s;
    }
    return {};
}

class Material : public QSGMaterial
{
public:
    explicit Material(Shader shader) : m_shader(shader) { setFlag(Blending); }

    [[nodiscard]] QSGMaterialType *type() const override
    {
        // The scene graph shares one compiled shader between all materials of a type.
        static std::array<QSGMaterialType, shaderCount> types;
        return &types.at(static_cast<std::size_t>(m_shader));
    }
    [[nodiscard]] QSGMaterialShader *createShader(QSGRendererInterface::RenderMode mode) const override;
    [[nodiscard]] int compare(const QSGMaterial *other) const override
    {
        return this == other ? 0 : (std::less<>()(this, other) ? -1 : 1);
    }

    ShaderValues values;
    std::array<QSGTexture *, ShaderNode::maximumTextures> textures{};

private:
    Shader m_shader;
};

class MaterialShader : public QSGMaterialShader
{
public:
    explicit MaterialShader(Shader shader)
    {
        setShaderFileName(VertexStage, u":/shaders/pass.vert.qsb"_s);
        setShaderFileName(FragmentStage, shaderFile(shader));
    }

    bool updateUniformData(RenderState &state, QSGMaterial *newMaterial, QSGMaterial * /*oldMaterial*/) override
    {
        writeMatrixAndOpacity(state);
        QByteArray &buffer = *state.uniformData();
        const auto &values = static_cast<const Material *>(newMaterial)->values;
        qsizetype offset = valuesOffset;
        for (const QVector4D &value : values) {
            write(buffer, offset, value);
            offset += static_cast<qsizetype>(sizeof(QVector4D));
        }
        return true;
    }

    void updateSampledImage(RenderState &state, int binding, QSGTexture **texture, QSGMaterial *newMaterial,
                            QSGMaterial * /*oldMaterial*/) override
    {
        const auto &textures = static_cast<const Material *>(newMaterial)->textures;
        QSGTexture *wanted = textures.at(static_cast<std::size_t>(binding - firstTextureBinding));
        if (wanted != nullptr) {
            wanted->commitTextureOperations(state.rhi(), state.resourceUpdateBatch());
            *texture = wanted;
        }
    }
};

QSGMaterialShader *Material::createShader(QSGRendererInterface::RenderMode /*mode*/) const
{
    return new MaterialShader(m_shader);
}

constexpr float toFloat(double value)
{
    return static_cast<float>(value);
}

// The line that the positions of a linear gradient's colours are counted on: its direction and length.
struct GradientLine
{
    QPointF direction;
    double length = 0;
};

GradientLine lineOf(const Gradient &gradient, QSizeF size)
{
    const double radians = qDegreesToRadians(gradient.angle);
    QPointF direction(std::sin(radians), -std::cos(radians));
    if (gradient.corner) {
        // Turned so that the other two corners both get the colour in the middle.
        direction = {gradient.corner->x() * size.height(), gradient.corner->y() * size.width()};
        direction /= std::hypot(direction.x(), direction.y());
    }
    // Just long enough for the corners to get the outer colours.
    return {.direction = direction,
            .length = std::abs(size.width() * direction.x()) + std::abs(size.height() * direction.y())};
}

// Both radii of a radial gradient, which reaches to the farthest corner.
QSizeF radiiOf(const Gradient &gradient, QPointF center, QSizeF size)
{
    const QPointF farthest(std::max(center.x(), size.width() - center.x()),
                           std::max(center.y(), size.height() - center.y()));
    if (gradient.isCircle) {
        const double radius = std::hypot(farthest.x(), farthest.y());
        return {radius, radius};
    }
    return {farthest.x() * std::numbers::sqrt2, farthest.y() * std::numbers::sqrt2};
}

// The position of every stop as a share of the line; stops without one are spread between their neighbours.
QList<double> stopPositions(const QList<Gradient::Stop> &stops, double lineLength)
{
    const auto last = stops.size() - 1;
    // Nothing for a stop that leaves its place open; the first and the last one always have a place.
    const auto positionOf = [&stops, lineLength, last](qsizetype index) -> std::optional<double> {
        const auto pixels = stops.at(index).position.resolve(lineLength);
        if (pixels) {
            return lineLength > 0 ? *pixels / lineLength : 0;
        }
        return index == 0 ? std::optional(0.0) : index == last ? std::optional(1.0) : std::nullopt;
    };

    QList<double> positions;
    for (qsizetype i = 0; i <= last; ++i) {
        qsizetype next = i;
        while (!positionOf(next)) {
            ++next;
        }
        const double before = positions.isEmpty() ? 0 : positions.constLast();
        const double end = positionOf(next).value_or(1);
        const double position = next == i ? end : before + ((end - before) / static_cast<double>(next - i + 1));
        // CSS moves a stop that lies before an earlier one up to that one.
        positions.append(positions.isEmpty() ? position : std::max(position, before));
    }
    return positions;
}

} // namespace

QVector4D toVector(double x, double y, double z, double w)
{
    return {toFloat(x), toFloat(y), toFloat(z), toFloat(w)};
}

bool writeMatrixAndOpacity(QSGMaterialShader::RenderState &state)
{
    QByteArray &buffer = *state.uniformData();
    if (state.isMatrixDirty()) {
        const QMatrix4x4 matrix = state.combinedMatrix();
        constexpr int columnCount = 4;
        for (int column = 0; column < columnCount; ++column) {
            write(buffer, column * static_cast<qsizetype>(sizeof(QVector4D)), matrix.column(column));
        }
    }
    if (state.isOpacityDirty()) {
        write(buffer, opacityOffset, state.opacity());
    }
    return state.isMatrixDirty() || state.isOpacityDirty();
}

ShaderNode::ShaderNode(Shader shader) : m_geometry(QSGGeometry::defaultAttributes_TexturedPoint2D(), cornerCount)
{
    setGeometry(&m_geometry);
    setMaterial(new Material(shader));
    setFlag(OwnsMaterial);
    setFlag(UsePreprocess);
}

void ShaderNode::setRect(const QRectF &rect)
{
    QSGGeometry::updateTexturedRectGeometry(&m_geometry, rect, QRectF(0, 0, 1, 1));
    markDirty(DirtyGeometry);
}

void ShaderNode::setValues(const ShaderValues &values)
{
    static_cast<Material *>(material())->values = values;
    markDirty(DirtyMaterial);
}

void ShaderNode::setProviders(const Providers &providers)
{
    for (std::size_t i = 0; i < providers.size(); ++i) {
        QPointer<QSGTextureProvider> &current = m_providers.at(i);
        if (current == providers.at(i)) {
            continue;
        }
        if (current != nullptr) {
            disconnect(current, nullptr, this, nullptr);
        }
        current = providers.at(i);
        if (current != nullptr) {
            connect(current, &QSGTextureProvider::textureChanged, this, &ShaderNode::onTextureChanged,
                    Qt::DirectConnection);
        }
    }
    markDirty(DirtyMaterial);
}

void ShaderNode::onTextureChanged()
{
    markDirty(DirtyMaterial);
}

// Runs before each frame: brings the captured pictures up to date.
void ShaderNode::preprocess()
{
    auto &textures = static_cast<Material *>(material())->textures;
    for (std::size_t i = 0; i < m_providers.size(); ++i) {
        const QSGTextureProvider *provider = m_providers.at(i);
        QSGTexture *texture = provider != nullptr ? provider->texture() : nullptr;
        if (auto *dynamicTexture = qobject_cast<QSGDynamicTexture *>(texture)) {
            dynamicTexture->updateTexture();
        }
        // A shader always reads all its pictures, so those without use show the first one.
        // Nothing may be left from the last frame, because that picture can be gone.
        textures.at(i) = texture != nullptr || i == 0 ? texture : textures.front();
    }
}

ShaderValues gradientValues(const Gradient &gradient, QSizeF size, const Corners<Radius> &radii)
{
    const QRectF whole({0, 0}, size);
    const Tiling tiling{.area = whole, .origin = {}, .tile = size, .gap = {}, .repeatsX = false, .repeatsY = false};
    return gradientValues(gradient, tiling, {.origin = whole, .clip = whole, .clipRadii = radii});
}

ShaderValues gradientValues(const Gradient &gradient, const Tiling &tiling, const BackgroundAreas &areas)
{
    const QSizeF size = tiling.tile;
    QPointF center(gradient.centerX.resolveOrZero(size.width()), gradient.centerY.resolveOrZero(size.height()));
    QVector4D line;
    double lineLength = 0;
    switch (gradient.kind) {
    case Gradient::Kind::Linear: {
        const GradientLine linear = lineOf(gradient, size);
        center = {size.width() / 2, size.height() / 2};
        line = toVector(linear.direction.x(), linear.direction.y(), linear.length, 0);
        lineLength = linear.length;
        break;
    }
    case Gradient::Kind::Radial: {
        const QSizeF reach = radiiOf(gradient, center, size);
        line = toVector(reach.width(), reach.height(), 0, 0);
        lineLength = reach.width();
        break;
    }
    case Gradient::Kind::Conic: {
        constexpr double fullTurn = 360;
        line = toVector(gradient.angle / fullTurn, 0, 0, 0);
        lineLength = 1;
        break;
    }
    }

    const Corners<Radius> &radii = areas.clipRadii;
    const QPointF clipStart = areas.clip.topLeft();
    const QPointF partInClip = tiling.area.topLeft() - clipStart;
    const QPointF tileInClip = tiling.origin - clipStart;
    ShaderValues values{
        toVector(static_cast<double>(gradient.kind), gradient.repeats ? 1 : 0,
                 static_cast<double>(gradient.stops.size()), 0),
        toVector(tiling.area.width(), tiling.area.height(), center.x(), center.y()),
        line,
        acrossOf(radii),
    };
    const QList<double> positions = stopPositions(gradient.stops, lineLength);
    constexpr qsizetype positionsPerVector = 4;
    constexpr qsizetype lastInVector = positionsPerVector - 1;
    for (qsizetype i = 0; i < Gradient::maximumStops; i += positionsPerVector) {
        values.push_back(toVector(positions.value(i), positions.value(i + 1), positions.value(i + 2),
                                  positions.value(i + lastInVector)));
    }
    for (qsizetype i = 0; i < Gradient::maximumStops; ++i) {
        const QColor color = gradient.stops.value(i).color;
        const double alpha = color.isValid() ? color.alphaF() : 0;
        values.push_back(toVector(color.redF() * alpha, color.greenF() * alpha, color.blueF() * alpha, alpha));
    }
    values.push_back(toVector(partInClip.x(), partInClip.y(), areas.clip.width(), areas.clip.height()));
    values.push_back(toVector(tileInClip.x(), tileInClip.y(), size.width(), size.height()));
    values.push_back(
        toVector(tiling.repeatsX ? 1 : 0, tiling.repeatsY ? 1 : 0, tiling.gap.width(), tiling.gap.height()));
    values.push_back(downOf(radii));
    return values;
}

} // namespace ao::ui

#include "moc_shadernode.cpp"
