#include "ui/boxmesh.h"

#include <QRectF>
#include <QRgb>

#include <algorithm>
#include <array>
#include <cmath>
#include <functional>
#include <numbers>

namespace ao::ui {

namespace {

constexpr int pointsPerCorner = 9;
constexpr int cornerCount = 4;
constexpr std::size_t pointsPerOutline = std::size_t{pointsPerCorner} * cornerCount;
// Edges fade over one pixel, half inside and half outside.
constexpr double halfFade = 0.5;
constexpr int shadowSteps = 12;
constexpr int gradientRings = 16;

using Radii = Corners<double>;
using Outline = std::vector<QPointF>;
using ColorOf = std::function<QColor(std::size_t index, QPointF point)>;

QRectF grown(const QRectF &rect, double amount)
{
    return rect.adjusted(-amount, -amount, amount, amount);
}

// Sharp corners stay sharp.
Radii grown(const Radii &radii, double amount)
{
    const auto grow = [amount](double radius) { return radius > 0 ? std::max(0.0, radius + amount) : 0; };
    return {.topLeft = grow(radii.topLeft),
            .topRight = grow(radii.topRight),
            .bottomRight = grow(radii.bottomRight),
            .bottomLeft = grow(radii.bottomLeft)};
}

Radii resolvedRadii(const Corners<Length> &radius, QSizeF size)
{
    const double shorter = std::min(size.width(), size.height());
    const auto resolve
        = [shorter](const Length &length) { return std::min(length.resolveOrZero(shorter), shorter / 2); };
    return {.topLeft = resolve(radius.topLeft),
            .topRight = resolve(radius.topRight),
            .bottomRight = resolve(radius.bottomRight),
            .bottomLeft = resolve(radius.bottomLeft)};
}

// The outline of a rounded rectangle, clockwise from the left end of the top left corner.
Outline roundedOutline(const QRectF &rect, const Radii &radii)
{
    struct Corner
    {
        QPointF point;
        QPointF inward;
        double radius = 0;
        double startAngle = 0;
    };
    constexpr double quarterTurn = std::numbers::pi / 2;
    const std::array<Corner, cornerCount> corners{{
        {.point = rect.topLeft(), .inward = {1, 1}, .radius = radii.topLeft, .startAngle = -2 * quarterTurn},
        {.point = rect.topRight(), .inward = {-1, 1}, .radius = radii.topRight, .startAngle = -quarterTurn},
        {.point = rect.bottomRight(), .inward = {-1, -1}, .radius = radii.bottomRight, .startAngle = 0},
        {.point = rect.bottomLeft(), .inward = {1, -1}, .radius = radii.bottomLeft, .startAngle = quarterTurn},
    }};

    Outline outline;
    outline.reserve(pointsPerOutline);
    for (const Corner &corner : corners) {
        const QPointF center = corner.point + (corner.inward * corner.radius);
        for (int i = 0; i < pointsPerCorner; ++i) {
            const double angle = corner.startAngle + (quarterTurn * i / (pointsPerCorner - 1));
            outline.push_back(center + (QPointF(std::cos(angle), std::sin(angle)) * corner.radius));
        }
    }
    return outline;
}

QColor faded(QColor color, double share)
{
    color.setAlphaF(static_cast<float>(color.alphaF() * share));
    return color;
}

ColorOf solid(const QColor &color)
{
    return [color](std::size_t, QPointF) { return color; };
}

class MeshBuilder
{
public:
    [[nodiscard]] Mesh take() { return std::move(m_mesh); }

    // Fills the outline from its middle.
    void fill(const Outline &outline, const ColorOf &colorOf)
    {
        QPointF middle;
        for (const QPointF &point : outline) {
            middle += point / static_cast<double>(outline.size());
        }
        const quint16 center = add(middle, colorOf(0, middle));
        const quint16 first = addOutline(outline, colorOf);
        for (std::size_t i = 0; i < outline.size(); ++i) {
            addTriangle(center, at(first, i), at(first, (i + 1) % outline.size()));
        }
    }

    // Fills the space between two outlines.
    void band(const Outline &inner, const ColorOf &innerColor, const Outline &outer, const ColorOf &outerColor)
    {
        const quint16 innerFirst = addOutline(inner, innerColor);
        const quint16 outerFirst = addOutline(outer, outerColor);
        for (std::size_t i = 0; i < inner.size(); ++i) {
            const std::size_t next = (i + 1) % inner.size();
            addTriangle(at(innerFirst, i), at(outerFirst, i), at(outerFirst, next));
            addTriangle(at(innerFirst, i), at(outerFirst, next), at(innerFirst, next));
        }
    }

private:
    static quint16 at(quint16 first, std::size_t index) { return static_cast<quint16>(first + index); }

    quint16 addOutline(const Outline &outline, const ColorOf &colorOf)
    {
        const auto first = static_cast<quint16>(m_mesh.vertices.size());
        for (std::size_t i = 0; i < outline.size(); ++i) {
            add(outline.at(i), colorOf(i, outline.at(i)));
        }
        return first;
    }

    quint16 add(QPointF point, const QColor &color)
    {
        // The scene graph wants colours already multiplied with their alpha.
        const QRgb premultiplied = qPremultiply(color.rgba());
        QSGGeometry::ColoredPoint2D vertex{};
        vertex.set(static_cast<float>(point.x()), static_cast<float>(point.y()),
                   static_cast<uchar>(qRed(premultiplied)), static_cast<uchar>(qGreen(premultiplied)),
                   static_cast<uchar>(qBlue(premultiplied)), static_cast<uchar>(qAlpha(premultiplied)));
        m_mesh.vertices.push_back(vertex);
        return static_cast<quint16>(m_mesh.vertices.size() - 1);
    }

    void addTriangle(quint16 a, quint16 b, quint16 c) { m_mesh.indices.insert(m_mesh.indices.end(), {a, b, c}); }

    Mesh m_mesh;
};

// How dark a blurred edge is at a distance from it, in blur radii: 1 deep inside, 0 far outside.
double blurredEdge(double distance)
{
    // The blur radius is two standard deviations of the Gaussian that CSS blurs with.
    return std::erfc(distance * std::numbers::sqrt2) / 2;
}

void addShadow(MeshBuilder &mesh, const Shadow &shadow, const QRectF &box, const Radii &radii)
{
    const QRectF rect = grown(box.translated(shadow.offset), shadow.spread);
    const double reach = std::max(shadow.blur, halfFade);
    const double inward = std::min(reach, std::min(rect.width(), rect.height()) / 2);

    Outline previous;
    ColorOf previousColor;
    for (int step = 0; step <= shadowSteps; ++step) {
        const double distance = between(-inward, reach, static_cast<double>(step) / shadowSteps);
        // A blurred corner is rounder than the box it belongs to.
        const double roundness = distance + (reach / 2);
        const auto round = [roundness](double radius) { return std::max(0.0, radius + roundness); };
        const Radii shadowRadii{.topLeft = round(radii.topLeft),
                                .topRight = round(radii.topRight),
                                .bottomRight = round(radii.bottomRight),
                                .bottomLeft = round(radii.bottomLeft)};
        const Outline outline = roundedOutline(grown(rect, distance), shadowRadii);
        const double strength = step == shadowSteps ? 0 : blurredEdge(distance / reach);
        const ColorOf color = solid(faded(shadow.color, strength));
        if (step == 0) {
            mesh.fill(outline, color);
        } else {
            mesh.band(previous, previousColor, outline, color);
        }
        previous = outline;
        previousColor = color;
    }
}

void addBackground(MeshBuilder &mesh, const QColor &background, const QRectF &rect, const Radii &radii)
{
    const ColorOf color = solid(background);
    if (radii == Radii{}) {
        mesh.fill(roundedOutline(rect, radii), color);
        return;
    }
    const Outline inner = roundedOutline(grown(rect, -halfFade), grown(radii, -halfFade));
    const Outline outer = roundedOutline(grown(rect, halfFade), grown(radii, halfFade));
    mesh.fill(inner, color);
    mesh.band(inner, color, outer, solid(faded(background, 0)));
}

// The part of the outline where the distance to a line is not negative.
Outline cut(const Outline &outline, const std::function<double(QPointF)> &distanceTo)
{
    Outline result;
    for (std::size_t i = 0; i < outline.size(); ++i) {
        const QPointF &point = outline.at(i);
        const QPointF &next = outline.at((i + 1) % outline.size());
        const double here = distanceTo(point);
        const double there = distanceTo(next);
        if (here >= 0) {
            result.push_back(point);
        }
        if ((here < 0) != (there < 0)) {
            result.push_back(between(point, next, here / (here - there)));
        }
    }
    return result;
}

// One piece between each two colours, because a triangle can only blend evenly from corner to corner.
void addLinearGradient(MeshBuilder &mesh, const Gradient &gradient, const Outline &outline,
                       const std::function<double(QPointF)> &positionOf)
{
    const QList<Gradient::Stop> &stops = gradient.stops;
    for (qsizetype i = 0; i <= stops.size(); ++i) {
        const bool isFirst = i == 0;
        const bool isLast = i == stops.size();
        Outline piece = outline;
        if (!isFirst) {
            const double start = stops.at(i - 1).position;
            piece = cut(piece, [&positionOf, start](QPointF point) { return positionOf(point) - start; });
        }
        if (!isLast) {
            const double end = stops.at(i).position;
            piece = cut(piece, [&positionOf, end](QPointF point) { return end - positionOf(point); });
        }
        if (piece.empty()) {
            continue;
        }
        const QColor before = stops.at(isFirst ? 0 : i - 1).color;
        const QColor after = stops.at(isLast ? i - 1 : i).color;
        mesh.fill(piece, [&](std::size_t, QPointF point) {
            if (isFirst || isLast) {
                return before;
            }
            const double start = stops.at(i - 1).position;
            const double length = stops.at(i).position - start;
            return between(before, after, length > 0 ? (positionOf(point) - start) / length : 1);
        });
    }
}

// Rings of triangles, so that the colours between the middle and the edge follow the gradient.
void addRadialGradient(MeshBuilder &mesh, const Outline &outline, QPointF center, const ColorOf &color)
{
    const auto ring = [&outline, center](int index) {
        Outline scaled = outline;
        for (QPointF &point : scaled) {
            point = between(center, point, static_cast<double>(index) / gradientRings);
        }
        return scaled;
    };
    mesh.fill(ring(1), color);
    for (int index = 1; index < gradientRings; ++index) {
        mesh.band(ring(index), color, ring(index + 1), color);
    }
}

void addGradient(MeshBuilder &mesh, const Gradient &gradient, const QRectF &rect, const Radii &radii)
{
    const auto positionOf
        = [&gradient, &rect](QPointF point) { return gradient.positionAt(point - rect.topLeft(), rect.size()); };
    const ColorOf color
        = [&gradient, &positionOf](std::size_t, QPointF point) { return gradient.colorAt(positionOf(point)); };
    const bool isRounded = radii != Radii{};
    const double fade = isRounded ? halfFade : 0;
    const Outline outline = roundedOutline(grown(rect, -fade), grown(radii, -fade));
    if (gradient.isRadial) {
        addRadialGradient(mesh, outline, rect.center(), color);
    } else {
        addLinearGradient(mesh, gradient, outline, positionOf);
    }
    if (isRounded) {
        const ColorOf clear = [&color](std::size_t index, QPointF point) { return faded(color(index, point), 0); };
        mesh.band(outline, color, roundedOutline(grown(rect, fade), grown(radii, fade)), clear);
    }
}

void addBorder(MeshBuilder &mesh, const ComputedStyle &style, const QRectF &rect, const Radii &radii, double overlap)
{
    const Sides<double> &width = style.borderWidth;
    // The background covers the inner edge of the border, which hides the seam between them.
    const auto inset = [overlap](double side) { return side > 0 ? side + overlap : 0; };
    const QRectF innerRect
        = rect.adjusted(inset(width.left), inset(width.top), -inset(width.right), -inset(width.bottom));
    const double widest = std::max({width.top, width.right, width.bottom, width.left});
    const Outline inner = roundedOutline(innerRect, grown(radii, -widest));
    const Outline outer = roundedOutline(rect, radii);

    // In the order of the corners' first points; each corner is split in its middle between its two sides.
    const std::array<QColor, cornerCount> colors{style.borderColor.left, style.borderColor.top, style.borderColor.right,
                                                 style.borderColor.bottom};
    const ColorOf color = [&colors](std::size_t index, QPointF) {
        return colors.at((index + (pointsPerCorner / 2)) / pointsPerCorner % cornerCount);
    };
    const ColorOf clear = [&color](std::size_t index, QPointF point) { return faded(color(index, point), 0); };
    mesh.band(inner, color, outer, color);
    if (radii != Radii{}) {
        mesh.band(outer, color, roundedOutline(grown(rect, halfFade), grown(radii, halfFade)), clear);
    }
}

} // namespace

Mesh makeBoxMesh(const ComputedStyle &style, QSizeF size)
{
    MeshBuilder mesh;
    const QRectF rect({0, 0}, size);
    const Radii radii = resolvedRadii(style.radius, size);
    // The first shadow in the list lies on top.
    for (qsizetype i = style.shadows.size() - 1; i >= 0; --i) {
        addShadow(mesh, style.shadows.at(i), rect, radii);
    }

    const Sides<double> &border = style.borderWidth;
    const double widest = std::max({border.top, border.right, border.bottom, border.left});
    const bool hasBackground = style.background.alpha() > 0;
    if (widest > 0) {
        addBorder(mesh, style, rect, radii, hasBackground ? 1 : 0);
    }
    const QRectF inside = rect.adjusted(border.left, border.top, -border.right, -border.bottom);
    const Radii insideRadii = grown(radii, -widest);
    if (hasBackground) {
        addBackground(mesh, style.background, inside, insideRadii);
    }
    for (qsizetype i = style.backgroundImages.size() - 1; i >= 0; --i) {
        addGradient(mesh, style.backgroundImages.at(i), inside, insideRadii);
    }
    return mesh.take();
}

} // namespace ao::ui
