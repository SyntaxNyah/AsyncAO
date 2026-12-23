#include "ui/tiling.h"

#include "ui/boxnode.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

namespace {

// The part of one direction that a layer covers.
struct Axis
{
    double start = 0;
    double tile = 0;
    double gap = 0;
    bool repeats = false;
};

bool isUsable(double size)
{
    return std::isfinite(size) && size > 0;
}

QSizeF coverOrContain(const BackgroundSize &size, QSizeF area, QSizeF picture)
{
    const double widthScale = area.width() / picture.width();
    const double heightScale = area.height() / picture.height();
    const double scale = size.kind == BackgroundSize::Kind::Cover ? std::max(widthScale, heightScale)
                                                                  : std::min(widthScale, heightScale);
    return picture * scale;
}

// Auto keeps the picture's proportions; without a picture, the area decides.
QSizeF sizeOf(const BackgroundSize &size, QSizeF area, std::optional<QSizeF> picture)
{
    if (size.kind != BackgroundSize::Kind::Lengths) {
        return picture ? coverOrContain(size, area, *picture) : area;
    }
    const auto width = size.width.resolve(area.width());
    const auto height = size.height.resolve(area.height());
    if (width && height) {
        return {*width, *height};
    }
    if (!width && !height) {
        return picture.value_or(area);
    }
    if (!picture) {
        return {width.value_or(area.width()), height.value_or(area.height())};
    }
    return width ? QSizeF(*width, *width * picture->height() / picture->width())
                 : QSizeF(*height * picture->width() / picture->height(), *height);
}

// A tile that is repeated and rounded makes the other direction follow when that one is auto.
QSizeF roundedSize(const BackgroundLayer &layer, QSizeF tile, QSizeF area)
{
    const auto fits = [](double whole, double part) { return whole / std::max(1.0, std::round(whole / part)); };
    const bool followsWidth = layer.size.kind == BackgroundSize::Kind::Lengths && layer.size.height.isAuto
        && layer.repeat.y != Repeat::Round;
    const bool followsHeight = layer.size.kind == BackgroundSize::Kind::Lengths && layer.size.width.isAuto
        && layer.repeat.x != Repeat::Round;
    QSizeF rounded = tile;
    if (layer.repeat.x == Repeat::Round) {
        rounded.setWidth(fits(area.width(), tile.width()));
        if (followsWidth) {
            rounded.setHeight(tile.height() * rounded.width() / tile.width());
        }
    }
    if (layer.repeat.y == Repeat::Round) {
        rounded.setHeight(fits(area.height(), tile.height()));
        if (followsHeight) {
            rounded.setWidth(tile.width() * rounded.height() / tile.height());
        }
    }
    return rounded;
}

Axis axisOf(const Length &position, Repeat mode, double areaStart, double areaLength, double tile)
{
    const double free = areaLength - tile;
    if (mode == Repeat::Space) {
        const double count = std::floor(areaLength / tile);
        constexpr double fewestToSpace = 2;
        if (count >= fewestToSpace) {
            return {
                .start = areaStart, .tile = tile, .gap = (areaLength - (count * tile)) / (count - 1), .repeats = true};
        }
    }
    const bool repeats = mode == Repeat::Repeat || mode == Repeat::Round;
    return {.start = areaStart + position.resolveOrZero(free), .tile = tile, .gap = 0, .repeats = repeats};
}

double snapped(double value, double pixelRatio)
{
    return std::round(value * pixelRatio) / pixelRatio;
}

Axis snappedAxis(Axis axis, double pixelRatio)
{
    axis.start = snapped(axis.start, pixelRatio);
    axis.tile = std::max(snapped(axis.tile, pixelRatio), 1 / pixelRatio);
    axis.gap = snapped(axis.gap, pixelRatio);
    return axis;
}

// A direction in which a tile reaches over everything that is drawn has no use for repeating.
Axis withoutNeededRepeat(Axis axis, double clipStart, double clipEnd)
{
    if (axis.start <= clipStart && axis.start + axis.tile >= clipEnd) {
        axis.repeats = false;
    }
    return axis;
}

// Where the tiles are seen in this direction.
std::pair<double, double> reachOf(const Axis &axis, double clipStart, double clipEnd)
{
    if (axis.repeats) {
        return {clipStart, clipEnd};
    }
    return {std::max(clipStart, axis.start), std::min(clipEnd, axis.start + axis.tile)};
}

struct Place
{
    QRectF rect;
    Corners<double> radii{};
};

Place placeOf(BackgroundBox which, const Box &box)
{
    const QSizeF size = box.rect.size();
    const PaddingBox padding = paddingBoxOf(box.style, size);
    switch (which) {
    case BackgroundBox::BorderBox:
        return {.rect = QRectF({0, 0}, size), .radii = resolvedRadii(box.style.radius, size)};
    case BackgroundBox::PaddingBox:
        return {.rect = padding.rect, .radii = padding.radii};
    case BackgroundBox::ContentBox:
        break;
    }
    const QRectF content = contentAreaOf(box);
    const auto shrunk
        = [](double radius, double first, double second) { return std::max(0.0, radius - std::max(first, second)); };
    const QRectF &outer = padding.rect;
    const double left = content.left() - outer.left();
    const double top = content.top() - outer.top();
    const double right = outer.right() - content.right();
    const double bottom = outer.bottom() - content.bottom();
    return {.rect = content,
            .radii = {.topLeft = shrunk(padding.radii.topLeft, left, top),
                      .topRight = shrunk(padding.radii.topRight, right, top),
                      .bottomRight = shrunk(padding.radii.bottomRight, right, bottom),
                      .bottomLeft = shrunk(padding.radii.bottomLeft, left, bottom)}};
}

template<typename Value> Value cycled(const QList<Value> &values, qsizetype index, const Value &initial)
{
    return values.isEmpty() ? initial : values.at(index % values.size());
}

} // namespace

QList<BackgroundLayer> backgroundLayersOf(const ComputedStyle &style)
{
    static const BackgroundSize size;
    static const BackgroundPosition position;
    static const BackgroundRepeat repeat;
    QList<BackgroundLayer> layers;
    for (qsizetype i = 0; i < style.backgroundImages.size(); ++i) {
        layers.append({.image = &style.backgroundImages.at(i),
                       .size = cycled(style.backgroundSizes, i, size),
                       .position = cycled(style.backgroundPositions, i, position),
                       .repeat = cycled(style.backgroundRepeats, i, repeat),
                       .origin = cycled(style.backgroundOrigins, i, BackgroundBox::PaddingBox),
                       .clip = cycled(style.backgroundClips, i, BackgroundBox::BorderBox)});
    }
    return layers;
}

BackgroundAreas backgroundAreasOf(const Box &box, const BackgroundLayer &layer)
{
    // Borders hide what lies under them, so only their picture is not worth drawing there.
    const bool isOverBorder = layer.clip == BackgroundBox::BorderBox && box.style.borderWidth != Sides<double>{};
    const Place clip = placeOf(isOverBorder ? BackgroundBox::PaddingBox : layer.clip, box);
    return {.origin = placeOf(layer.origin, box).rect, .clip = clip.rect, .clipRadii = clip.radii};
}

std::optional<Tiling> placeTiles(const BackgroundLayer &layer, const BackgroundAreas &areas,
                                 std::optional<QSizeF> pictureSize, double pixelRatio)
{
    const QRectF &origin = areas.origin;
    const QRectF &clip = areas.clip;
    if (clip.isEmpty() || (pictureSize && (!isUsable(pictureSize->width()) || !isUsable(pictureSize->height())))) {
        return std::nullopt;
    }
    QSizeF tile = sizeOf(layer.size, origin.size(), pictureSize);
    if (!isUsable(tile.width()) || !isUsable(tile.height())) {
        return std::nullopt;
    }
    tile = roundedSize(layer, tile, origin.size());
    Axis x = axisOf(layer.position.x, layer.repeat.x, origin.left(), origin.width(), tile.width());
    Axis y = axisOf(layer.position.y, layer.repeat.y, origin.top(), origin.height(), tile.height());
    if (pictureSize) {
        x = snappedAxis(x, pixelRatio);
        y = snappedAxis(y, pixelRatio);
    }
    x = withoutNeededRepeat(x, clip.left(), clip.right());
    y = withoutNeededRepeat(y, clip.top(), clip.bottom());

    const auto [left, right] = reachOf(x, clip.left(), clip.right());
    const auto [top, bottom] = reachOf(y, clip.top(), clip.bottom());
    if (!(right > left && bottom > top)) {
        return std::nullopt;
    }
    return Tiling{.area = QRectF(QPointF(left, top), QPointF(right, bottom)),
                  .origin = {x.start, y.start},
                  .tile = {x.tile, y.tile},
                  .gap = {x.gap, y.gap},
                  .repeatsX = x.repeats,
                  .repeatsY = y.repeats};
}

} // namespace ao::ui
