#include "ui/boxnode.h"

#include "ui/shadernode.h"

#include <QSGMaterial>
#include <QSGMaterialShader>
#include <QVector2D>
#include <QVector4D>

#include <algorithm>
#include <array>
#include <cmath>
#include <limits>
#include <vector>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr std::size_t cornersPerQuad = 4;
constexpr std::size_t indicesPerQuad = 6;
constexpr std::size_t frameSides = 4;
// Beyond this many blur radii, a shadow is too faint to see.
constexpr double shadowReach = 1.3;
// A shadow is at most a fiftieth of its strength this far out, which is less than one step of a colour.
constexpr double noticeableReach = 1;
// Room for the soft pixel around an edge.
constexpr double edgeRoom = 1;
// What box.frag finds in place of the first border width when it is to draw something else.
constexpr float shadowMark = -1;
constexpr float plainMark = -2;
constexpr float insetMark = -3;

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
    // The spread of an inset shadow, or how the four sides of a border are drawn.
    float extra = 0;
    QVector4D radiiDown;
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
        Geometry::Attribute::createWithAttributeType(9, 1, Geometry::FloatType, Geometry::UnknownAttribute),
        Geometry::Attribute::createWithAttributeType(10, four, Geometry::FloatType, Geometry::UnknownAttribute),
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

// One that only shows in the letters is drawn by an EffectLayer.
QColor backgroundOf(const ComputedStyle &style)
{
    return style.clipsToText() ? QColor(Qt::transparent) : style.background;
}

// The scene graph wants colours already multiplied with their alpha.
Rgba premultiplied(const QColor &color)
{
    const QRgb value = qPremultiply(color.rgba());
    return {{static_cast<quint8>(qRed(value)), static_cast<quint8>(qGreen(value)), static_cast<quint8>(qBlue(value)),
             static_cast<quint8>(qAlpha(value))}};
}

void setRadii(Vertex &vertex, const Corners<Radius> &radii)
{
    vertex.radii = acrossOf(radii);
    vertex.radiiDown = downOf(radii);
}

QVector4D toVector(const Sides<double> &sides)
{
    return {static_cast<float>(sides.top), static_cast<float>(sides.right), static_cast<float>(sides.bottom),
            static_cast<float>(sides.left)};
}

// Sharp corners stay sharp.
Corners<Radius> grown(const Corners<Radius> &radii, double amount)
{
    const auto grow = [amount](const Radius &radius) {
        const bool isRound = radius.across > 0 && radius.down > 0;
        return isRound
            ? Radius{.across = std::max(0.0, radius.across + amount), .down = std::max(0.0, radius.down + amount)}
            : Radius();
    };
    return {.topLeft = grow(radii.topLeft),
            .topRight = grow(radii.topRight),
            .bottomRight = grow(radii.bottomRight),
            .bottomLeft = grow(radii.bottomLeft)};
}

double widestOf(const Sides<double> &sides)
{
    return std::max({sides.top, sides.right, sides.bottom, sides.left});
}

// Four line styles as one number in base 4, top first, as box.frag takes it apart.
float packed(const Sides<LineStyle> &styles)
{
    constexpr int base = 4;
    int number = 0;
    for (const LineStyle style : {styles.left, styles.bottom, styles.right, styles.top}) {
        // A side without a line has no width, and then its style does not matter.
        number = (number * base) + (style == LineStyle::None ? 0 : static_cast<int>(style));
    }
    return static_cast<float>(number);
}

Quad insetQuad(const Shadow &shadow, const PaddingBox &padding)
{
    Quad quad;
    quad.rect = padding.rect;
    setRadii(quad.values, padding.radii);
    // How box.frag knows an inset shadow.
    quad.values.widths = {insetMark, static_cast<float>(shadow.blur / 2), static_cast<float>(shadow.offset.x()),
                          static_cast<float>(shadow.offset.y())};
    quad.values.extra = static_cast<float>(shadow.spread);
    quad.values.background = premultiplied(shadow.color);
    return quad;
}

Quad shadowQuad(const Shadow &shadow, const QRectF &box, const Corners<Radius> &radii)
{
    const double spread = shadow.spread;
    Quad quad;
    quad.rect = box.translated(shadow.offset).adjusted(-spread, -spread, spread, spread);
    quad.reach = std::max(edgeRoom, shadow.blur * shadowReach);
    setRadii(quad.values, grown(radii, spread));
    // How box.frag knows a shadow; its blur is given as the standard deviation, which is half of the CSS radius.
    quad.values.widths = {shadowMark, static_cast<float>(shadow.blur / 2), 0, 0};
    quad.values.background = premultiplied(shadow.color);
    return quad;
}

// As in CSS, a line gets no wider than asked for and never vanishes.
double lineOnPixels(double width, double pixelRatio)
{
    // What was calculated can be a hair less than the pixel it stands for.
    constexpr double hair = 0.01;
    return width > 0 ? std::max(1.0, std::floor((width * pixelRatio) + hair)) / pixelRatio : 0;
}

Sides<double> bordersOnPixels(const Sides<double> &border, double pixelRatio)
{
    return {.top = lineOnPixels(border.top, pixelRatio),
            .right = lineOnPixels(border.right, pixelRatio),
            .bottom = lineOnPixels(border.bottom, pixelRatio),
            .left = lineOnPixels(border.left, pixelRatio)};
}

Quad boxQuad(const ComputedStyle &style, const QRectF &box, const Corners<Radius> &radii, double pixelRatio)
{
    Quad quad;
    quad.rect = box;
    setRadii(quad.values, radii);
    quad.values.widths = toVector(bordersOnPixels(style.borderWidth, pixelRatio));
    quad.values.extra = packed(style.borderStyle);
    quad.values.background = premultiplied(backgroundOf(style));
    // A border picture is drawn in place of the border colours.
    if (style.borderImage.picture.isEmpty()) {
        quad.values.border = {.top = premultiplied(style.borderColor.top),
                              .right = premultiplied(style.borderColor.right),
                              .bottom = premultiplied(style.borderColor.bottom),
                              .left = premultiplied(style.borderColor.left)};
    }
    return quad;
}

bool hasOutline(const ComputedStyle &style)
{
    return style.outlineWidth > 0 && style.outlineColor.alpha() > 0;
}

// A border of its own, around the box at a distance.
Quad outlineQuad(const ComputedStyle &style, const QRectF &box, const Corners<Radius> &radii, double pixelRatio)
{
    const double line = lineOnPixels(style.outlineWidth, pixelRatio);
    const double reach = onPixels(style.outlineOffset, pixelRatio) + line;
    Quad quad;
    quad.rect = box.adjusted(-reach, -reach, reach, reach);
    setRadii(quad.values, grown(radii, reach));
    const auto width = static_cast<float>(line);
    quad.values.widths = {width, width, width, width};
    const LineStyle look = style.outlineStyle;
    quad.values.extra = packed({.top = look, .right = look, .bottom = look, .left = look});
    const Rgba color = premultiplied(style.outlineColor);
    quad.values.border = {.top = color, .right = color, .bottom = color, .left = color};
    return quad;
}

using Vertices = std::vector<Vertex>;
using Indices = std::vector<quint16>;

// Draws only this area of the box or shadow.
void addArea(const Quad &quad, const QRectF &area, Vertices &vertices, Indices &indices)
{
    constexpr std::array<std::size_t, indicesPerQuad> twoTriangles{0, 1, 2, 2, 1, 3};
    for (const std::size_t corner : twoTriangles) {
        indices.push_back(static_cast<quint16>(vertices.size() + corner));
    }
    const QPointF middle = quad.rect.center();
    for (const QPointF corner : {area.topLeft(), area.topRight(), area.bottomLeft(), area.bottomRight()}) {
        const QPointF fromMiddle = corner - middle;
        Vertex vertex = quad.values;
        vertex.position = QVector2D(corner);
        vertex.shape = {static_cast<float>(fromMiddle.x()), static_cast<float>(fromMiddle.y()),
                        static_cast<float>(quad.rect.width() / 2), static_cast<float>(quad.rect.height() / 2)};
        vertices.push_back(vertex);
    }
}

// Leaves a part out in the middle, so that no time is spent on pixels that need nothing or something simpler.
void addFrame(const Quad &quad, const QRectF &hole, Vertices &vertices, Indices &indices)
{
    const QRectF seen = quad.rect.adjusted(-quad.reach, -quad.reach, quad.reach, quad.reach);
    const QRectF gap = hole & seen;
    if (gap.isEmpty()) {
        addArea(quad, seen, vertices, indices);
        return;
    }
    const std::array<QRectF, frameSides> sides{
        QRectF(seen.topLeft(), QPointF(seen.right(), gap.top())),
        QRectF(QPointF(seen.left(), gap.top()), gap.bottomLeft()),
        QRectF(gap.topRight(), QPointF(seen.right(), gap.bottom())),
        QRectF(QPointF(seen.left(), gap.bottom()), seen.bottomRight()),
    };
    for (const QRectF &side : sides) {
        if (!side.isEmpty()) {
            addArea(quad, side, vertices, indices);
        }
    }
}

// The part of a box that has only its background colour; empty when it is too small to be worth its own corners.
QRectF insideOf(const ComputedStyle &style, const QRectF &box, const Corners<Radius> &radii)
{
    constexpr double smallestSide = 24;
    const double widest = widestOf(style.borderWidth);
    double across = widest;
    double down = widest;
    for (const Radius &radius : {radii.topLeft, radii.topRight, radii.bottomRight, radii.bottomLeft}) {
        across = std::max(across, radius.across);
        down = std::max(down, radius.down);
    }
    across = std::ceil(across + edgeRoom);
    down = std::ceil(down + edgeRoom);
    const QRectF inside = box.adjusted(across, down, -across, -down);
    return std::min(inside.width(), inside.height()) >= smallestSide ? inside : QRectF();
}

} // namespace

Corners<Radius> resolvedRadii(const Corners<CornerRadius> &radius, QSizeF size)
{
    const auto resolve = [size](const CornerRadius &corner) {
        const Radius result{.across = corner.across.resolveOrZero(size.width()),
                            .down = corner.down.resolveOrZero(size.height())};
        return result.across > 0 && result.down > 0 ? result : Radius();
    };
    Corners<Radius> radii{.topLeft = resolve(radius.topLeft),
                          .topRight = resolve(radius.topRight),
                          .bottomRight = resolve(radius.bottomRight),
                          .bottomLeft = resolve(radius.bottomLeft)};
    double share = 1;
    const auto fit = [&share](double first, double second, double side) {
        share = first + second > side ? std::min(share, side / (first + second)) : share;
    };
    fit(radii.topLeft.across, radii.topRight.across, size.width());
    fit(radii.bottomLeft.across, radii.bottomRight.across, size.width());
    fit(radii.topLeft.down, radii.bottomLeft.down, size.height());
    fit(radii.topRight.down, radii.bottomRight.down, size.height());
    if (share < 1) {
        for (Radius *corner : {&radii.topLeft, &radii.topRight, &radii.bottomRight, &radii.bottomLeft}) {
            corner->across *= share;
            corner->down *= share;
        }
    }
    return radii;
}

QVector4D acrossOf(const Corners<Radius> &radii)
{
    return {static_cast<float>(radii.topLeft.across), static_cast<float>(radii.topRight.across),
            static_cast<float>(radii.bottomRight.across), static_cast<float>(radii.bottomLeft.across)};
}

QVector4D downOf(const Corners<Radius> &radii)
{
    return {static_cast<float>(radii.topLeft.down), static_cast<float>(radii.topRight.down),
            static_cast<float>(radii.bottomRight.down), static_cast<float>(radii.bottomLeft.down)};
}

Corners<Radius> insideBorder(const Corners<Radius> &radii, const Sides<double> &border)
{
    const auto shrunk = [](const Radius &radius, double across, double down) {
        return Radius{.across = std::max(0.0, radius.across - across), .down = std::max(0.0, radius.down - down)};
    };
    return {.topLeft = shrunk(radii.topLeft, border.left, border.top),
            .topRight = shrunk(radii.topRight, border.right, border.top),
            .bottomRight = shrunk(radii.bottomRight, border.right, border.bottom),
            .bottomLeft = shrunk(radii.bottomLeft, border.left, border.bottom)};
}

PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size, double pixelRatio)
{
    const Sides<double> border = bordersOnPixels(style.borderWidth, pixelRatio);
    return {.rect = QRectF({0, 0}, size).adjusted(border.left, border.top, -border.right, -border.bottom),
            .radii = insideBorder(resolvedRadii(style.radius, size), border)};
}

bool hasBox(const ComputedStyle &style)
{
    return backgroundOf(style).alpha() > 0 || style.borderWidth != Sides<double>{} || !style.shadows.isEmpty()
        || hasOutline(style);
}

bool isPlain(const ComputedStyle &style)
{
    return backgroundOf(style).alphaF() == 1 && style.radius == ComputedStyle().radius
        && style.borderWidth == Sides<double>{} && style.shadows.isEmpty() && !hasOutline(style);
}

QRectF boxAreaOf(const ComputedStyle &style, QSizeF size)
{
    const QRectF box({0, 0}, size);
    QRectF area = box;
    for (const Shadow &shadow : style.shadows) {
        if (shadow.isInset) {
            continue;
        }
        const double reach = shadow.spread + (shadow.blur * noticeableReach);
        area |= box.translated(shadow.offset).adjusted(-reach, -reach, reach, reach);
    }
    if (hasOutline(style)) {
        const double reach = std::max(0.0, style.outlineOffset + style.outlineWidth);
        area |= box.adjusted(-reach, -reach, reach, reach);
    }
    return area;
}

struct BoxNode::Content
{
    std::vector<Vertex> vertices;
    std::vector<quint16> indices;
};

BoxNode::BoxNode() : m_content(std::make_unique<Content>())
{
    auto *geometry = new QSGGeometry(vertexLayout(), 0, 0);
    geometry->setDrawingMode(QSGGeometry::DrawTriangles);
    // Boxes change while something is hovered or animated.
    geometry->setVertexDataPattern(QSGGeometry::DynamicPattern);
    setGeometry(geometry);
    setMaterial(new BoxMaterial);
    setFlags(OwnsGeometry | OwnsMaterial);
}

BoxNode::~BoxNode() = default;

void BoxNode::clear()
{
    m_content->vertices.clear();
    m_content->indices.clear();
}

bool BoxNode::hasRoomFor(const ComputedStyle &style) const
{
    // The scene graph only draws nodes together that use short indices.
    constexpr std::size_t mostCorners = std::numeric_limits<quint16>::max();
    // Shadows, the box and an outline are frames of up to four quads, and the box can have a middle.
    const std::size_t quads = ((static_cast<std::size_t>(style.shadows.size()) + 2) * frameSides) + 1;
    return m_content->vertices.size() + (quads * cornersPerQuad) <= mostCorners;
}

void BoxNode::add(const ComputedStyle &style, const QRectF &box, double pixelRatio)
{
    Vertices &vertices = m_content->vertices;
    Indices &indices = m_content->indices;
    const Corners<Radius> radii = resolvedRadii(style.radius, box.size());
    const QRectF inside = insideOf(style, box, radii);
    const QColor background = backgroundOf(style);
    const bool hidesShadows = background.alphaF() == 1;
    // The first shadow in the list lies on top.
    for (qsizetype i = style.shadows.size() - 1; i >= 0; --i) {
        if (!style.shadows.at(i).isInset) {
            addFrame(shadowQuad(style.shadows.at(i), box, radii), hidesShadows ? inside : QRectF(), vertices, indices);
        }
    }
    if (hasOutline(style)) {
        const double offset = onPixels(style.outlineOffset, pixelRatio) - edgeRoom;
        addFrame(outlineQuad(style, box, radii, pixelRatio),
                 radii == Corners<Radius>{} ? box.adjusted(-offset, -offset, offset, offset) : QRectF(), vertices,
                 indices);
    }
    if (background.alpha() > 0 || widestOf(style.borderWidth) > 0) {
        Quad quad = boxQuad(style, box, radii, pixelRatio);
        addFrame(quad, inside, vertices, indices);
        if (!inside.isEmpty() && background.alpha() > 0) {
            // How box.frag knows that there is nothing but the background colour.
            quad.values.widths = {plainMark, 0, 0, 0};
            addArea(quad, inside, vertices, indices);
        }
    }
    // Inset shadows lie on the background, within the border.
    PaddingBox padding = paddingBoxOf(style, box.size(), pixelRatio);
    padding.rect.translate(box.topLeft());
    for (qsizetype i = style.shadows.size() - 1; i >= 0; --i) {
        if (style.shadows.at(i).isInset) {
            addFrame(insetQuad(style.shadows.at(i), padding), {}, vertices, indices);
        }
    }
}

void BoxNode::finish()
{
    const auto vertexCount = static_cast<int>(m_content->vertices.size());
    if (geometry()->vertexCount() != vertexCount) {
        geometry()->allocate(vertexCount, static_cast<int>(m_content->indices.size()));
    }
    std::ranges::copy(m_content->vertices, static_cast<Vertex *>(geometry()->vertexData()));
    std::ranges::copy(m_content->indices, geometry()->indexDataAsUShort());
    geometry()->markVertexDataDirty();
    geometry()->markIndexDataDirty();
    markDirty(DirtyGeometry);
}

} // namespace ao::ui
