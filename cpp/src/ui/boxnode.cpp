#include "ui/boxnode.h"

#include "ui/shadernode.h"

#include <QSGMaterial>
#include <QSGMaterialShader>
#include <QVector2D>
#include <QVector4D>

#include <algorithm>
#include <array>
#include <vector>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr std::size_t cornersPerQuad = 4;
constexpr std::size_t indicesPerQuad = 6;
// Beyond this many blur radii, a shadow is too faint to see.
constexpr double shadowReach = 1.3;
// Room for the soft pixel around an edge.
constexpr double edgeRoom = 1;

struct Rgba
{
    static constexpr std::size_t channelCount = 4;
    std::array<quint8, channelCount> channels{};
};

// What box.vert reads for every corner of a quad.
struct Vertex
{
    QVector2D position;
    QVector4D shape;
    QVector4D radii;
    QVector4D widths;
    Rgba background;
    Sides<Rgba> border;
};

// One box or one shadow.
struct Quad
{
    QRectF rect;
    // How far it can be seen around the rectangle.
    double reach = edgeRoom;
    // The corners' values, except for their place.
    Vertex values;
};

const QSGGeometry::AttributeSet &vertexLayout()
{
    using Geometry = QSGGeometry;
    constexpr int pair = 2;
    constexpr int four = 4;
    static const std::array attributes{
        Geometry::Attribute::createWithAttributeType(0, pair, Geometry::FloatType, Geometry::PositionAttribute),
        Geometry::Attribute::createWithAttributeType(1, four, Geometry::FloatType, Geometry::UnknownAttribute),
        Geometry::Attribute::createWithAttributeType(2, four, Geometry::FloatType, Geometry::UnknownAttribute),
        Geometry::Attribute::createWithAttributeType(3, four, Geometry::FloatType, Geometry::UnknownAttribute),
        Geometry::Attribute::createWithAttributeType(4, four, Geometry::UnsignedByteType, Geometry::ColorAttribute),
        Geometry::Attribute::createWithAttributeType(5, four, Geometry::UnsignedByteType, Geometry::ColorAttribute),
        Geometry::Attribute::createWithAttributeType(6, four, Geometry::UnsignedByteType, Geometry::ColorAttribute),
        Geometry::Attribute::createWithAttributeType(7, four, Geometry::UnsignedByteType, Geometry::ColorAttribute),
        Geometry::Attribute::createWithAttributeType(8, four, Geometry::UnsignedByteType, Geometry::ColorAttribute),
    };
    static const Geometry::AttributeSet layout{
        .count = static_cast<int>(attributes.size()), .stride = sizeof(Vertex), .attributes = attributes.data()};
    return layout;
}

class BoxShader : public QSGMaterialShader
{
public:
    BoxShader()
    {
        setShaderFileName(VertexStage, u":/shaders/box.vert.qsb"_s);
        setShaderFileName(FragmentStage, u":/shaders/box.frag.qsb"_s);
    }

    bool updateUniformData(RenderState &state, QSGMaterial * /*newMaterial*/, QSGMaterial * /*oldMaterial*/) override
    {
        return writeMatrixAndOpacity(state);
    }
};

class BoxMaterial : public QSGMaterial
{
public:
    BoxMaterial() { setFlag(Blending); }

    [[nodiscard]] QSGMaterialType *type() const override
    {
        static QSGMaterialType type;
        return &type;
    }
    [[nodiscard]] QSGMaterialShader *createShader(QSGRendererInterface::RenderMode /*mode*/) const override
    {
        return new BoxShader;
    }
    // All of them are equal, which is what lets their nodes be drawn together.
    [[nodiscard]] int compare(const QSGMaterial * /*other*/) const override { return 0; }
};

// The scene graph wants colours already multiplied with their alpha.
Rgba premultiplied(const QColor &color)
{
    const QRgb value = qPremultiply(color.rgba());
    return {{static_cast<quint8>(qRed(value)), static_cast<quint8>(qGreen(value)), static_cast<quint8>(qBlue(value)),
             static_cast<quint8>(qAlpha(value))}};
}

QVector4D toVector(const Corners<double> &corners)
{
    return {static_cast<float>(corners.topLeft), static_cast<float>(corners.topRight),
            static_cast<float>(corners.bottomRight), static_cast<float>(corners.bottomLeft)};
}

QVector4D toVector(const Sides<double> &sides)
{
    return {static_cast<float>(sides.top), static_cast<float>(sides.right), static_cast<float>(sides.bottom),
            static_cast<float>(sides.left)};
}

// Sharp corners stay sharp.
Corners<double> grown(const Corners<double> &radii, double amount)
{
    const auto grow = [amount](double radius) { return radius > 0 ? std::max(0.0, radius + amount) : 0; };
    return {.topLeft = grow(radii.topLeft),
            .topRight = grow(radii.topRight),
            .bottomRight = grow(radii.bottomRight),
            .bottomLeft = grow(radii.bottomLeft)};
}

double widestOf(const Sides<double> &sides)
{
    return std::max({sides.top, sides.right, sides.bottom, sides.left});
}

Quad shadowQuad(const Shadow &shadow, const QRectF &box, const Corners<double> &radii)
{
    const double spread = shadow.spread;
    Quad quad;
    quad.rect = box.translated(shadow.offset).adjusted(-spread, -spread, spread, spread);
    quad.reach = std::max(edgeRoom, shadow.blur * shadowReach);
    quad.values.radii = toVector(grown(radii, spread));
    // How box.frag knows a shadow; its blur is given as the standard deviation, which is half of the CSS radius.
    quad.values.widths = {-1, static_cast<float>(shadow.blur / 2), 0, 0};
    quad.values.background = premultiplied(shadow.color);
    return quad;
}

Quad boxQuad(const ComputedStyle &style, const QRectF &box, const Corners<double> &radii)
{
    Quad quad;
    quad.rect = box;
    quad.values.radii = toVector(radii);
    quad.values.widths = toVector(style.borderWidth);
    quad.values.background = premultiplied(style.background);
    quad.values.border = {.top = premultiplied(style.borderColor.top),
                          .right = premultiplied(style.borderColor.right),
                          .bottom = premultiplied(style.borderColor.bottom),
                          .left = premultiplied(style.borderColor.left)};
    return quad;
}

void addQuad(const Quad &quad, std::vector<Vertex> &vertices, std::vector<quint16> &indices)
{
    constexpr std::array<std::size_t, indicesPerQuad> twoTriangles{0, 1, 2, 2, 1, 3};
    for (const std::size_t corner : twoTriangles) {
        indices.push_back(static_cast<quint16>(vertices.size() + corner));
    }
    const QRectF seen = quad.rect.adjusted(-quad.reach, -quad.reach, quad.reach, quad.reach);
    const QPointF middle = quad.rect.center();
    for (const QPointF corner : {seen.topLeft(), seen.topRight(), seen.bottomLeft(), seen.bottomRight()}) {
        const QPointF fromMiddle = corner - middle;
        Vertex vertex = quad.values;
        vertex.position = QVector2D(corner);
        vertex.shape = {static_cast<float>(fromMiddle.x()), static_cast<float>(fromMiddle.y()),
                        static_cast<float>(quad.rect.width() / 2), static_cast<float>(quad.rect.height() / 2)};
        vertices.push_back(vertex);
    }
}

} // namespace

Corners<double> resolvedRadii(const Corners<Length> &radius, QSizeF size)
{
    const double shorter = std::min(size.width(), size.height());
    const auto resolve
        = [shorter](const Length &length) { return std::min(length.resolveOrZero(shorter), shorter / 2); };
    return {.topLeft = resolve(radius.topLeft),
            .topRight = resolve(radius.topRight),
            .bottomRight = resolve(radius.bottomRight),
            .bottomLeft = resolve(radius.bottomLeft)};
}

PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size)
{
    const Sides<double> &border = style.borderWidth;
    return {.rect = QRectF({0, 0}, size).adjusted(border.left, border.top, -border.right, -border.bottom),
            .radii = grown(resolvedRadii(style.radius, size), -widestOf(border))};
}

BoxNode::BoxNode()
{
    auto *geometry = new QSGGeometry(vertexLayout(), 0, 0);
    geometry->setDrawingMode(QSGGeometry::DrawTriangles);
    // Boxes change while something is hovered or animated.
    geometry->setVertexDataPattern(QSGGeometry::DynamicPattern);
    setGeometry(geometry);
    setMaterial(new BoxMaterial);
    setFlags(OwnsGeometry | OwnsMaterial);
}

void BoxNode::setBox(const ComputedStyle &style, QSizeF size)
{
    const QRectF box({0, 0}, size);
    const Corners<double> radii = resolvedRadii(style.radius, size);
    const std::size_t mostQuads = static_cast<std::size_t>(style.shadows.size()) + 1;
    std::vector<Vertex> vertices;
    std::vector<quint16> indices;
    vertices.reserve(mostQuads * cornersPerQuad);
    indices.reserve(mostQuads * indicesPerQuad);
    // The first shadow in the list lies on top.
    for (qsizetype i = style.shadows.size() - 1; i >= 0; --i) {
        addQuad(shadowQuad(style.shadows.at(i), box, radii), vertices, indices);
    }
    if (style.background.alpha() > 0 || widestOf(style.borderWidth) > 0) {
        addQuad(boxQuad(style, box, radii), vertices, indices);
    }

    const auto vertexCount = static_cast<int>(vertices.size());
    if (geometry()->vertexCount() != vertexCount) {
        geometry()->allocate(vertexCount, static_cast<int>(indices.size()));
    }
    std::ranges::copy(vertices, static_cast<Vertex *>(geometry()->vertexData()));
    std::ranges::copy(indices, geometry()->indexDataAsUShort());
    geometry()->markVertexDataDirty();
    geometry()->markIndexDataDirty();
    markDirty(DirtyGeometry);
}

} // namespace ao::ui
