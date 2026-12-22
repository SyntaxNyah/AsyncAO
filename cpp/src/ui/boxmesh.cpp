#include "ui/boxmesh.h"

#include <QRectF>
#include <QRgb>

#include <algorithm>
#include <array>
#include <cmath>
#include <concepts>
#include <numbers>

namespace ao::ui {

namespace {

constexpr int pointsPerCorner = 9;
constexpr int cornerCount = 4;
constexpr std::size_t pointsPerOutline = std::size_t{pointsPerCorner} * cornerCount;
// Edges fade over one pixel, half inside and half outside.
constexpr double halfFade = 0.5;
constexpr int shadowSteps = 12;

using Radii = Corners<double>;
using Outline = std::vector<QPointF>;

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

// The same colour for every point of an outline.
auto solid(const QColor &color)
{
    return [color](std::size_t) { return color; };
}

// Gives the colour for a point of an outline by its index.
template<typename Function>
concept ColorOf = std::regular_invocable<Function, std::size_t>
    && std::convertible_to<std::invoke_result_t<Function, std::size_t>, QColor>;

class MeshBuilder
{
public:
    [[nodiscard]] Mesh take() { return std::move(m_mesh); }

    // Fills the outline from its middle.
    void fill(const Outline &outline, const QColor &color)
    {
        QPointF middle;
        for (const QPointF &point : outline) {
            middle += point / static_cast<double>(outline.size());
        }
        const quint16 center = add(middle, color);
        const quint16 first = addOutline(outline, solid(color));
        for (std::size_t i = 0; i < outline.size(); ++i) {
            addTriangle(center, at(first, i), at(first, (i + 1) % outline.size()));
        }
    }

    // Fills the space between two outlines.
    void band(const Outline &inner, const ColorOf auto &innerColor, const Outline &outer,
              const ColorOf auto &outerColor)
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

    quint16 addOutline(const Outline &outline, const ColorOf auto &colorOf)
    {
        const auto first = static_cast<quint16>(m_mesh.vertices.size());
        for (std::size_t i = 0; i < outline.size(); ++i) {
            add(outline.at(i), colorOf(i));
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
    QColor previousColor;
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
        const QColor color = faded(shadow.color, strength);
        if (step == 0) {
            mesh.fill(outline, color);
        } else {
            mesh.band(previous, solid(previousColor), outline, solid(color));
        }
        previous = outline;
        previousColor = color;
    }
}

void addBackground(MeshBuilder &mesh, const QColor &background, const QRectF &rect, const Radii &radii)
{
    if (radii == Radii{}) {
        mesh.fill(roundedOutline(rect, radii), background);
        return;
    }
    const Outline inner = roundedOutline(grown(rect, -halfFade), grown(radii, -halfFade));
    const Outline outer = roundedOutline(grown(rect, halfFade), grown(radii, halfFade));
    mesh.fill(inner, background);
    mesh.band(inner, solid(background), outer, solid(faded(background, 0)));
}

void addBorder(MeshBuilder &mesh, const ComputedStyle &style, const QRectF &rect, const Radii &radii)
{
    const Sides<double> &width = style.borderWidth;
    const double widest = std::max({width.top, width.right, width.bottom, width.left});
    // Straight edges lie on whole pixels; only round ones need fading.
    const double fade = radii == Radii{} ? 0 : halfFade;
    const auto innerOutline = [&width, &rect, &radii, widest](double inset) {
        const auto moved = [inset](double side) { return side > 0 ? side + inset : 0; };
        const QRectF inner
            = rect.adjusted(moved(width.left), moved(width.top), -moved(width.right), -moved(width.bottom));
        return roundedOutline(inner, grown(radii, -(widest + inset)));
    };

    // In the order of the corners' first points; each corner is split in its middle between its two sides.
    const std::array<QColor, cornerCount> colors{style.borderColor.left, style.borderColor.top, style.borderColor.right,
                                                 style.borderColor.bottom};
    const auto color = [&colors](std::size_t index) {
        return colors.at((index + (pointsPerCorner / 2)) / pointsPerCorner % cornerCount);
    };
    const auto clear = [&color](std::size_t index) { return faded(color(index), 0); };
    const Outline inner = innerOutline(-fade);
    const Outline outer = roundedOutline(grown(rect, -fade), grown(radii, -fade));
    mesh.band(inner, color, outer, color);
    if (fade > 0) {
        mesh.band(innerOutline(fade), clear, inner, color);
        mesh.band(outer, color, roundedOutline(grown(rect, fade), grown(radii, fade)), clear);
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
    const double widest = std::max({border.top, border.right, border.bottom, border.left});
    return {.rect = QRectF({0, 0}, size).adjusted(border.left, border.top, -border.right, -border.bottom),
            .radii = grown(resolvedRadii(style.radius, size), -widest)};
}

Mesh makeBoxMesh(const ComputedStyle &style, QSizeF size)
{
    MeshBuilder mesh;
    const QRectF rect({0, 0}, size);
    const Radii radii = resolvedRadii(style.radius, size);
    // The first shadow in the list lies on top.
    for (qsizetype i = style.shadows.size() - 1; i >= 0; --i) {
        addShadow(mesh, style.shadows.at(i), rect, radii);
    }

    if (style.background.alpha() > 0) {
        addBackground(mesh, style.background, rect, radii);
    }
    const Sides<double> &border = style.borderWidth;
    if (border.top > 0 || border.right > 0 || border.bottom > 0 || border.left > 0) {
        addBorder(mesh, style, rect, radii);
    }
    return mesh.take();
}

} // namespace ao::ui
