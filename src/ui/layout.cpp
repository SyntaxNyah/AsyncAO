// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/layout.h"

#include "ui/inlinetext.h"
#include "ui/layoutparts.h"

#include <QFontMetricsF>
#include <QHashFunctions>
#include <QMarginsF>
#include <QTextLine>

#include <algorithm>
#include <cmath>
#include <limits>
#include <map>
#include <ranges>
#include <span>
#include <tuple>

namespace ao::ui {

namespace {

constexpr double unlimited = std::numeric_limits<double>::max();

// Percentages of margins and padding count from the container's width, for all four sides.
QMarginsF resolved(const Sides<Length> &sides, double containerWidth)
{
    return {sides.left.resolveOrZero(containerWidth), sides.top.resolveOrZero(containerWidth),
            sides.right.resolveOrZero(containerWidth), sides.bottom.resolveOrZero(containerWidth)};
}

} // namespace

double horizontal(const QMarginsF &margins)
{
    return margins.left() + margins.right();
}

double vertical(const QMarginsF &margins)
{
    return margins.top() + margins.bottom();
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

namespace {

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
        if (const auto maximumHeight = outerHeight(box, box.style.maximumHeight, std::nullopt)) {
            width = std::min(width, widthForRatio(box, *maximumHeight));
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

} // namespace

bool isInFlow(const Box &box)
{
    const Position position = box.style.position;
    return position != Position::Absolute && position != Position::Fixed && box.style.display != Display::None;
}

QPointF relativeOffset(const Box &box, QSizeF container)
{
    if (box.style.position != Position::Relative) {
        return {};
    }
    const Sides<Length> &inset = box.style.inset;
    const auto left = inset.left.resolve(container.width());
    const auto top = inset.top.resolve(container.height());
    return {left ? *left : -inset.right.resolveOrZero(container.width()),
            top ? *top : -inset.bottom.resolveOrZero(container.height())};
}

namespace {

// Puts a box where its container has room for it, or beside that place.
void moveTo(Box &box, QPointF place, QSizeF container)
{
    box.rect.moveTopLeft(place + relativeOffset(box, container));
}

std::vector<Box *> itemsOf(Box &container)
{
    if (!container.knowsInlineText) {
        findInlineText(container);
    }
    std::vector<Box *> items;
    items.reserve(container.children.size());
    auto shared = container.inlineTexts.begin();
    for (std::size_t i = 0; i < container.children.size(); ++i) {
        if (shared != container.inlineTexts.end() && (*shared)->first() == i) {
            // One item for all of them.
            items.push_back(&(*shared)->paragraph());
            i += (*shared)->count() - 1;
            ++shared;
        } else if (isInFlow(*container.children.at(i))) {
            items.push_back(container.children.at(i).get());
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
    if (container.style.display == Display::Block || container.style.display == Display::Inline) {
        return Align::Stretch;
    }
    return item.style.alignSelf == Align::Auto ? container.style.alignItems : item.style.alignSelf;
}

constexpr double offsetFor(Align align, double freeSpace)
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

} // namespace

void breakLines(QTextLayout &text, double width, double indent, int mostLines)
{
    text.beginLayout();
    for (QTextLine line = text.createLine(); line.isValid(); line = text.createLine()) {
        line.setLineWidth(text.lineCount() == 1 ? std::max(0.0, width - indent) : width);
        if (text.lineCount() == mostLines) {
            break;
        }
    }
    text.endLayout();
}

namespace {

// Shortening changed the text, so everything that measures or breaks it starts with the full one again. That can also
// be left over from another style, such as the one for a narrow window.
void restoreText(Box &box)
{
    const ComputedStyle &style = box.parent->style;
    const bool isShortened = style.endsInDots && !style.wrapsText && style.mostLines == 0;
    if (!isShortened && box.text->text() != box.fullText) {
        box.text->setText(box.fullText);
    }
}

} // namespace

double balancedWidth(QTextLayout &text, double width, double indent, int mostLines)
{
    const int lines = text.lineCount();
    double tooSmall = 0;
    double enough = width;
    while (enough - tooSmall > 1) {
        const double middle = (tooSmall + enough) / 2;
        breakLines(text, middle, indent, mostLines);
        const bool isEnough = text.lineCount() <= lines && text.maximumWidth() > 0
            && std::ranges::all_of(std::views::iota(0, text.lineCount()), [&text](int i) {
                                  const QTextLine line = text.lineAt(i);
                                  return line.naturalTextWidth() <= line.width() + tolerance;
                              });
        (isEnough ? enough : tooSmall) = middle;
    }
    breakLines(text, enough, indent, mostLines);
    return enough;
}

double shareOnTheLeft(const ComputedStyle &style, double unused)
{
    if (style.textAlignment.testFlag(Qt::AlignHCenter)) {
        return unused / 2;
    }
    return style.textAlignment.testFlag(Qt::AlignRight) ? unused : 0;
}

namespace {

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
    restoreText(box);
    // Breaking lines means shaping all letters again, so a text that still fits on its one line keeps it.
    const double indent = style.textIndent.resolveOrZero(width);
    double usedWidth = width;
    if (box.text->lineCount() == 1 && box.text->maximumWidth() + indent <= width) {
        box.text->lineAt(0).setLineWidth(width - indent);
    } else {
        breakLines(*box.text, width, indent, style.mostLines);
        // Long texts look the same either way, and are not worth the time.
        constexpr int mostBalancedLines = 10;
        if (style.balancesLines && box.text->lineCount() > 1 && box.text->lineCount() <= mostBalancedLines) {
            usedWidth = balancedWidth(*box.text, width, indent, style.mostLines);
        }
        const QTextLine last = box.text->lineAt(box.text->lineCount() - 1);
        const qsizetype start = last.textStart();
        if (start + last.textLength() < box.fullText.size()) {
            const QString rest = metrics.elidedText(box.fullText.sliced(start), Qt::ElideRight, usedWidth);
            box.text->setText(box.fullText.first(start) + rest);
            breakLines(*box.text, usedWidth, indent, style.mostLines);
        }
    }
    const double left = shareOnTheLeft(style, width - usedWidth);

    double top = 0;
    for (int i = 0; i < box.text->lineCount(); ++i) {
        QTextLine line = box.text->lineAt(i);
        line.setPosition({left + (i == 0 ? indent : 0), top + baselineOf(style) - line.ascent()});
        top += lineHeight;
    }
    return top;
}

} // namespace

double roundedUp(double width)
{
    constexpr double stepsPerPixel = 64;
    return std::ceil(width * stepsPerPixel) / stepsPerPixel;
}

namespace {

NaturalWidths measureText(Box &box)
{
    const ComputedStyle &style = box.parent->style;
    if (style.endsInDots && !style.wrapsText) {
        const double width = roundedUp(QFontMetricsF(style.font).horizontalAdvance(box.fullText));
        return {.preferred = width, .smallest = width};
    }
    restoreText(box);
    // The text can have line breaks of its own.
    breakLines(*box.text, unlimitedWidth, 0, 0);
    const double preferred = roundedUp(box.text->maximumWidth() + style.textIndent.resolveOrZero(0));
    return {.preferred = preferred, .smallest = style.wrapsText ? roundedUp(box.text->minimumWidth()) : preferred};
}

double measureNaturalWidth(Box &box, bool narrowest);

// The width a box takes when nothing limits it, or the least it needs with every line broken early.
double naturalWidth(Box &box, bool narrowest)
{
    const auto &remembered = narrowest ? box.remembered.smallestWidth : box.remembered.preferredWidth;
    if (remembered) {
        return *remembered;
    }
    if (box.text || box.inlineText != nullptr) {
        const NaturalWidths widths = box.text ? measureText(box) : box.inlineText->measure();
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
    // What is inside follows the width of such a box, so the width cannot follow what is inside.
    const std::vector<Box *> items
        = box.style.containerType == ContainerType::Normal ? itemsOf(box) : std::vector<Box *>();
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
    const bool canBeAnySize = style.overflowX != Overflow::Visible;
    const double automaticMinimum = canBeAnySize ? 0 : std::min(naturalWidth(box, true), width.value_or(unlimited));

    FlexItem item{.box = &box};
    item.minimum = outerWidth(box, style.minimumWidth, available).value_or(automaticMinimum) + margins;
    item.maximum = outerWidth(box, style.maximumWidth, available).value_or(unlimited) + margins;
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

} // namespace

std::optional<double> firstBaseline(const Box &box)
{
    // Of a text in a line with others, the box begins where its own line would.
    if (box.text) {
        return box.fullText.isEmpty() ? std::nullopt : std::optional(baselineOf(box.parent->style));
    }
    for (const auto &child : box.children) {
        if (!isInFlow(*child)) {
            continue;
        }
        if (const auto baseline = firstBaseline(*child)) {
            return child->rect.y() + *baseline;
        }
    }
    return std::nullopt;
}

double fittingWidth(Box &box, double available)
{
    const double width = styledWidth(box, available).value_or(std::min(available, naturalWidth(box, false)));
    return limitedWidth(box, width, available);
}

namespace {

// Lays out one line of a row. It is as tall as its tallest item unless its height is given; percentages are of
// wholeHeight.
double placeRowLine(Box &row, std::span<FlexItem> items, const QRectF &area, std::optional<double> givenHeight,
                    std::optional<double> wholeHeight)
{
    const double gap = row.style.columnGap.resolveOrZero(area.width());
    resolveFlexSizes(items, area.width(), gap);
    double lineHeight = givenHeight.value_or(0);
    for (const FlexItem &item : items) {
        const QMarginsF margin = marginOf(*item.box, area.width());
        const auto ownHeight = outerHeight(*item.box, item.box->style.height, wholeHeight);
        place(*item.box, item.size - horizontal(margin), ownHeight);
        if (!givenHeight) {
            lineHeight = std::max(lineHeight, item.box->rect.height() + vertical(margin));
        }
    }

    // Items aligned by their baselines are moved down until these meet, which can make the line taller.
    const auto baselineIn = [&row, &area](const Box &box) -> std::optional<double> {
        if (alignmentOf(box, row) != Align::Baseline) {
            return std::nullopt;
        }
        return marginOf(box, area.width()).top() + firstBaseline(box).value_or(box.rect.height());
    };
    double lowestBaseline = 0;
    for (const FlexItem &item : items) {
        lowestBaseline = std::max(lowestBaseline, baselineIn(*item.box).value_or(0));
    }
    if (!givenHeight) {
        for (const FlexItem &item : items) {
            if (const auto baseline = baselineIn(*item.box)) {
                const double below = item.box->rect.height() + vertical(marginOf(*item.box, area.width()));
                lineHeight = std::max(lineHeight, lowestBaseline - *baseline + below);
            }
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
            place(box, box.rect.width(), limitedHeight(box, freeHeight, wholeHeight));
        }
        const auto baseline = baselineIn(box);
        const double top = area.top() + margin.top()
            + (baseline ? lowestBaseline - *baseline
                        : offsetWithAutoMargins(align, sides.top, sides.bottom, freeHeight - box.rect.height()));
        left += sides.left.isAuto ? autoMargin : 0;
        moveTo(box, {left + margin.left(), top}, {area.width(), lineHeight});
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
    if (!row.style.wraps) {
        return items.empty() ? 0 : placeRowLine(row, items, area, height, height);
    }
    const double columnGap = row.style.columnGap.resolveOrZero(area.width());
    const double rowGap = row.style.rowGap.resolveOrZero(height.value_or(0));

    std::vector<std::span<FlexItem>> lines;
    std::span<FlexItem> rest(items);
    while (!rest.empty()) {
        std::size_t count = 1;
        while (count < rest.size() && totalSize(rest.first(count + 1), columnGap) <= area.width() + tolerance) {
            ++count;
        }
        lines.push_back(rest.first(count));
        rest = rest.subspan(count);
    }
    if (lines.empty()) {
        return 0;
    }

    // What the lines leave of a given height goes to them, or around them as align-content says.
    const auto whole = lines.size() == 1 ? height : std::nullopt;
    std::vector<double> heights;
    heights.reserve(lines.size());
    double used = rowGap * static_cast<double>(lines.size() - 1);
    for (const std::span<FlexItem> line : lines) {
        heights.push_back(placeRowLine(row, line, area, std::nullopt, whole));
        used += heights.back();
    }
    const double freeHeight = height.value_or(used) - used;
    const bool stretches = row.style.alignContent == Align::Stretch;
    const double extra = stretches ? std::max(0.0, freeHeight) / static_cast<double>(lines.size()) : 0;
    const Spacing spacing = stretches ? Spacing() : justify(row.style.alignContent, freeHeight, lines.size());
    double top = spacing.before;
    for (std::size_t i = 0; i < lines.size(); ++i) {
        const double lineHeight = heights.at(i) + extra;
        placeRowLine(row, lines.at(i), area.translated(0, top), lineHeight, whole);
        top += lineHeight + rowGap + spacing.between;
    }

    const double total = height.value_or(used);
    if (row.style.wrapsReverse) {
        for (const FlexItem &item : items) {
            const QMarginsF margin = marginOf(*item.box, area.width());
            const QRectF &rect = item.box->rect;
            const double fromTop = rect.y() - area.top();
            item.box->rect.moveTop(area.top() + total - fromTop - rect.height() + margin.top() - margin.bottom());
        }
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
    const bool canBeAnySize = box.style.overflowX != Overflow::Visible;
    FlexItem item{.box = &box};
    item.minimum
        = outerHeight(box, box.style.minimumHeight, height).value_or(canBeAnySize ? 0 : natural) + vertical(margin);
    item.maximum = outerHeight(box, box.style.maximumHeight, height).value_or(unlimited) + vertical(margin);
    item.base = basis.value_or(natural) + vertical(margin);
    item.size = std::max(item.minimum, std::min(item.base, item.maximum));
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
        moveTo(box, {left, top + margin.top()}, {area.width(), height.value_or(used)});
        top += item.size + gap + spacing.between + (sides.bottom.isAuto ? autoMargin : 0);
    }
    for (const auto &shared : column.inlineTexts) {
        shared->updateBoxPositions();
    }
    return used;
}

struct GridItem
{
    Box *box = nullptr;
    // Where the style puts it, with names turned into line numbers.
    GridLines rowLines{};
    GridLines columnLines{};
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
    const double maximumCount = std::max(1.0, std::floor(lastGridLine / static_cast<double>(list.tracks.size())));
    auto count = static_cast<std::size_t>(std::clamp(fitting, 1.0, maximumCount));
    if (list.dropsEmpty) {
        count = std::clamp<std::size_t>(itemCount, 1, count);
    }
    QList<Track> tracks;
    for (std::size_t i = 0; i < count; ++i) {
        tracks += list.tracks;
    }
    return tracks;
}

// The cells that are taken, by row, so that a long list is not compared with all of itself.
class TakenCells
{
public:
    [[nodiscard]] bool isFree(const GridItem &item) const
    {
        const std::size_t end = std::min(item.row + item.rowSpan, m_rows.size());
        for (std::size_t row = item.row; row < end; ++row) {
            const bool overlaps = std::ranges::any_of(m_rows.at(row), [&item](const Columns &taken) {
                return item.column < taken.start + taken.count && taken.start < item.column + item.columnSpan;
            });
            if (overlaps) {
                return false;
            }
        }
        return true;
    }
    void take(const GridItem &item)
    {
        const std::size_t end = item.row + item.rowSpan;
        m_rows.resize(std::max(m_rows.size(), end));
        for (std::size_t row = item.row; row < end; ++row) {
            m_rows.at(row).push_back({.start = item.column, .count = item.columnSpan});
        }
    }

private:
    struct Columns
    {
        std::size_t start = 0;
        std::size_t count = 0;
    };
    std::vector<std::vector<Columns>> m_rows;
};

// The number of the line that a name stands for, or 0 where nothing has it.
int lineNamed(const QString &name, bool isEnd, const TrackList &tracks, const GridAreas &areas, bool isRow)
{
    // "head", "head-start" and "head-end" are all lines around the area "head".
    const QStringView startSuffix = u"-start";
    const QStringView endSuffix = u"-end";
    const bool saysStart = name.endsWith(startSuffix);
    const bool saysEnd = name.endsWith(endSuffix);
    const QStringView areaName = QStringView(name).chopped(saysStart     ? startSuffix.size()
                                                               : saysEnd ? endSuffix.size()
                                                                         : 0);
    for (const GridArea &area : areas.named) {
        const bool isEdge = saysEnd || (!saysStart && isEnd);
        if (name == area.name || ((saysStart || saysEnd) && areaName == area.name)) {
            return isRow ? (isEdge ? area.bottom : area.top) : (isEdge ? area.right : area.left);
        }
    }
    const QString edged = name + (isEnd ? u"-end" : u"-start");
    for (const QString &wanted : {name, edged}) {
        const auto found = std::ranges::find(tracks.lineNames, wanted, &std::pair<QString, int>::first);
        if (found != tracks.lineNames.end()) {
            return found->second;
        }
    }
    return 0;
}

// Lines from the end count within the tracks that the style names, not those that the items add.
GridLines numbered(GridLines lines, const TrackList &tracks, qsizetype trackCount, const GridAreas &areas, bool isRow)
{
    if (!lines.startName.isEmpty()) {
        lines.start = lineNamed(lines.startName, false, tracks, areas, isRow);
    }
    if (!lines.endName.isEmpty()) {
        lines.end = lineNamed(lines.endName, true, tracks, areas, isRow);
    }
    const int lineCount = static_cast<int>(std::max<qsizetype>(trackCount, isRow ? areas.rows : areas.columns)) + 1;
    for (int *line : {&lines.start, &lines.end}) {
        if (*line < 0) {
            *line = std::max(1, lineCount + 1 + *line);
        }
    }
    return lines;
}

// How many tracks the items ask for by themselves; the grid adds what it does not have.
qsizetype neededTracks(std::span<const GridItem> items, GridLines GridItem::*lines)
{
    int needed = 1;
    for (const GridItem &item : items) {
        const GridLines &itemLines = item.*lines;
        needed = std::max(needed, std::max(0, itemLines.start - 1) + itemLines.trackCount());
    }
    return needed;
}

void transpose(std::vector<GridItem> &items)
{
    for (GridItem &item : items) {
        std::swap(item.rowLines, item.columnLines);
        std::swap(item.row, item.column);
        std::swap(item.rowSpan, item.columnSpan);
    }
}

// What an item asks for: its row and column, or 0, and how many of each it spans.
using Kind = std::tuple<int, int, std::size_t, std::size_t>;

// Fills the grid row by row; a grid that flows by column is handed over with rows and columns swapped.
void arrangeInCells(std::vector<GridItem> &items, std::size_t columnCount, bool fillsHoles)
{
    TakenCells taken;
    GridItem next;
    // Where holes are filled, an item never fits before the last one that asked for the same.
    std::map<Kind, GridItem> lastOfKind;
    for (GridItem &item : items) {
        item.rowSpan = static_cast<std::size_t>(item.rowLines.trackCount());
        item.columnSpan = static_cast<std::size_t>(item.columnLines.trackCount());
        const bool hasRow = item.rowLines.start > 0;
        const bool hasColumn = item.columnLines.start > 0;
        const Kind kind{item.rowLines.start, item.columnLines.start, item.rowSpan, item.columnSpan};
        const GridItem from = fillsHoles ? lastOfKind[kind] : next;
        item.row = hasRow ? static_cast<std::size_t>(item.rowLines.start - 1) : from.row;
        item.column = hasColumn ? static_cast<std::size_t>(item.columnLines.start - 1) : hasRow ? 0 : from.column;
        if (hasColumn && !hasRow && !fillsHoles && item.column < next.column) {
            ++item.row;
        }
        while (!(hasRow && hasColumn) && (item.column + item.columnSpan > columnCount || !taken.isFree(item))) {
            if (!hasColumn && item.column + item.columnSpan < columnCount) {
                ++item.column;
            } else {
                ++item.row;
                item.column = hasColumn ? item.column : 0;
            }
        }
        taken.take(item);
        lastOfKind[kind] = item;
        if (!hasRow) {
            next.row = item.row;
            next.column = item.column + item.columnSpan;
        }
    }
}

// Adds the tracks that the items need and the templates do not name.
void addImplicitTracks(QList<Track> &tracks, qsizetype count, const TrackList &automatic)
{
    const qsizetype named = tracks.size();
    for (qsizetype i = named; i < count; ++i) {
        const bool hasSizes = !automatic.tracks.isEmpty();
        tracks.append(hasSizes ? automatic.tracks.at((i - named) % automatic.tracks.size()) : Track());
    }
}

// Without a place for the free space that was asked for, tracks of no particular size take it.
constexpr bool isMovedAsAWhole(Align align)
{
    return align == Align::Center || align == Align::End || align == Align::SpaceBetween || align == Align::SpaceAround
        || align == Align::SpaceEvenly;
}

Align justificationOf(const Box &item, const Box &grid)
{
    return item.style.justifySelf == Align::Auto ? grid.style.justifyItems : item.style.justifySelf;
}

double widthInCell(Box &box, const Box &grid, double cellWidth)
{
    const double available = cellWidth - horizontal(marginOf(box, cellWidth));
    const Align justification = justificationOf(box, grid);
    const double automatic
        = justification == Align::Stretch ? available : std::min(available, naturalWidth(box, false));
    return limitedWidth(box, styledWidth(box, cellWidth).value_or(automatic), cellWidth);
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

// Where each track starts.
std::vector<double> startsOf(std::span<const double> sizes, double gap)
{
    std::vector<double> starts;
    starts.reserve(sizes.size());
    double start = 0;
    for (const double size : sizes) {
        starts.push_back(start);
        start += size + gap;
    }
    return starts;
}

// The least width that an item asks of a track that shares free space. One that hides or scrolls its content can
// shrink.
double leastWidth(Box &box)
{
    const auto &style = box.style;
    const bool canShrink = style.overflowX != Overflow::Visible && !style.width.resolve(std::nullopt);
    return canShrink ? limitedWidth(box, horizontal(edgesOf(box, 0)), std::nullopt) : naturalWidth(box, true);
}

// Gives every item its cells, and the grid all tracks that they need.
void assignCells(std::vector<GridItem> &items, const ComputedStyle &style, QList<Track> &columns, QList<Track> &rows)
{
    // The other direction grows as the items are placed.
    if (style.gridFlowsByColumn) {
        const qsizetype rowCount = std::max(
            {rows.size(), static_cast<qsizetype>(style.areas.rows), neededTracks(items, &GridItem::rowLines)});
        transpose(items);
        arrangeInCells(items, static_cast<std::size_t>(rowCount), style.gridFillsHoles);
        transpose(items);
    } else {
        const qsizetype columnCount = std::max(
            {columns.size(), static_cast<qsizetype>(style.areas.columns), neededTracks(items, &GridItem::columnLines)});
        arrangeInCells(items, static_cast<std::size_t>(columnCount), style.gridFillsHoles);
    }

    auto rowCount = static_cast<std::size_t>(style.areas.rows);
    auto columnCount = static_cast<std::size_t>(style.areas.columns);
    for (const GridItem &item : items) {
        rowCount = std::max(rowCount, item.row + item.rowSpan);
        columnCount = std::max(columnCount, item.column + item.columnSpan);
    }
    // Rows that a template names stay, also without anything in them; repeated ones only as far as they are used.
    if (!style.rows.fills) {
        rowCount = std::max(rowCount, static_cast<std::size_t>(rows.size()));
    } else {
        rows.resize(std::min(rows.size(), static_cast<qsizetype>(rowCount)));
    }
    addImplicitTracks(columns, static_cast<qsizetype>(columnCount), style.autoColumns);
    addImplicitTracks(rows, static_cast<qsizetype>(rowCount), style.autoRows);
}

std::vector<double> neededWidthsOf(std::span<const GridItem> items, const QList<Track> &columns)
{
    std::vector<double> neededWidths(static_cast<std::size_t>(columns.size()));
    for (const GridItem &item : items) {
        if (item.columnSpan != 1) {
            continue;
        }
        const bool wantsContent = columns.at(static_cast<qsizetype>(item.column)).kind == Track::Kind::Content;
        const double width = wantsContent ? naturalWidth(*item.box, false) : leastWidth(*item.box);
        double &needed = neededWidths.at(item.column);
        needed = std::max(needed, width + horizontal(marginOf(*item.box, 0)));
    }
    return neededWidths;
}

// Lays the items out in their widths, which says how high the rows have to be.
std::vector<double> neededHeightsOf(std::span<const GridItem> items, const Box &grid, std::span<const double> widths,
                                    double columnGap, std::size_t rowCount)
{
    std::vector<double> neededHeights(rowCount);
    for (const GridItem &item : items) {
        const double cellWidth = sumOf(widths.subspan(item.column, item.columnSpan), columnGap);
        place(*item.box, widthInCell(*item.box, grid, cellWidth), std::nullopt);
        if (item.rowSpan == 1) {
            double &needed = neededHeights.at(item.row);
            needed = std::max(needed, item.box->rect.height() + vertical(marginOf(*item.box, cellWidth)));
        }
    }
    return neededHeights;
}

void placeInCell(Box &box, const Box &grid, const QRectF &cell)
{
    const QMarginsF margin = marginOf(box, cell.width());
    const double freeHeight = cell.height() - vertical(margin);
    const Align align = alignmentOf(box, grid);
    if (align == Align::Stretch && box.style.height.isAuto) {
        place(box, box.rect.width(), freeHeight);
    }
    const double freeWidth = cell.width() - horizontal(margin) - box.rect.width();
    const double left = cell.left() + margin.left() + offsetFor(justificationOf(box, grid), freeWidth);
    const double top = cell.top() + margin.top() + offsetFor(align, freeHeight - box.rect.height());
    moveTo(box, {left, top}, cell.size());
}

double placeGrid(Box &grid, const QRectF &area, std::optional<double> height)
{
    const std::vector<Box *> boxes = itemsOf(grid);
    if (boxes.empty()) {
        return 0;
    }
    const ComputedStyle &style = grid.style;
    double columnGap = style.columnGap.resolveOrZero(area.width());
    double rowGap = style.rowGap.resolveOrZero(height.value_or(0));

    QList<Track> columns = expandTracks(style.columns, area.width(), columnGap, boxes.size());
    QList<Track> rows = expandTracks(style.rows, height.value_or(0), rowGap, boxes.size());
    std::vector<GridItem> items;
    items.reserve(boxes.size());
    for (Box *box : boxes) {
        items.push_back(
            {.box = box,
             .rowLines = numbered(box->style.row, style.rows, rows.size(), style.areas, true),
             .columnLines = numbered(box->style.column, style.columns, columns.size(), style.areas, false)});
    }
    if (columns.isEmpty() && style.autoColumns.tracks.isEmpty() && style.areas.columns == 0
        && !style.gridFlowsByColumn) {
        columns.append(Track{.kind = Track::Kind::Fraction, .length = {}, .fraction = 1});
    }
    assignCells(items, style, columns, rows);

    std::vector<double> widths = sizeTracks(columns, neededWidthsOf(items, columns), area.width(), columnGap);
    Spacing columnSpacing;
    if (isMovedAsAWhole(style.justifyContent)) {
        columnSpacing = justify(style.justifyContent, area.width() - sumOf(widths, columnGap), widths.size());
        columnGap += columnSpacing.between;
    } else {
        stretchTracks(columns, area.width(), columnGap, widths);
    }

    const std::vector<double> neededHeights
        = neededHeightsOf(items, grid, widths, columnGap, static_cast<std::size_t>(rows.size()));
    std::vector<double> heights = sizeTracks(rows, neededHeights, height, rowGap);
    Spacing rowSpacing;
    if (height && isMovedAsAWhole(style.alignContent)) {
        rowSpacing = justify(style.alignContent, *height - sumOf(heights, rowGap), heights.size());
        rowGap += rowSpacing.between;
    } else if (style.alignContent == Align::Stretch) {
        stretchTracks(rows, height, rowGap, heights);
    }

    const std::vector<double> lefts = startsOf(widths, columnGap);
    const std::vector<double> tops = startsOf(heights, rowGap);
    for (const GridItem &item : items) {
        const QRectF cell(area.left() + columnSpacing.before + lefts.at(item.column),
                          area.top() + rowSpacing.before + tops.at(item.row),
                          sumOf(std::span(widths).subspan(item.column, item.columnSpan), columnGap),
                          sumOf(std::span(heights).subspan(item.row, item.rowSpan), rowGap));
        placeInCell(*item.box, grid, cell);
    }
    return sumOf(heights, rowGap);
}

// The box without its border, in its own coordinates.
QRectF insideOf(const Box &box)
{
    const Sides<double> &border = box.style.borderWidth;
    return QRectF({0, 0}, box.rect.size()).adjusted(border.left, border.top, -border.right, -border.bottom);
}

// Whether absolute and fixed boxes inside count their places from this one.
bool isTurned(const Box &box)
{
    const ComputedStyle &style = box.style;
    return !style.transform.isEmpty() || !style.translate.isEmpty() || !style.rotate.isEmpty() || !style.scale.isEmpty()
        || !style.filter.isEmpty();
}

// Where the places of an absolute or fixed box count from, in the coordinates of its parent.
QRectF anchorAreaOf(const Box &child)
{
    const Box &parent = *child.parent;
    switch (child.anchor) {
    case Box::Anchor::BorderBox:
        return {{0, 0}, parent.rect.size()};
    case Box::Anchor::ContentBox:
        return contentAreaOf(parent);
    case Box::Anchor::PaddingBox:
        return insideOf(parent);
    case Box::Anchor::Positioned:
        break;
    }
    const bool isFixed = child.style.position == Position::Fixed;
    const Box *around = &parent;
    QPointF offset;
    while (around->parent != nullptr && !isTurned(*around) && (isFixed || around->style.position == Position::Static)) {
        offset += around->rect.topLeft();
        around = around->parent;
    }
    return insideOf(*around).translated(-offset);
}

void placeAbsoluteChildren(Box &container)
{
    // Places count from inside the border, and without a place an element stays where the content starts.
    const double containerWidth = container.parent != nullptr ? container.parent->rect.width() : container.rect.width();
    const QPointF start
        = QRectF({0, 0}, container.rect.size()).marginsRemoved(edgesOf(container, containerWidth)).topLeft();
    for (const auto &child : container.children) {
        if (isInFlow(*child) || child->style.display == Display::None) {
            continue;
        }
        const QRectF area = anchorAreaOf(*child);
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
    if (box.inlineText != nullptr) {
        box.contentHeight = box.inlineText->layOut(width);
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
            const bool canBeAnySize = box.style.overflowX != Overflow::Visible;
            wanted = std::max(heightForRatio(box, width), canBeAnySize ? 0 : box.contentHeight);
        }
        height = limitedHeight(box, wanted, std::nullopt);
        if (std::abs(*height - box.contentHeight) > tolerance) {
            box.contentHeight = placeChildren(box, width, height);
        }
    }
    box.rect.setSize({width, *height});
}

} // namespace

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

namespace {

// Of the text itself, which can be wider than its lines when these do not break.
QRectF coveredByText(const Box &box)
{
    QRectF covered({0, 0}, box.rect.size());
    if (!box.parent->style.wrapsText) {
        for (int i = 0; i < box.text->lineCount(); ++i) {
            // Without text, a line is still in the middle of the width it was measured with.
            if (box.text->lineAt(i).textLength() == 0) {
                continue;
            }
            const QRectF line = box.text->lineAt(i).naturalTextRect();
            covered.setLeft(std::min(covered.left(), line.left()));
            covered.setRight(std::max(covered.right(), line.right()));
        }
    }
    return covered;
}

// Everything inside has its place by now.
void measureContent(Box &box)
{
    const QRectF own({0, 0}, box.rect.size());
    if (box.text) {
        box.covered = coveredByText(box);
        return;
    }
    QRectF inside;
    for (const auto &child : box.children) {
        const Position position = child->style.position;
        const bool counts = child->style.display != Display::None && position != Position::Fixed
            && child->anchor == Box::Anchor::Positioned;
        if (counts) {
            inside |= child->covered.translated(child->rect.topLeft());
        }
    }
    if (box.style.overflowX == Overflow::Visible) {
        box.cutsOff = false;
        box.covered = own | inside;
        return;
    }
    // Less than this comes from rounding.
    constexpr double visible = 0.5;
    const bool reachesOut = !own.adjusted(-visible, -visible, visible, visible).contains(own | inside);
    box.covered = own;
    box.cutsOff = reachesOut || box.style.scrolls();
    // As in browsers, the padding also follows what is wider than the box. The height has it already.
    const double padding = edgesOf(box, box.parent != nullptr ? box.parent->rect.width() : own.width()).right();
    const double width = inside.right() > own.right() + visible ? inside.right() + padding : own.width();
    const double height = inside.bottom() > own.bottom() + visible ? inside.bottom() : own.height();
    box.contentSize = {width, std::max(box.contentHeight, height)};
}

// A box that was only looked up last can still have its insides placed for another height.
void placeRest(Box &box)
{
    if (!box.text && !box.sharesLines && box.remembered.placedHeight != box.rect.height()) {
        placeInside(box, box.rect.width(), box.rect.height());
        box.remembered.placedHeight = box.rect.height();
    }
    // They can count from any box around this one, and only now all of those have their places.
    placeAbsoluteChildren(box);
    for (const auto &child : box.children) {
        // Such as the list of a <select> that is not open.
        if (child->text || child->style.display != Display::None) {
            placeRest(*child);
        }
    }
    measureContent(box);
}

} // namespace

Box::Box() = default;
Box::~Box() = default;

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

QTextOption textOption(const ComputedStyle &style)
{
    QTextOption option(style.textAlignment);
    const bool breaksAnywhere = style.wordBreak == WordBreak::BreakAll;
    const bool keepsWords = style.wordBreak == WordBreak::KeepAll || !style.breaksLongWords;
    option.setWrapMode(!style.wrapsText     ? QTextOption::NoWrap
                           : breaksAnywhere ? QTextOption::WrapAnywhere
                           : keepsWords     ? QTextOption::WordWrap
                                            : QTextOption::WrapAtWordBoundaryOrAnywhere);
    if (style.spaces == Spaces::Preserve) {
        constexpr int spacesInTab = 8;
        option.setTabStopDistance(spacesInTab * QFontMetricsF(style.font).horizontalAdvance(u' '));
    }
    return option;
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

double onPixels(double value, double pixelRatio)
{
    return std::round(value * pixelRatio) / pixelRatio;
}

QPointF onPixels(QPointF point, double pixelRatio)
{
    return {onPixels(point.x(), pixelRatio), onPixels(point.y(), pixelRatio)};
}

QRectF drawnRectOf(const Box &box, double pixelRatio)
{
    QPointF around;
    for (const Box *outer = box.parent; outer != nullptr; outer = outer->parent) {
        around += outer->rect.topLeft();
    }
    const QPointF start = onPixels(around + box.rect.topLeft(), pixelRatio);
    const QPointF end = onPixels(around + box.rect.bottomRight(), pixelRatio);
    return QRectF(start, end).translated(-onPixels(around, pixelRatio));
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
        stamp = qHashMulti(stamp, child->text->text(), child->rect.x(), child->rect.y(), child->selected.start,
                           child->selected.end);
        for (int i = 0; i < child->text->lineCount(); ++i) {
            const QTextLine line = child->text->lineAt(i);
            stamp = qHashMulti(stamp, line.textStart(), line.naturalTextRect().x(), line.y());
        }
    }
    return stamp;
}

namespace {

bool isAddedBreak(const Box &text, qsizetype shown, qsizetype written)
{
    return text.text->text().at(shown) == QChar::LineSeparator
        && (written >= text.fullText.size() || text.fullText.at(written) != QChar::LineSeparator);
}

} // namespace

qsizetype writtenLetter(const Box &text, qsizetype shown)
{
    qsizetype written = 0;
    for (qsizetype i = 0; i < shown; ++i) {
        written += isAddedBreak(text, i, written) ? 0 : 1;
    }
    return std::min(written, text.fullText.size());
}

qsizetype shownLetter(const Box &text, qsizetype written)
{
    qsizetype shown = 0;
    for (qsizetype i = 0; i < written && shown < text.text->text().size(); ++shown) {
        i += isAddedBreak(text, shown, i) ? 0 : 1;
    }
    return shown;
}

QSizeF innerSizeOf(const Box &box)
{
    const QMarginsF edges = edgesOf(box, box.parent != nullptr ? box.parent->rect.width() : 0);
    return box.rect.marginsRemoved(edges).size();
}

// What was worked out for the box is wrong now, and so is everything around it. Boxes beside and inside it keep theirs.
void forgetLayout(Box &box)
{
    for (Box *changed = &box; changed != nullptr; changed = changed->parent) {
        changed->remembered = {};
        changed->inlineTexts.clear();
        changed->knowsInlineText = false;
    }
}

void layoutBox(Box &box, QSizeF size)
{
    box.rect.moveTopLeft({0, 0});
    place(box, size.width(), size.height());
    placeRest(box);
}

void layoutInside(Box &box)
{
    box.remembered.placedHeight.reset();
    box.remembered.placedWidth = box.rect.width();
    placeRest(box);
}

} // namespace ao::ui
