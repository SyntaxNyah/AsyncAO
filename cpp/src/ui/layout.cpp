#include "ui/layout.h"

#include <QFontMetricsF>
#include <QHashFunctions>
#include <QMarginsF>
#include <QTextLine>

#include <algorithm>
#include <cmath>
#include <limits>
#include <span>

namespace ao::ui {

namespace {

constexpr double unlimited = std::numeric_limits<double>::max();
// Sums of fractions may miss their target by this much.
constexpr double tolerance = 0.01;

void place(Box &box, double width, std::optional<double> height);

double horizontal(const QMarginsF &margins)
{
    return margins.left() + margins.right();
}

double vertical(const QMarginsF &margins)
{
    return margins.top() + margins.bottom();
}

// Percentages of margins and padding count from the container's width, for all four sides.
QMarginsF resolved(const Sides<Length> &sides, double containerWidth)
{
    return {sides.left.resolveOrZero(containerWidth), sides.top.resolveOrZero(containerWidth),
            sides.right.resolveOrZero(containerWidth), sides.bottom.resolveOrZero(containerWidth)};
}

QMarginsF marginOf(const Box &box, double containerWidth)
{
    return resolved(box.style.margin, containerWidth);
}

QMarginsF edgesOf(const Box &box, double containerWidth)
{
    const Sides<double> &border = box.style.borderWidth;
    return resolved(box.style.padding, containerWidth)
        + QMarginsF(border.left, border.top, border.right, border.bottom);
}

// What padding and border add to a size that was given for the content alone.
double addedToSize(const Box &box, Qt::Orientation orientation)
{
    if (box.style.sizesIncludeEdges) {
        return 0;
    }
    const double containerWidth = box.parent != nullptr ? box.parent->rect.width() : box.rect.width();
    const QMarginsF edges = edgesOf(box, containerWidth);
    return orientation == Qt::Horizontal ? horizontal(edges) : vertical(edges);
}

// A width, or one of its limits, as the width of the box with its border.
std::optional<double> outerWidth(const Box &box, const Length &length, std::optional<double> whole)
{
    const double added = addedToSize(box, Qt::Horizontal);
    return length.resolve(whole).transform([added](double width) { return width + added; });
}

std::optional<double> outerHeight(const Box &box, const Length &length, std::optional<double> whole)
{
    const double added = addedToSize(box, Qt::Vertical);
    return length.resolve(whole).transform([added](double height) { return height + added; });
}

// The width that goes with a height when the two keep a ratio.
double widthForRatio(const Box &box, double height)
{
    return ((height - addedToSize(box, Qt::Vertical)) * box.style.aspectRatio) + addedToSize(box, Qt::Horizontal);
}

double limitedWidth(const Box &box, double width, std::optional<double> whole)
{
    // With a ratio, the limits of the height limit a width that is not given, too.
    if (box.style.width.isAuto && box.style.aspectRatio > 0) {
        if (const auto most = outerHeight(box, box.style.maximumHeight, std::nullopt)) {
            width = std::min(width, widthForRatio(box, *most));
        }
        if (const auto least = outerHeight(box, box.style.minimumHeight, std::nullopt)) {
            width = std::max(width, widthForRatio(box, *least));
        }
    }
    width = std::min(width, outerWidth(box, box.style.maximumWidth, whole).value_or(unlimited));
    return std::max(width, outerWidth(box, box.style.minimumWidth, whole).value_or(0));
}

double limitedHeight(const Box &box, double height, std::optional<double> whole)
{
    const double limit = box.heightLimit.value_or(unlimited);
    height = std::min(height, outerHeight(box, box.style.maximumHeight, whole).value_or(unlimited));
    return std::min(limit, std::max(height, outerHeight(box, box.style.minimumHeight, whole).value_or(0)));
}

// The width the style asks for: its own, or the one that follows from the height and the aspect ratio.
std::optional<double> styledWidth(const Box &box, std::optional<double> whole)
{
    if (!box.style.width.isAuto || box.style.aspectRatio <= 0) {
        return outerWidth(box, box.style.width, whole);
    }
    const auto height = outerHeight(box, box.style.height, std::nullopt);
    return height.transform([&box](double outer) { return widthForRatio(box, outer); });
}

double heightForRatio(const Box &box, double width)
{
    return ((width - addedToSize(box, Qt::Horizontal)) / box.style.aspectRatio) + addedToSize(box, Qt::Vertical);
}

bool isInFlow(const Box &box)
{
    return box.style.position != Position::Absolute && box.style.display != Display::None;
}

std::vector<Box *> itemsOf(const Box &container)
{
    std::vector<Box *> items;
    items.reserve(container.children.size());
    for (const auto &child : container.children) {
        if (isInFlow(*child)) {
            items.push_back(child.get());
        }
    }
    std::ranges::stable_sort(items, {}, [](const Box *box) { return box->style.order; });
    const Direction direction = container.style.direction;
    const bool isReversed = direction == Direction::RowReverse || direction == Direction::ColumnReverse;
    if (container.style.display == Display::Flex && isReversed) {
        std::ranges::reverse(items);
    }
    return items;
}

Align alignmentOf(const Box &item, const Box &container)
{
    if (container.style.display == Display::Block) {
        return Align::Stretch;
    }
    return item.style.alignSelf == Align::Auto ? container.style.alignItems : item.style.alignSelf;
}

double offsetFor(Align align, double freeSpace)
{
    if (align == Align::Center) {
        return freeSpace / 2;
    }
    return align == Align::End ? freeSpace : 0;
}

struct Spacing
{
    double before = 0;
    double between = 0;
};

Spacing justify(Align align, double freeSpace, std::size_t count)
{
    const auto items = static_cast<double>(count);
    if (freeSpace > 0 && align == Align::SpaceBetween) {
        return {.between = count > 1 ? freeSpace / (items - 1) : 0};
    }
    if (freeSpace > 0 && align == Align::SpaceAround) {
        return {.before = freeSpace / items / 2, .between = freeSpace / items};
    }
    if (freeSpace > 0 && align == Align::SpaceEvenly) {
        return {.before = freeSpace / (items + 1), .between = freeSpace / (items + 1)};
    }
    return {.before = offsetFor(align, freeSpace)};
}

double placeText(Box &box, double width)
{
    if (box.fullText.isEmpty()) {
        return 0;
    }
    const ComputedStyle &style = box.parent->style;
    const QFontMetricsF metrics(style.font);
    const double lineHeight = lineHeightOf(style);
    if (style.endsInDots && !style.wrapsText) {
        box.text->setText(metrics.elidedText(box.fullText, Qt::ElideRight, width));
    }
    // Breaking lines means shaping all letters again, so a text that still fits on its one line keeps it.
    if (box.text->lineCount() == 1 && box.text->maximumWidth() <= width) {
        box.text->lineAt(0).setLineWidth(width);
    } else {
        box.text->beginLayout();
        for (QTextLine line = box.text->createLine(); line.isValid(); line = box.text->createLine()) {
            line.setLineWidth(width);
        }
        box.text->endLayout();
    }

    double top = 0;
    for (int i = 0; i < box.text->lineCount(); ++i) {
        QTextLine line = box.text->lineAt(i);
        line.setPosition({0, top + baselineOf(style) - line.ascent()});
        top += lineHeight;
    }
    return top;
}

// Widths are kept in steps small enough not to show, and never too small for the text itself.
double roundedUp(double width)
{
    constexpr double stepsPerPixel = 64;
    return std::ceil(width * stepsPerPixel) / stepsPerPixel;
}

// Far wider than any text.
constexpr double unlimitedWidth = 1e6;

struct NaturalWidths
{
    double preferred = 0;
    double smallest = 0;
};

NaturalWidths measureText(Box &box)
{
    const ComputedStyle &style = box.parent->style;
    if (style.endsInDots && !style.wrapsText) {
        const double width = roundedUp(QFontMetricsF(style.font).horizontalAdvance(box.fullText));
        return {.preferred = width, .smallest = width};
    }
    box.text->beginLayout();
    box.text->createLine().setLineWidth(unlimitedWidth);
    box.text->endLayout();
    const double preferred = roundedUp(box.text->maximumWidth());
    return {.preferred = preferred, .smallest = style.wrapsText ? roundedUp(box.text->minimumWidth()) : preferred};
}

double measureNaturalWidth(Box &box, bool narrowest);

// The width a box takes when nothing limits it, or the least it needs with every line broken early.
double naturalWidth(Box &box, bool narrowest)
{
    const auto &known = narrowest ? box.remembered.smallestWidth : box.remembered.preferredWidth;
    if (known) {
        return *known;
    }
    if (box.text) {
        const NaturalWidths widths = measureText(box);
        // Measuring put the text on one line, so where it was placed before no longer counts.
        box.remembered = {};
        box.remembered.preferredWidth = widths.preferred;
        box.remembered.smallestWidth = widths.smallest;
        return narrowest ? widths.smallest : widths.preferred;
    }
    const double width = measureNaturalWidth(box, narrowest);
    (narrowest ? box.remembered.smallestWidth : box.remembered.preferredWidth) = width;
    return width;
}

double measureNaturalWidth(Box &box, bool narrowest)
{
    if (const auto fixed = styledWidth(box, std::nullopt)) {
        return limitedWidth(box, *fixed, std::nullopt);
    }
    double width = box.controlSize.isValid() ? box.controlSize.width() : 0;
    const bool isRow = box.style.display == Display::Flex && !box.style.isColumn();
    const bool isSideBySide = isRow && !(narrowest && box.style.wraps);
    const std::vector<Box *> items = itemsOf(box);
    for (Box *item : items) {
        const double itemWidth = naturalWidth(*item, narrowest) + horizontal(marginOf(*item, 0));
        width = isSideBySide ? width + itemWidth : std::max(width, itemWidth);
    }
    if (isSideBySide && !items.empty()) {
        width += box.style.columnGap.resolveOrZero(0) * static_cast<double>(items.size() - 1);
    }
    return limitedWidth(box, width + horizontal(edgesOf(box, 0)), std::nullopt);
}

// One flex item along the direction in which the items follow each other, margins included.
struct FlexItem
{
    Box *box = nullptr;
    double base = 0;
    double size = 0;
    double minimum = 0;
    double maximum = unlimited;
    bool isSettled = false;
};

double totalSize(std::span<const FlexItem> items, double gap)
{
    double total = items.empty() ? 0 : gap * static_cast<double>(items.size() - 1);
    for (const FlexItem &item : items) {
        total += item.size;
    }
    return total;
}

// Shares free space out by flex-grow, or takes missing space away by flex-shrink, within each item's limits.
void resolveFlexSizes(std::span<FlexItem> items, double available, double gap)
{
    while (true) {
        const double freeSpace = available - totalSize(items, gap);
        const bool grows = freeSpace > 0;
        const auto weightOf = [grows](const FlexItem &item) {
            const double weight = grows ? item.box->style.grow : item.box->style.shrink * item.base;
            return item.isSettled ? 0 : weight;
        };
        double totalWeight = 0;
        for (const FlexItem &item : items) {
            totalWeight += weightOf(item);
        }
        if (std::abs(freeSpace) < tolerance || totalWeight <= 0) {
            return;
        }

        bool reachedLimit = false;
        for (FlexItem &item : items) {
            const double weight = weightOf(item);
            if (weight <= 0) {
                continue;
            }
            const double wanted = item.size + (freeSpace * weight / totalWeight);
            item.size = std::clamp(wanted, item.minimum, std::max(item.minimum, item.maximum));
            item.isSettled = std::abs(item.size - wanted) > tolerance;
            reachedLimit = reachedLimit || item.isSettled;
        }
        if (!reachedLimit) {
            return;
        }
    }
}

FlexItem makeRowItem(Box &box, double available)
{
    const ComputedStyle &style = box.style;
    const auto width = styledWidth(box, available);
    const auto basis = outerWidth(box, style.basis, available);
    const double margins = horizontal(marginOf(box, available));
    const bool canBeAnySize = style.overflow != Overflow::Visible;
    const double automaticMinimum = canBeAnySize ? 0 : std::min(naturalWidth(box, true), width.value_or(unlimited));

    FlexItem item{.box = &box};
    item.minimum = outerWidth(box, style.minimumWidth, available).value_or(automaticMinimum) + margins;
    item.maximum = outerWidth(box, style.maximumWidth, available).value_or(unlimited);
    item.base = (basis ? *basis : width ? *width : naturalWidth(box, false)) + margins;
    item.size = std::max(item.minimum, std::min(item.base, item.maximum));
    return item;
}

// Margins that are automatic share the free space, before any alignment gets it.
double shareOfAutoMargins(std::span<const FlexItem> items, double freeSpace, Length Sides<Length>::*before,
                          Length Sides<Length>::*after)
{
    int count = 0;
    for (const FlexItem &item : items) {
        const Sides<Length> &margin = item.box->style.margin;
        count += ((margin.*before).isAuto ? 1 : 0) + ((margin.*after).isAuto ? 1 : 0);
    }
    return count > 0 ? std::max(0.0, freeSpace) / count : 0;
}

// The same across the direction of the items, where each one has the free space for itself.
double offsetWithAutoMargins(Align align, const Length &before, const Length &after, double freeSpace)
{
    if (before.isAuto && freeSpace > 0) {
        return after.isAuto ? freeSpace / 2 : freeSpace;
    }
    return after.isAuto ? 0 : offsetFor(align, freeSpace);
}

double placeRowLine(Box &row, std::span<FlexItem> items, const QRectF &area, std::optional<double> height)
{
    const double gap = row.style.columnGap.resolveOrZero(area.width());
    resolveFlexSizes(items, area.width(), gap);
    double lineHeight = height.value_or(0);
    for (const FlexItem &item : items) {
        const QMarginsF margin = marginOf(*item.box, area.width());
        const auto ownHeight = outerHeight(*item.box, item.box->style.height, height);
        place(*item.box, item.size - horizontal(margin), ownHeight);
        if (!height) {
            lineHeight = std::max(lineHeight, item.box->rect.height() + vertical(margin));
        }
    }

    const double freeWidth = area.width() - totalSize(items, gap);
    const double autoMargin = shareOfAutoMargins(items, freeWidth, &Sides<Length>::left, &Sides<Length>::right);
    const Spacing spacing = autoMargin > 0 ? Spacing() : justify(row.style.justifyContent, freeWidth, items.size());
    double left = area.left() + spacing.before;
    for (const FlexItem &item : items) {
        Box &box = *item.box;
        const QMarginsF margin = marginOf(box, area.width());
        const Align align = alignmentOf(box, row);
        const double freeHeight = lineHeight - vertical(margin);
        const Sides<Length> &sides = box.style.margin;
        const bool hasAutoMargin = !box.text && (sides.top.isAuto || sides.bottom.isAuto);
        if (align == Align::Stretch && box.style.height.isAuto && !box.text && !hasAutoMargin) {
            place(box, box.rect.width(), limitedHeight(box, freeHeight, height));
        }
        const double top = area.top() + margin.top()
            + offsetWithAutoMargins(align, sides.top, sides.bottom, freeHeight - box.rect.height());
        left += sides.left.isAuto ? autoMargin : 0;
        box.rect.moveTopLeft({left + margin.left(), top});
        left += item.size + gap + spacing.between + (sides.right.isAuto ? autoMargin : 0);
    }
    return lineHeight;
}

double placeRow(Box &row, const QRectF &area, std::optional<double> height)
{
    std::vector<FlexItem> items;
    for (Box *box : itemsOf(row)) {
        items.push_back(makeRowItem(*box, area.width()));
    }
    const double columnGap = row.style.columnGap.resolveOrZero(area.width());
    const double rowGap = row.style.rowGap.resolveOrZero(height.value_or(0));

    double used = 0;
    std::span<FlexItem> rest(items);
    while (!rest.empty()) {
        std::size_t count = row.style.wraps ? 1 : rest.size();
        while (count < rest.size() && totalSize(rest.first(count + 1), columnGap) <= area.width() + tolerance) {
            ++count;
        }
        const bool isOnlyLine = count == items.size();
        const QRectF line = area.translated(0, used);
        used += placeRowLine(row, rest.first(count), line, isOnlyLine ? height : std::nullopt);
        rest = rest.subspan(count);
        used += rest.empty() ? 0 : rowGap;
    }
    return used;
}

FlexItem makeColumnItem(Box &box, const Box &column, double width, std::optional<double> height)
{
    const QMarginsF margin = marginOf(box, width);
    const double available = width - horizontal(margin);
    const bool stretches = alignmentOf(box, column) == Align::Stretch;
    const double automatic = stretches ? available : std::min(available, naturalWidth(box, false));
    const double ownWidth = styledWidth(box, width).value_or(automatic);
    const auto ownHeight = outerHeight(box, box.style.height, height).transform([&box, height](double wanted) {
        return limitedHeight(box, wanted, height);
    });
    place(box, limitedWidth(box, ownWidth, width), ownHeight);

    const double natural = box.rect.height();
    const auto basis = height ? outerHeight(box, box.style.basis, height) : std::nullopt;
    const bool canBeAnySize = box.style.overflow != Overflow::Visible;
    FlexItem item{.box = &box};
    item.minimum
        = outerHeight(box, box.style.minimumHeight, height).value_or(canBeAnySize ? 0 : natural) + vertical(margin);
    item.maximum = outerHeight(box, box.style.maximumHeight, height).value_or(unlimited);
    item.base = basis.value_or(natural) + vertical(margin);
    item.size = std::max(item.minimum, item.base);
    return item;
}

// A block is a column too: its children fill the width and never grow.
double placeColumn(Box &column, const QRectF &area, std::optional<double> height)
{
    std::vector<FlexItem> items;
    for (Box *box : itemsOf(column)) {
        items.push_back(makeColumnItem(*box, column, area.width(), height));
    }
    const bool isFlex = column.style.display == Display::Flex;
    const double gap = isFlex ? column.style.rowGap.resolveOrZero(height.value_or(0)) : 0;
    if (isFlex && height) {
        resolveFlexSizes(items, *height, gap);
    }

    const double used = totalSize(items, gap);
    const double freeHeight = isFlex ? height.value_or(used) - used : 0;
    const double autoMargin = shareOfAutoMargins(items, freeHeight, &Sides<Length>::top, &Sides<Length>::bottom);
    const Spacing spacing
        = autoMargin > 0 ? Spacing() : justify(column.style.justifyContent, height.value_or(used) - used, items.size());
    double top = area.top() + spacing.before;
    for (const FlexItem &item : items) {
        Box &box = *item.box;
        const QMarginsF margin = marginOf(box, area.width());
        const double boxHeight = item.size - vertical(margin);
        if (std::abs(boxHeight - box.rect.height()) > tolerance) {
            place(box, box.rect.width(), boxHeight);
        }
        double left = area.left() + margin.left();
        const double freeWidth = area.width() - box.rect.width() - horizontal(margin);
        const Sides<Length> &sides = box.style.margin;
        left += offsetWithAutoMargins(alignmentOf(box, column), sides.left, sides.right, freeWidth);
        top += sides.top.isAuto ? autoMargin : 0;
        box.rect.moveTopLeft({left, top + margin.top()});
        top += item.size + gap + spacing.between + (sides.bottom.isAuto ? autoMargin : 0);
    }
    return used;
}

struct GridItem
{
    Box *box = nullptr;
    std::size_t row = 0;
    std::size_t column = 0;
    std::size_t rowSpan = 1;
    std::size_t columnSpan = 1;
};

QList<Track> expandTracks(const TrackList &list, double available, double gap, std::size_t itemCount)
{
    if (!list.fills || list.tracks.isEmpty()) {
        return list.tracks;
    }
    // CSS counts tracks as one pixel at least, so that their number stays finite.
    double groupSize = 0;
    for (const Track &track : list.tracks) {
        groupSize += std::max(1.0, track.length.resolveOrZero(available)) + gap;
    }
    const double fitting = std::floor((available + gap) / groupSize);
    const double most = std::max(1.0, std::floor(lastGridLine / static_cast<double>(list.tracks.size())));
    auto count = static_cast<std::size_t>(std::clamp(fitting, 1.0, most));
    if (list.dropsEmpty) {
        count = std::clamp<std::size_t>(itemCount, 1, count);
    }
    QList<Track> tracks;
    for (std::size_t i = 0; i < count; ++i) {
        tracks += list.tracks;
    }
    return tracks;
}

bool isFree(std::span<const GridItem> placed, const GridItem &item)
{
    return std::ranges::none_of(placed, [&item](const GridItem &other) {
        return item.row < other.row + other.rowSpan && other.row < item.row + item.rowSpan
            && item.column < other.column + other.columnSpan && other.column < item.column + item.columnSpan;
    });
}

// How many columns the items ask for by themselves; the grid adds what it does not have.
qsizetype neededColumns(std::span<Box *const> boxes)
{
    int needed = 1;
    for (const Box *box : boxes) {
        const GridLines &column = box->style.column;
        needed = std::max(needed, std::max(0, column.start - 1) + column.trackCount());
    }
    return needed;
}

std::vector<GridItem> arrangeInCells(std::span<Box *const> boxes, std::size_t columnCount)
{
    std::vector<GridItem> placed;
    GridItem next;
    for (Box *box : boxes) {
        GridItem item{.box = box};
        item.rowSpan = static_cast<std::size_t>(box->style.row.trackCount());
        item.columnSpan = static_cast<std::size_t>(box->style.column.trackCount());
        const bool hasRow = box->style.row.start > 0;
        const bool hasColumn = box->style.column.start > 0;
        item.row = hasRow ? static_cast<std::size_t>(box->style.row.start - 1) : next.row;
        item.column = hasColumn ? static_cast<std::size_t>(box->style.column.start - 1) : hasRow ? 0 : next.column;
        while (!(hasRow && hasColumn) && (item.column + item.columnSpan > columnCount || !isFree(placed, item))) {
            if (!hasColumn && item.column + item.columnSpan < columnCount) {
                ++item.column;
            } else {
                ++item.row;
                item.column = hasColumn ? item.column : 0;
            }
        }
        placed.push_back(item);
        if (!hasRow && !hasColumn) {
            next.row = item.row;
            next.column = item.column + item.columnSpan;
        }
    }
    return placed;
}

// The content sizes are what the items in each track need.
std::vector<double> sizeTracks(const QList<Track> &tracks, std::span<const double> contentSizes,
                               std::optional<double> available, double gap)
{
    std::vector<double> sizes;
    double totalFraction = 0;
    double fixedSize = gap * static_cast<double>(tracks.size() - 1);
    for (qsizetype i = 0; i < tracks.size(); ++i) {
        const Track &track = tracks.at(i);
        const double content = contentSizes[static_cast<std::size_t>(i)];
        const bool hasMinimum = !track.length.isAuto;
        double size = track.length.resolve(available).value_or(content);
        if (track.kind == Track::Kind::Content && hasMinimum) {
            size = std::max(size, content);
        }
        if (track.kind == Track::Kind::Fraction && available) {
            totalFraction += track.fraction;
        } else {
            size = track.kind == Track::Kind::Fraction ? std::max(size, content) : size;
            fixedSize += size;
        }
        sizes.push_back(size);
    }

    // A track that needs more than its share gets what it needs, and the others share the rest.
    std::vector<bool> isSettled(sizes.size(), false);
    bool changed = available.has_value() && totalFraction > 0;
    while (changed) {
        changed = false;
        const double share = std::max(0.0, *available - fixedSize) / std::max(1.0, totalFraction);
        for (std::size_t i = 0; i < sizes.size(); ++i) {
            const Track &track = tracks.at(static_cast<qsizetype>(i));
            if (track.kind == Track::Kind::Fraction && !isSettled.at(i) && sizes.at(i) > share * track.fraction) {
                isSettled.at(i) = true;
                fixedSize += sizes.at(i);
                totalFraction -= track.fraction;
                changed = totalFraction > 0;
                break;
            }
        }
        if (!changed) {
            for (std::size_t i = 0; i < sizes.size(); ++i) {
                const Track &track = tracks.at(static_cast<qsizetype>(i));
                if (track.kind == Track::Kind::Fraction && !isSettled.at(i)) {
                    sizes.at(i) = share * track.fraction;
                }
            }
        }
    }
    return sizes;
}

double sumOf(std::span<const double> sizes, double gap)
{
    double total = sizes.empty() ? 0 : gap * static_cast<double>(sizes.size() - 1);
    for (const double size : sizes) {
        total += size;
    }
    return total;
}

// Tracks without a size of their own share what the others leave free, unless the content is to be moved into it.
void stretchTracks(const QList<Track> &tracks, std::optional<double> available, double gap, std::vector<double> &sizes)
{
    const auto stretches = [](const Track &track) { return track.kind == Track::Kind::Content && track.length.isAuto; };
    const bool hasFractions
        = std::ranges::any_of(tracks, [](const Track &track) { return track.kind == Track::Kind::Fraction; });
    const auto count = std::ranges::count_if(tracks, stretches);
    if (!available || hasFractions || count == 0) {
        return;
    }
    const double share = std::max(0.0, *available - sumOf(sizes, gap)) / static_cast<double>(count);
    for (std::size_t i = 0; i < sizes.size(); ++i) {
        sizes.at(i) += stretches(tracks.at(static_cast<qsizetype>(i))) ? share : 0;
    }
}

double startOf(std::span<const double> sizes, std::size_t index, double gap)
{
    return sumOf(sizes.first(index), gap) + (index > 0 ? gap : 0);
}

// The least width that an item asks of a track that shares free space. One that hides or scrolls its content can
// shrink.
double leastWidth(Box &box)
{
    const auto &style = box.style;
    const bool canShrink = style.overflow != Overflow::Visible && !style.width.resolve(std::nullopt);
    return canShrink ? limitedWidth(box, horizontal(edgesOf(box, 0)), std::nullopt) : naturalWidth(box, true);
}

double placeGrid(Box &grid, const QRectF &area, std::optional<double> height)
{
    const std::vector<Box *> boxes = itemsOf(grid);
    if (boxes.empty()) {
        return 0;
    }
    const double columnGap = grid.style.columnGap.resolveOrZero(area.width());
    const double rowGap = grid.style.rowGap.resolveOrZero(height.value_or(0));

    QList<Track> columns = expandTracks(grid.style.columns, area.width(), columnGap, boxes.size());
    if (columns.isEmpty()) {
        columns.append(Track{.kind = Track::Kind::Fraction, .length = {}, .fraction = 1});
    }
    columns.resize(std::max(columns.size(), neededColumns(boxes)));
    const std::vector<GridItem> items = arrangeInCells(boxes, static_cast<std::size_t>(columns.size()));

    std::vector<double> neededWidths(static_cast<std::size_t>(columns.size()));
    for (const GridItem &item : items) {
        const bool wantsContent = columns.at(static_cast<qsizetype>(item.column)).kind == Track::Kind::Content;
        if (item.columnSpan == 1) {
            const double margins = horizontal(marginOf(*item.box, 0));
            double &needed = neededWidths.at(item.column);
            needed
                = std::max(needed, (wantsContent ? naturalWidth(*item.box, false) : leastWidth(*item.box)) + margins);
        }
    }
    std::vector<double> widths = sizeTracks(columns, neededWidths, area.width(), columnGap);
    stretchTracks(columns, area.width(), columnGap, widths);

    std::size_t rowCount = 0;
    for (const GridItem &item : items) {
        rowCount = std::max(rowCount, item.row + item.rowSpan);
    }
    std::vector<double> neededHeights(rowCount);
    for (const GridItem &item : items) {
        const double cellWidth = sumOf(std::span(widths).subspan(item.column, item.columnSpan), columnGap);
        const QMarginsF margin = marginOf(*item.box, cellWidth);
        const double ownWidth = styledWidth(*item.box, cellWidth).value_or(cellWidth - horizontal(margin));
        place(*item.box, limitedWidth(*item.box, ownWidth, cellWidth), std::nullopt);
        if (item.rowSpan == 1) {
            double &needed = neededHeights.at(item.row);
            needed = std::max(needed, item.box->rect.height() + vertical(margin));
        }
    }
    QList<Track> rows = expandTracks(grid.style.rows, height.value_or(0), rowGap, boxes.size());
    rows.resize(static_cast<qsizetype>(rowCount));
    std::vector<double> heights = sizeTracks(rows, neededHeights, height, rowGap);
    stretchTracks(rows, height, rowGap, heights);

    for (const GridItem &item : items) {
        Box &box = *item.box;
        const double cellWidth = sumOf(std::span(widths).subspan(item.column, item.columnSpan), columnGap);
        const double cellHeight = sumOf(std::span(heights).subspan(item.row, item.rowSpan), rowGap);
        const QMarginsF margin = marginOf(box, cellWidth);
        const double freeHeight = cellHeight - vertical(margin);
        const Align align = alignmentOf(box, grid);
        if (align == Align::Stretch && box.style.height.isAuto) {
            place(box, box.rect.width(), freeHeight);
        }
        const double left = area.left() + startOf(widths, item.column, columnGap) + margin.left();
        const double top = area.top() + startOf(heights, item.row, rowGap) + margin.top();
        box.rect.moveTopLeft({left, top + offsetFor(align, freeHeight - box.rect.height())});
    }
    return sumOf(heights, rowGap);
}

QRectF anchorAreaOf(const Box &child, const Box &container, const QRectF &inside)
{
    switch (child.anchor) {
    case Box::Anchor::BorderBox:
        return {{0, 0}, container.rect.size()};
    case Box::Anchor::ContentBox:
        return contentAreaOf(container);
    case Box::Anchor::PaddingBox:
        break;
    }
    return inside;
}

void placeAbsoluteChildren(Box &container)
{
    // Places count from inside the border, and without a place an element stays where the content starts.
    const double containerWidth = container.parent != nullptr ? container.parent->rect.width() : container.rect.width();
    const QPointF start
        = QRectF({0, 0}, container.rect.size()).marginsRemoved(edgesOf(container, containerWidth)).topLeft();
    const Sides<double> &border = container.style.borderWidth;
    const QRectF inside
        = QRectF({0, 0}, container.rect.size()).adjusted(border.left, border.top, -border.right, -border.bottom);
    for (const auto &child : container.children) {
        if (isInFlow(*child) || child->style.display == Display::None) {
            continue;
        }
        const QRectF area = anchorAreaOf(*child, container, inside);
        const QSizeF whole = area.size();
        const Sides<Length> &inset = child->style.inset;
        const auto left = inset.left.resolve(whole.width());
        const auto right = inset.right.resolve(whole.width());
        const auto top = inset.top.resolve(whole.height());
        const auto bottom = inset.bottom.resolve(whole.height());

        double automaticWidth = std::min(naturalWidth(*child, false), whole.width());
        if (left && right) {
            automaticWidth = whole.width() - *left - *right;
        }
        auto height = outerHeight(*child, child->style.height, whole.height());
        if (!height && top && bottom) {
            height = whole.height() - *top - *bottom;
        }
        const double width = styledWidth(*child, whole.width()).value_or(automaticWidth);
        place(*child, limitedWidth(*child, width, whole.width()), height);
        const double x = left ? area.left() + *left : right ? area.right() - *right - child->rect.width() : start.x();
        const double y = top ? area.top() + *top : bottom ? area.bottom() - *bottom - child->rect.height() : start.y();
        child->rect.moveTopLeft({x, y});
    }
}

// Returns how tall the box would be to show everything.
double placeChildren(Box &box, double width, std::optional<double> height)
{
    const QMarginsF around = edgesOf(box, width);
    const QRectF area(around.left(), around.top(), std::max(0.0, width - horizontal(around)), 0);
    const auto innerHeight
        = height.transform([&around](double outer) { return std::max(0.0, outer - vertical(around)); });
    double used = 0;
    if (box.style.display == Display::Grid) {
        used = placeGrid(box, area, innerHeight);
    } else if (box.style.isColumn()) {
        used = placeColumn(box, area, innerHeight);
    } else {
        used = placeRow(box, area, innerHeight);
    }
    used = std::max(used, box.controlSize.isValid() ? box.controlSize.height() : 0);
    return used + vertical(around);
}

void placeInside(Box &box, double width, std::optional<double> height)
{
    if (box.text) {
        box.contentHeight = placeText(box, width);
        box.rect.setSize({width, box.contentHeight});
        return;
    }
    if (!height) {
        height = outerHeight(box, box.style.height, std::nullopt);
    }
    box.contentHeight = placeChildren(box, width, height);
    if (!height) {
        double wanted = box.contentHeight;
        if (box.style.aspectRatio > 0) {
            // What does not fit makes it taller, unless that is clipped or scrolls.
            const bool canBeAnySize = box.style.overflow != Overflow::Visible;
            wanted = std::max(heightForRatio(box, width), canBeAnySize ? 0 : box.contentHeight);
        }
        height = limitedHeight(box, wanted, std::nullopt);
        if (std::abs(*height - box.contentHeight) > tolerance) {
            box.contentHeight = placeChildren(box, width, height);
        }
    }
    box.rect.setSize({width, *height});
    placeAbsoluteChildren(box);
}

// Without a height, the box is as tall as its style or its content asks for.
// Containers measure their children more than once, so a size that is known already is only looked up.
void place(Box &box, double width, std::optional<double> height)
{
    Box::Remembered &remembered = box.remembered;
    if (remembered.placedWidth != width) {
        remembered.placedWidth = width;
        remembered.placedHeight.reset();
        remembered.naturalHeight.reset();
    }
    const auto wanted = height ? height : remembered.naturalHeight;
    const bool isKnown = wanted && (!height || remembered.placedHeight == height);
    if (isKnown) {
        box.rect.setSize({width, *wanted});
        return;
    }
    placeInside(box, width, height);
    remembered.placedHeight = box.rect.height();
    if (!height) {
        remembered.naturalHeight = box.rect.height();
    }
}

// A box that was only looked up last can still have its insides placed for another height.
void placeRest(Box &box)
{
    if (!box.text && box.remembered.placedHeight != box.rect.height()) {
        placeInside(box, box.rect.width(), box.rect.height());
        box.remembered.placedHeight = box.rect.height();
    }
    for (const auto &child : box.children) {
        placeRest(*child);
    }
}

} // namespace

Box &Box::append(std::unique_ptr<Box> child)
{
    return insert(children.size(), std::move(child));
}

Box &Box::insert(std::size_t index, std::unique_ptr<Box> child)
{
    child->parent = this;
    return **children.insert(children.begin() + static_cast<std::ptrdiff_t>(index), std::move(child));
}

bool isInside(const Box &box, const Box &outer)
{
    const Box *around = &box;
    while (around != nullptr && around != &outer) {
        around = around->parent;
    }
    return around != nullptr;
}

double lineHeightOf(const ComputedStyle &style)
{
    return style.lineHeight > 0 ? style.lineHeight : QFontMetricsF(style.font).lineSpacing();
}

double baselineOf(const ComputedStyle &style)
{
    const QFontMetricsF metrics(style.font);
    // Whole pixels, as browsers do, so that a theme's text sits where its author saw it.
    const double ascent = std::round(metrics.ascent());
    const double glyphHeight = ascent + std::round(metrics.descent());
    return std::floor((lineHeightOf(style) - glyphHeight) / 2) + ascent;
}

QRectF contentAreaOf(const Box &box)
{
    // Percentages count from the width of the container.
    const double containerWidth = box.parent != nullptr ? box.parent->rect.width() : box.rect.width();
    return QRectF({0, 0}, box.rect.size()).marginsRemoved(edgesOf(box, containerWidth));
}

std::size_t textStampOf(const Box &box)
{
    std::size_t stamp = 0;
    for (const auto &child : box.children) {
        if (!child->text) {
            continue;
        }
        stamp = qHashMulti(stamp, child->text->text(), child->rect.x(), child->rect.y());
        for (int i = 0; i < child->text->lineCount(); ++i) {
            const QTextLine line = child->text->lineAt(i);
            stamp = qHashMulti(stamp, line.textStart(), line.naturalTextRect().x(), line.y());
        }
    }
    return stamp;
}

// What was worked out for the box is wrong now, and so is everything around it. Boxes beside and inside it keep theirs.
void forgetLayout(Box &box)
{
    for (Box *changed = &box; changed != nullptr; changed = changed->parent) {
        changed->remembered = {};
    }
}

void layoutBox(Box &box, QSizeF size)
{
    box.rect.moveTopLeft({0, 0});
    place(box, size.width(), size.height());
    placeRest(box);
}

} // namespace ao::ui
