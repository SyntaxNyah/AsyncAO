// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/effectlayer.h"

#include "ui/boxshape.h"
#include "ui/colortransform.h"
#include "ui/tiling.h"

// Qt has no public way to draw an item into a texture from C++; this class behind ShaderEffectSource is stable.
#include <QQuickWindow>
#include <QtQuick/private/qquickshadereffectsource_p.h>

#include <algorithm>
#include <cmath>
#include <iterator>
#include <numbers>

namespace ao::ui {

namespace {

// How far a blur reaches, in standard deviations.
constexpr double blurReach = 3;

double reachOf(const Shadow &shadow, double blurFactor)
{
    const double farthest = std::max(std::abs(shadow.offset.x()), std::abs(shadow.offset.y()));
    return farthest + shadow.spread + (shadow.blur * blurFactor);
}

double reachOf(const Filter &filter)
{
    double reach = 0;
    for (const FilterStep &step : filter) {
        if (step.kind == FilterStep::Kind::Blur) {
            reach += step.amount * blurReach;
        } else if (step.kind == FilterStep::Kind::DropShadow) {
            reach += reachOf(step.shadow, blurReach);
        }
    }
    return reach;
}

// The size for a picture that would need too much memory, and none for all others, which get their own. A shadow that
// lies far away makes a small element this large.
QSize limitedSize(const QSizeF &size)
{
    constexpr double mostPixels = 1 << 24;
    // What graphics cards can do.
    constexpr double longestSide = 1 << 14;
    const double scale = std::min({1.0, std::sqrt(mostPixels / size.width() / size.height()),
                                   longestSide / std::max(size.width(), size.height())});
    return scale < 1 ? (size * scale).toSize().expandedTo({1, 1}) : QSize(0, 0);
}

// Everything the element draws, with room for its shadows and filters.
QRectF drawnArea(const Box &box, const QQuickItem &element)
{
    QRectF area({0, 0}, box.rect.size());
    if (!box.cutsOff) {
        // childrenRect() is not const, though it only reads.
        area |= const_cast<QQuickItem &>(element).childrenRect(); // NOLINT(cppcoreguidelines-pro-type-const-cast)
    }
    area |= borderImageAreaOf(box.style, box.rect.size());
    const double reach = EffectLayer::reachOf(box.style);
    // Whole pixels keep the picture as sharp as the element itself.
    return area.adjusted(-reach, -reach, reach, reach).toAlignedRect();
}

// Everything that says where the layers of a background go, and nothing that is drawn itself.
void copyShape(const Box &from, Box &to)
{
    to.rect = QRectF({0, 0}, from.rect.size());
    to.parent = from.parent;
    to.style = ComputedStyle();
    to.style.padding = from.style.padding;
    to.style.borderWidth = from.style.borderWidth;
    to.style.borderColor
        = {.top = Qt::transparent, .right = Qt::transparent, .bottom = Qt::transparent, .left = Qt::transparent};
    to.style.radius = from.style.radius;
    to.style.smoothsPictures = from.style.smoothsPictures;
}

struct ResolvedClip
{
    int pointCount = 0;
    QVector4D shape;
    double radius = 0;
    std::vector<QPointF> points;
};

ResolvedClip resolveClip(const ClipShape &clip, QSizeF size)
{
    ResolvedClip result;
    const auto across = [&clip, size](qsizetype i) { return clip.lengths.at(i).resolveOrZero(size.width()); };
    const auto down = [&clip, size](qsizetype i) { return clip.lengths.at(i).resolveOrZero(size.height()); };
    switch (clip.kind) {
    case ClipShape::Kind::None:
        break;
    case ClipShape::Kind::Ellipse: {
        constexpr qsizetype centerY = 3;
        const QPointF center(across(2), down(centerY));
        const double closestX = std::min(center.x(), size.width() - center.x());
        const double closestY = std::min(center.y(), size.height() - center.y());
        const Length &first = clip.lengths.at(0);
        double radiusX = first.resolve(size.width()).value_or(closestX);
        double radiusY = clip.lengths.at(1).resolve(size.height()).value_or(closestY);
        if (clip.isCircle) {
            // A circle's percentage counts from the box's diagonal, made comparable to a side.
            const double diagonal = std::hypot(size.width(), size.height()) / std::numbers::sqrt2;
            radiusX = first.resolve(diagonal).value_or(std::min(closestX, closestY));
            radiusY = radiusX;
        }
        result.shape = toVector(center.x(), center.y(), radiusX, radiusY);
        break;
    }
    case ClipShape::Kind::Inset: {
        constexpr qsizetype leftInset = 3;
        result.shape = toVector(across(leftInset), down(0), size.width() - across(1), size.height() - down(2));
        result.radius = clip.radius.resolveOrZero(size.width());
        break;
    }
    case ClipShape::Kind::Polygon:
        for (qsizetype i = 0; i + 1 < clip.lengths.size(); i += 2) {
            result.points.emplace_back(across(i), down(i + 1));
        }
        result.pointCount = static_cast<int>(result.points.size());
        break;
    }
    return result;
}

struct Composite
{
    QRectF area;
    QSizeF boxSize;
    BlendMode blendMode = BlendMode::Normal;
    bool showsBackdrop = false;
    bool hasMask = false;
    Corners<Radius> radii{};
    ColorTransform colors;
    ClipShape clip;
};

// In the order of composite.frag.
ShaderValues valuesOf(const Composite &composite)
{
    const ResolvedClip clip = resolveClip(composite.clip, composite.boxSize);
    const Corners<Radius> &radii = composite.radii;
    const QRectF &area = composite.area;
    ShaderValues values{
        toVector(area.x(), area.y(), area.width(), area.height()),
        toVector(composite.boxSize.width(), composite.boxSize.height(), static_cast<double>(composite.blendMode),
                 composite.showsBackdrop ? 1 : 0),
        toVector(static_cast<double>(composite.clip.kind), clip.pointCount, composite.hasMask ? 1 : 0, 0),
        acrossOf(radii),
    };
    std::ranges::copy(composite.colors.rows, std::back_inserter(values));
    values.push_back(composite.colors.offset);
    values.push_back(clip.shape);
    values.push_back(toVector(clip.radius, clip.radius, clip.radius, clip.radius));
    for (std::size_t i = 0; i < static_cast<std::size_t>(ClipShape::maximumPoints); i += 2) {
        const QPointF first = i < clip.points.size() ? clip.points.at(i) : QPointF();
        const QPointF second = i + 1 < clip.points.size() ? clip.points.at(i + 1) : QPointF();
        values.push_back(toVector(first.x(), first.y(), second.x(), second.y()));
    }
    values.push_back(downOf(radii));
    return values;
}

} // namespace

ShaderItem::ShaderItem(Shader shader, QQuickItem *parent) : QQuickItem(parent), m_shader(shader)
{
    setFlag(ItemHasContents);
}

void ShaderItem::show(const QRectF &area, const ShaderValues &values, const Pictures &pictures)
{
    setPosition(area.topLeft());
    setSize(area.size());
    if (m_values != values || m_pictures != pictures) {
        m_values = values;
        m_pictures = pictures;
        update();
    }
}

void ShaderItem::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    QQuickItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        update();
    }
}

QSGNode *ShaderItem::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    auto *node = static_cast<ShaderNode *>(oldNode);
    if (node == nullptr) {
        node = new ShaderNode(m_shader);
    }
    ShaderNode::Providers providers{};
    std::ranges::transform(m_pictures, providers.begin(), [](const QQuickItem *picture) {
        return picture != nullptr ? picture->textureProvider() : nullptr;
    });
    node->setRect(boundingRect());
    node->setValues(m_values);
    node->setProviders(providers);
    return node;
}

EffectLayer::EffectLayer(ElementItem &element, QQuickItem *parent) : StyledItem(parent), m_element(&element) { }

bool EffectLayer::needsBackdrop(const ComputedStyle &style)
{
    return style.blendMode != BlendMode::Normal || !style.backdropFilter.isEmpty();
}

bool EffectLayer::isNeededFor(const Box &box)
{
    const ComputedStyle &style = box.style;
    const bool fadesAsAWhole = style.opacity > 0 && style.opacity < 1 && !box.children.empty();
    return style.isIsolated || fadesAsAWhole || needsBackdrop(style) || !style.filter.isEmpty()
        || style.clipPath.kind != ClipShape::Kind::None || !style.mask.images.isEmpty() || style.clipsToText();
}

double EffectLayer::reachOf(const ComputedStyle &style)
{
    double reach = 0;
    for (const Shadow &shadow : style.shadows) {
        reach = std::max(reach, ao::ui::reachOf(shadow, 1));
    }
    return reach + std::max(ao::ui::reachOf(style.filter), ao::ui::reachOf(style.backdropFilter));
}

void EffectLayer::show(const Box &box, const std::vector<Underlay> &underlays)
{
    m_usedShaders = 0;
    m_usedCaptures = 0;
    m_usedBoxes = 0;

    const ComputedStyle &style = box.style;
    const QSizeF size = box.rect.size();
    place(box, QRectF(m_element->position(), m_element->size()));
    m_area = drawnArea(box, *m_element);
    if (m_area.isEmpty()) {
        // There is nothing to see, and the shaders divide by the size.
        removeUnused();
        return;
    }

    const QQuickItem *picture = capture(*m_element, m_area, true);
    if (style.clipsToText()) {
        picture = withLettersFilled(box, picture);
    }
    picture = applyFilter(style.filter, picture);
    const QQuickItem *backdrop = nullptr;
    if (needsBackdrop(style)) {
        backdrop = applyFilter(style.backdropFilter, captureBackdrop(underlays));
    }
    const QQuickItem *mask = style.mask.images.isEmpty() ? nullptr : captureMask(box);

    const Composite composite{.area = m_area,
                              .boxSize = size,
                              .blendMode = style.blendMode,
                              .showsBackdrop = !style.backdropFilter.isEmpty(),
                              .hasMask = mask != nullptr,
                              .radii = resolvedRadii(style.radius, size),
                              .colors = {},
                              .clip = style.clipPath};
    ShaderItem &result = nextShader(Shader::Composite, *this);
    result.show(m_area, valuesOf(composite), {picture, backdrop, mask});
    removeUnused();
}

const QQuickItem *EffectLayer::capture(QQuickItem &item, const QRectF &area, bool hidesItem)
{
    Capture &picture = nextCapture(item, area);
    picture.setHideSource(hidesItem);
    // Without a size it only provides its picture and draws nothing itself.
    picture.setParentItem(this);
    picture.setSize({0, 0});
    return &picture;
}

const QQuickItem *EffectLayer::captureBackdrop(const std::vector<Underlay> &underlays)
{
    if (m_backdrop == nullptr) {
        m_backdropRoot = new QQuickItem(this);
        m_backdrop = new QQuickItem(m_backdropRoot);
        m_upright = new MatrixTransform(m_backdrop);
    }
    // The items in it are placed around the element's origin; the capture below looks at the element's area of it.
    // Nothing is captured from an item without a size.
    m_backdropRoot->setSize(m_area.size());
    m_upright->setMatrix(matrix().inverted());
    const QRectF seen = matrix().mapRect(m_area).toAlignedRect();
    double order = 0;
    for (const Underlay &underlay : underlays) {
        if (underlay.ownBoxOnly != nullptr) {
            ElementItem &copy = nextBox(*m_backdrop);
            copy.showOwnBox(*underlay.ownBoxOnly, underlay.offset);
            copy.setZ(order);
        } else {
            Capture &copy = nextCapture(*underlay.item, seen.translated(-underlay.offset));
            copy.setHideSource(false);
            copy.setParentItem(m_backdrop);
            copy.setPosition(seen.topLeft());
            copy.setSize(seen.size());
            copy.setOpacity(underlay.opacity);
            copy.setZ(order);
        }
        ++order;
    }
    return capture(*m_backdropRoot, m_area, true);
}

QQuickItem &EffectLayer::sheet(QQuickItem *&item)
{
    if (item == nullptr) {
        item = new QQuickItem(this);
    }
    item->setSize(m_area.size());
    return *item;
}

const QQuickItem *EffectLayer::captureMask(const Box &box)
{
    copyShape(box, m_maskBox);
    m_maskBox.style.backgroundLayers = box.style.mask;
    auto &origins = m_maskBox.style.backgroundLayers.origins;
    if (origins.isEmpty()) {
        origins.append(BackgroundBox::BorderBox);
    }
    QQuickItem &mask = sheet(m_mask);
    nextBox(mask).showOwnBox(m_maskBox, -m_area.topLeft());
    return capture(mask, QRectF({0, 0}, m_area.size()), true);
}

const QQuickItem *EffectLayer::withLettersFilled(const Box &box, const QQuickItem *element)
{
    copyShape(box, m_fillingBox);
    m_fillingBox.style.background = box.style.background;
    m_fillingBox.style.backgroundLayers = box.style.backgroundLayers;
    m_fillingBox.style.backgroundLayers.clips.clear();
    const QRectF whole({0, 0}, m_area.size());
    QQuickItem &filling = sheet(m_filling);
    nextBox(filling).showOwnBox(m_fillingBox, -m_area.topLeft());
    QQuickItem &letters = sheet(m_letters);
    ElementItem &text = nextBox(letters);
    text.setPosition(-m_area.topLeft());
    text.showLetters(box);

    QQuickItem &filled = sheet(m_filled);
    ShaderItem &under = nextShader(Shader::Composite, filled);
    under.setZ(0);
    under.show(whole, valuesOf({.area = whole, .boxSize = whole.size(), .hasMask = true, .colors = {}, .clip = {}}),
               {capture(filling, whole, true), nullptr, capture(letters, whole, true)});
    ShaderItem &over = nextShader(Shader::Composite, filled);
    over.setZ(1);
    over.show(whole, valuesOf({.area = whole, .boxSize = whole.size(), .colors = {}, .clip = {}}), {element});
    return capture(filled, whole, true);
}

const QQuickItem *EffectLayer::applyFilter(const Filter &filter, const QQuickItem *picture)
{
    const QRectF whole({0, 0}, m_area.size());
    const auto finish = [this, &whole](ShaderItem &item) { return capture(item, whole, true); };

    // Functions that only change colours are joined into one pass, as far as no colour has to be cut off between them.
    ColorTransform colors;
    bool hasColors = false;
    const auto applyColors = [&] {
        if (hasColors) {
            ShaderItem &item = nextShader(Shader::Composite, *this);
            item.show(whole, valuesOf({.area = whole, .boxSize = whole.size(), .colors = colors, .clip = {}}),
                      {picture});
            picture = finish(item);
        }
        colors = {};
        hasColors = false;
    };

    for (const FilterStep &step : filter) {
        if (step.kind == FilterStep::Kind::Blur) {
            applyColors();
            picture = blur(picture, step.amount);
        } else if (step.kind == FilterStep::Kind::DropShadow) {
            applyColors();
            const Shadow &shadow = step.shadow;
            const QQuickItem *blurred = blur(picture, shadow.blur);
            const double alpha = shadow.color.alphaF();
            const ShaderValues values{
                toVector(shadow.color.redF() * alpha, shadow.color.greenF() * alpha, shadow.color.blueF() * alpha,
                         alpha),
                toVector(shadow.offset.x() / whole.width(), shadow.offset.y() / whole.height(), 0, 0)};
            ShaderItem &item = nextShader(Shader::DropShadow, *this);
            item.show(whole, values, {picture, blurred});
            picture = finish(item);
        } else {
            colors = colorTransformOf(step).after(colors);
            hasColors = true;
            if (!staysInRange(step)) {
                applyColors();
            }
        }
    }
    applyColors();
    return picture;
}

// A Gaussian blur of both directions at once is the same as one direction after the other, and much cheaper.
const QQuickItem *EffectLayer::blur(const QQuickItem *picture, double deviation)
{
    const QRectF whole({0, 0}, m_area.size());
    if (deviation <= 0) {
        return picture;
    }
    for (const QPointF direction : {QPointF(1 / whole.width(), 0), QPointF(0, 1 / whole.height())}) {
        ShaderItem &item = nextShader(Shader::Blur, *this);
        item.show(whole, {toVector(direction.x(), direction.y(), deviation, 0)}, {picture});
        picture = capture(item, whole, true);
    }
    return picture;
}

ShaderItem &EffectLayer::nextShader(Shader shader, QQuickItem &parent)
{
    if (m_usedShaders == m_shaders.size()) {
        m_shaders.push_back(new ShaderItem(shader, this));
    }
    auto *&item = m_shaders.at(m_usedShaders);
    if (item->shader() != shader) {
        delete item;
        item = new ShaderItem(shader, this);
    }
    ++m_usedShaders;
    item->setParentItem(&parent);
    return *item;
}

EffectLayer::Capture &EffectLayer::nextCapture(QQuickItem &item, const QRectF &area)
{
    if (m_usedCaptures == m_captures.size()) {
        m_captures.push_back(new Capture(this));
    }
    Capture &picture = *m_captures.at(m_usedCaptures++);
    picture.setSourceItem(&item);
    picture.setSourceRect(area);
    picture.setTextureSize(
        limitedSize(area.size() * (window() != nullptr ? window()->effectiveDevicePixelRatio() : 1)));
    return picture;
}

ElementItem &EffectLayer::nextBox(QQuickItem &parent)
{
    if (m_usedBoxes == m_boxes.size()) {
        m_boxes.push_back(new ElementItem(this));
    }
    ElementItem &box = *m_boxes.at(m_usedBoxes++);
    box.setParentItem(&parent);
    box.setPictures(m_element->pictures());
    return box;
}

void EffectLayer::removeUnused()
{
    const auto shrink = [](auto &items, std::size_t used) {
        for (std::size_t i = used; i < items.size(); ++i) {
            delete items.at(i);
        }
        items.resize(used);
    };
    // Captures go first, so that none is left looking at an item that is gone.
    shrink(m_captures, m_usedCaptures);
    shrink(m_shaders, m_usedShaders);
    shrink(m_boxes, m_usedBoxes);
}

} // namespace ao::ui

#include "moc_effectlayer.cpp"
