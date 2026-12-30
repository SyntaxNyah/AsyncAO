// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/tiling.h"

#include "ui/boxshape.h"

#include <algorithm>
#include <array>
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

Axis snappedAxis(Axis axis, double pixelRatio)
{
    axis.start = onPixels(axis.start, pixelRatio);
    axis.tile = std::max(onPixels(axis.tile, pixelRatio), 1 / pixelRatio);
    axis.gap = onPixels(axis.gap, pixelRatio);
    return axis;
}

// The same tiles, counted from one beside the area: graphics cards count with few digits.
Axis startingNear(Axis axis, double from)
{
    if (axis.repeats) {
        const double period = axis.tile + axis.gap;
        const double start = axis.start + (std::floor((from - axis.start) / period) * period);
        axis.start = std::isfinite(start) ? start : axis.start;
    }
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

struct RoundedArea
{
    QRectF rect;
    Corners<Radius> radii{};
};

RoundedArea areaOf(BackgroundBox which, const Box &box, QSizeF size, double pixelRatio)
{
    const PaddingBox padding = paddingBoxOf(box.style, size, pixelRatio);
    switch (which) {
    case BackgroundBox::BorderBox:
    case BackgroundBox::Text:
        return {.rect = QRectF({0, 0}, size), .radii = resolvedRadii(box.style.radius, size)};
    case BackgroundBox::PaddingBox:
        return {.rect = padding.rect, .radii = padding.radii};
    case BackgroundBox::ContentBox:
        break;
    }
    const QRectF exact = contentAreaOf(box);
    const QRectF content(onPixels(exact.topLeft(), pixelRatio), onPixels(exact.bottomRight(), pixelRatio));
    const QRectF &outer = padding.rect;
    const Sides<double> edges{.top = content.top() - outer.top(),
                              .right = outer.right() - content.right(),
                              .bottom = outer.bottom() - content.bottom(),
                              .left = content.left() - outer.left()};
    return {.rect = content, .radii = insideBorder(padding.radii, edges)};
}

// Where one direction of a border picture is cut: the two outer lines and the two between the corners and the middle.
constexpr std::size_t linesPerDirection = 4;
using Lines = std::array<double, linesPerDirection>;

// One direction of a piece: the part of the picture, and where its tiles go.
struct Strip
{
    double sourceStart = 0;
    double sourceLength = 0;
    double start = 0;
    double length = 0;
    double tile = 0;
    BorderImageRepeat repeat = BorderImageRepeat::Stretch;
};

struct Run
{
    double origin = 0;
    double tile = 0;
    double gap = 0;
    bool repeats = false;
};

// Nothing when not even one whole tile fits where only whole tiles go.
std::optional<Run> runOf(const Strip &strip, double pixelRatio)
{
    if (strip.repeat == BorderImageRepeat::Stretch) {
        return Run{.origin = strip.start, .tile = strip.length, .gap = 0, .repeats = false};
    }
    if (!isUsable(strip.tile)) {
        return std::nullopt;
    }
    switch (strip.repeat) {
    case BorderImageRepeat::Round: {
        const double count = std::max(1.0, std::round(strip.length / strip.tile));
        return Run{.origin = strip.start, .tile = strip.length / count, .gap = 0, .repeats = true};
    }
    case BorderImageRepeat::Space: {
        const double count = std::floor(strip.length / strip.tile);
        if (count < 1) {
            return std::nullopt;
        }
        const double gap = (strip.length - (count * strip.tile)) / (count + 1);
        return Run{.origin = strip.start + gap, .tile = strip.tile, .gap = gap, .repeats = true};
    }
    case BorderImageRepeat::Repeat:
    case BorderImageRepeat::Stretch:
        break;
    }
    const double centered = strip.start + ((strip.length - strip.tile) / 2);
    return Run{.origin = onPixels(centered, pixelRatio), .tile = strip.tile, .gap = 0, .repeats = true};
}

double sizeOfSide(const BorderImageSize &size, double borderWidth, double area, double slice)
{
    if (size.borderWidths) {
        return *size.borderWidths * borderWidth;
    }
    return size.length.resolve(area).value_or(slice);
}

// The first side that has anything, because edges and the middle are scaled by the one next to them.
constexpr double scaleOf(double first, double firstSlice, double second, double secondSlice)
{
    if (first > 0 && firstSlice > 0) {
        return first / firstSlice;
    }
    return second > 0 && secondSlice > 0 ? second / secondSlice : 1;
}

bool hidesWhatIsUnder(const ComputedStyle &style)
{
    const auto isWhole = [](double width, LineStyle line, const QColor &color) {
        return width <= 0 || (line == LineStyle::Solid && color.alphaF() == 1);
    };
    const Sides<double> &width = style.borderWidth;
    const Sides<LineStyle> &line = style.borderStyle;
    const Sides<QColor> &color = style.borderColor;
    return isWhole(width.top, line.top, color.top) && isWhole(width.right, line.right, color.right)
        && isWhole(width.bottom, line.bottom, color.bottom) && isWhole(width.left, line.left, color.left);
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
    const BackgroundLists &lists = style.backgroundLayers;
    QList<BackgroundLayer> layers;
    for (qsizetype i = 0; i < lists.images.size(); ++i) {
        layers.append({.image = &lists.images.at(i),
                       .size = cycled(lists.sizes, i, size),
                       .position = cycled(lists.positions, i, position),
                       .repeat = cycled(lists.repeats, i, repeat),
                       .origin = cycled(lists.origins, i, BackgroundBox::PaddingBox),
                       .clip = cycled(lists.clips, i, BackgroundBox::BorderBox)});
    }
    return layers;
}

BackgroundAreas backgroundAreasOf(const Box &box, const BackgroundLayer &layer, QSizeF size, double pixelRatio)
{
    // Whole and opaque borders hide what lies under them, so it is not worth drawing there.
    const bool isOverBorder = layer.clip == BackgroundBox::BorderBox && box.style.borderWidth != Sides<double>{}
        && box.style.borderImage.picture.isEmpty() && hidesWhatIsUnder(box.style);
    const RoundedArea clip = areaOf(isOverBorder ? BackgroundBox::PaddingBox : layer.clip, box, size, pixelRatio);
    return {.origin = areaOf(layer.origin, box, size, pixelRatio).rect, .clip = clip.rect, .clipRadii = clip.radii};
}

QRectF borderImageAreaOf(const ComputedStyle &style, QSizeF size)
{
    const QRectF box({0, 0}, size);
    if (style.borderImage.picture.isEmpty()) {
        return box;
    }
    const Sides<BorderImageSize> &outset = style.borderImage.outset;
    const Sides<double> &border = style.borderWidth;
    const auto reach
        = [](const BorderImageSize &side, double borderWidth) { return sizeOfSide(side, borderWidth, 0, 0); };
    return box.adjusted(-reach(outset.left, border.left), -reach(outset.top, border.top),
                        reach(outset.right, border.right), reach(outset.bottom, border.bottom));
}

QList<BorderSlice> sliceBorderImage(const ComputedStyle &style, QSizeF size, QSizeF pictureSize, double pixelRatio)
{
    const BorderImage &frame = style.borderImage;
    const Sides<double> &border = style.borderWidth;
    if (!isUsable(pictureSize.width()) || !isUsable(pictureSize.height())) {
        return {};
    }
    const QRectF area = borderImageAreaOf(style, size);
    if (area.isEmpty()) {
        return {};
    }

    const auto slice = [](const Length &length, double whole) { return std::min(length.resolveOrZero(whole), whole); };
    const Sides<double> cut{.top = slice(frame.slice.top, pictureSize.height()),
                            .right = slice(frame.slice.right, pictureSize.width()),
                            .bottom = slice(frame.slice.bottom, pictureSize.height()),
                            .left = slice(frame.slice.left, pictureSize.width())};
    Sides<double> width{.top = sizeOfSide(frame.width.top, border.top, area.height(), cut.top),
                        .right = sizeOfSide(frame.width.right, border.right, area.width(), cut.right),
                        .bottom = sizeOfSide(frame.width.bottom, border.bottom, area.height(), cut.bottom),
                        .left = sizeOfSide(frame.width.left, border.left, area.width(), cut.left)};
    // Sides that would run into each other are all made narrower by the same share.
    const auto share = [](double whole, double both) { return both > whole ? whole / both : 1.0; };
    const double fit
        = std::min(share(area.width(), width.left + width.right), share(area.height(), width.top + width.bottom));
    width
        = {.top = width.top * fit, .right = width.right * fit, .bottom = width.bottom * fit, .left = width.left * fit};

    const auto lines = [pixelRatio](double start, double end, double first, double last) {
        return Lines{onPixels(start, pixelRatio), onPixels(start + first, pixelRatio), onPixels(end - last, pixelRatio),
                     onPixels(end, pixelRatio)};
    };
    const Lines across = lines(area.left(), area.right(), width.left, width.right);
    const Lines down = lines(area.top(), area.bottom(), width.top, width.bottom);
    const Lines sourceAcross{0, cut.left, pictureSize.width() - cut.right, pictureSize.width()};
    const Lines sourceDown{0, cut.top, pictureSize.height() - cut.bottom, pictureSize.height()};
    // How much larger than in the picture the edges along each direction are.
    const std::array<double, 3> scaleAcross{scaleOf(width.top, cut.top, width.bottom, cut.bottom), 1,
                                            scaleOf(width.bottom, cut.bottom, width.top, cut.top)};
    const std::array<double, 3> scaleDown{scaleOf(width.left, cut.left, width.right, cut.right), 1,
                                          scaleOf(width.right, cut.right, width.left, cut.left)};

    const auto strip
        = [](const Lines &dest, const Lines &source, std::size_t i, double scale, BorderImageRepeat repeat) {
              const bool isMiddle = i == 1;
              const double sourceLength = source.at(i + 1) - source.at(i);
              return Strip{.sourceStart = source.at(i),
                           .sourceLength = sourceLength,
                           .start = dest.at(i),
                           .length = dest.at(i + 1) - dest.at(i),
                           .tile = sourceLength * scale,
                           .repeat = isMiddle ? repeat : BorderImageRepeat::Stretch};
          };
    QList<BorderSlice> slices;
    for (std::size_t row = 0; row < scaleAcross.size(); ++row) {
        for (std::size_t column = 0; column < scaleDown.size(); ++column) {
            if (row == 1 && column == 1 && !frame.fillsMiddle) {
                continue;
            }
            // The middle is scaled across like the top edge and down like the left one.
            const Strip x = strip(across, sourceAcross, column, scaleAcross.at(row == 1 ? 0 : row), frame.repeatX);
            const Strip y = strip(down, sourceDown, row, scaleDown.at(column == 1 ? 0 : column), frame.repeatY);
            if (!(x.length > 0 && y.length > 0 && x.sourceLength > 0 && y.sourceLength > 0)) {
                continue;
            }
            const auto runX = runOf(x, pixelRatio);
            const auto runY = runOf(y, pixelRatio);
            if (!runX || !runY) {
                continue;
            }
            slices.append(
                {.source = QRectF(x.sourceStart / pictureSize.width(), y.sourceStart / pictureSize.height(),
                                  x.sourceLength / pictureSize.width(), y.sourceLength / pictureSize.height()),
                 .tiling = {.area = QRectF(x.start, y.start, x.length, y.length),
                            .origin = {runX->origin, runY->origin},
                            .tile = {runX->tile, runY->tile},
                            .gap = {runX->gap, runY->gap},
                            .repeatsX = runX->repeats,
                            .repeatsY = runY->repeats}});
        }
    }
    return slices;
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
    x = startingNear(x, clip.left());
    y = startingNear(y, clip.top());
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
