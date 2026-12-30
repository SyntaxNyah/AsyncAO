// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/inlinetext.h"

#include "ui/markup.h"

#include <QFontMetricsF>
#include <QTextCharFormat>
#include <QTextLine>

#include <algorithm>
#include <cmath>
#include <ranges>
#include <utility>

namespace ao::ui {

namespace {

// Lines break before and after this letter, and never beside a no-break space.
constexpr QChar breakingLetter(0x2014);
constexpr QChar zeroWidthSpace(0x200B);
constexpr QChar dots(0x2026);

bool isInline(const Box &box)
{
    return !box.text && box.style.display == Display::Inline;
}

constexpr bool isBreak(QChar letter)
{
    return letter == QChar::LineSeparator;
}

// How far a box is raised above the baseline of the text around it.
double raisedBy(const Box &box, const ComputedStyle &around)
{
    // As far as browsers do it, in sizes of the font around it.
    constexpr double superscript = 1.0 / 3;
    constexpr double subscript = -0.2;
    const VerticalAlign &align = box.style.verticalAlign;
    const double size = around.font.pixelSize();
    const QFontMetricsF outer(around.font);
    const QFontMetricsF inner(box.style.font);
    switch (align.kind) {
    case VerticalAlign::Kind::Super:
        return size * superscript;
    case VerticalAlign::Kind::Sub:
        return size * subscript;
    case VerticalAlign::Kind::Length:
        return align.length.resolveOrZero(lineHeightOf(box.style));
    case VerticalAlign::Kind::Top:
        return outer.ascent() - inner.ascent();
    case VerticalAlign::Kind::Bottom:
        return inner.descent() - outer.descent();
    case VerticalAlign::Kind::Middle:
        return (outer.xHeight() / 2) - ((inner.ascent() - inner.descent()) / 2);
    case VerticalAlign::Kind::Baseline:
        break;
    }
    return 0;
}

// The same for a box that stands in the line like a letter. The height is that of the box with its margins.
double raisedBy(const Box &box, const ComputedStyle &around, double height, double baseline)
{
    const QFontMetricsF outer(around.font);
    switch (box.style.verticalAlign.kind) {
    case VerticalAlign::Kind::Top:
        return outer.ascent() - baseline;
    case VerticalAlign::Kind::Bottom:
        return height - baseline - outer.descent();
    case VerticalAlign::Kind::Middle:
        return ((outer.xHeight() + height) / 2) - baseline;
    default:
        return raisedBy(box, around);
    }
}

struct Standing
{
    double height = 0;
    double baseline = 0;
};

// Of a box that was placed already, with its margins.
Standing standingOf(const Box &box, double containerWidth)
{
    const QMarginsF margin = marginOf(box, containerWidth);
    const double height = box.rect.height() + vertical(margin);
    const auto baseline = firstBaseline(box);
    return {.height = height, .baseline = baseline ? margin.top() + *baseline : height};
}

// Its text and that of everything inside gets drawn from its own lines again.
void leaveLines(Box &box)
{
    if (!std::exchange(box.sharesLines, false)) {
        return;
    }
    box.fragments.clear();
    if (box.text) {
        box.text->setText(box.fullText);
        box.text->setTextOption(textOption(box.parent->style));
        box.remembered = {};
    }
    for (const auto &child : box.children) {
        leaveLines(*child);
    }
}

} // namespace

InlineText::InlineText(Box &container, std::size_t first, std::size_t count)
    : m_container(&container), m_first(first), m_count(count)
{
    m_paragraph.parent = &container;
    m_paragraph.inlineText = this;
}

// ---- The whole text

void InlineText::collect(double width)
{
    m_text.clear();
    m_formats.clear();
    m_pieces.clear();
    m_hasWaitingSpace = false;
    for (std::size_t i = m_first; i < m_first + m_count; ++i) {
        collectChild(*m_container->children.at(i), width, 0);
    }
    m_layout.setText(m_text);
    m_layout.setFont(m_container->style.font);
    m_layout.setFormats(m_formats);
    m_layout.setTextOption(textOption(m_container->style));
}

void InlineText::collectChild(Box &child, double width, double raised)
{
    if (child.text) {
        collectText(child, raised);
    } else if (!isInFlow(child)) {
        return;
    } else if (isInline(child)) {
        collectElement(child, width, raised + raisedBy(child, child.parent->style));
    } else {
        collectOther(child, width, raised);
    }
}

void InlineText::addWaitingSpace()
{
    if (std::exchange(m_hasWaitingSpace, false) && !m_text.isEmpty() && !m_text.endsWith(u' ')
        && !isBreak(m_text.back())) {
        m_text += u' ';
    }
}

void InlineText::addGap(QChar letter, double width, const ComputedStyle &style)
{
    QFont font = style.font;
    font.setWordSpacing(0);
    font.setLetterSpacing(QFont::AbsoluteSpacing, 0);
    font.setLetterSpacing(QFont::AbsoluteSpacing, width - QFontMetricsF(font).horizontalAdvance(letter));
    QTextCharFormat format;
    format.setFont(font);
    m_formats.append({.start = static_cast<int>(m_text.size()), .length = 1, .format = format});
    m_text += letter;
}

void InlineText::collectText(Box &box, double raised)
{
    box.sharesLines = true;
    const ComputedStyle &style = box.parent->style;
    const Element *element = box.element;
    const QString &written = element != nullptr ? element->asWritten : box.fullText;
    const bool collapses = style.spaces == Spaces::Collapse && !written.isEmpty();
    m_hasWaitingSpace = m_hasWaitingSpace || (element != nullptr && element->followsSpace)
        || (collapses && written.front().isSpace());
    if (box.fullText.isEmpty() || isBreak(box.fullText.front())) {
        m_hasWaitingSpace = m_hasWaitingSpace && box.fullText.isEmpty();
    }
    addWaitingSpace();
    Piece piece{.kind = Kind::Text, .box = &box, .start = m_text.size(), .raised = raised};
    m_text += box.fullText;
    piece.end = m_text.size();
    if (piece.end > piece.start) {
        QTextCharFormat format;
        format.setFont(style.font);
        m_formats.append({.start = static_cast<int>(piece.start),
                          .length = static_cast<int>(piece.end - piece.start),
                          .format = format});
    }
    m_pieces.push_back(piece);
    m_hasWaitingSpace = collapses && written.back().isSpace();
}

void InlineText::collectElement(Box &box, double width, double raised)
{
    box.sharesLines = true;
    const Element *element = box.generatedBox.isEmpty() ? box.element : nullptr;
    m_hasWaitingSpace = m_hasWaitingSpace || (element != nullptr && element->followsSpace);
    addWaitingSpace();
    const QMarginsF around = marginOf(box, width) + edgesOf(box, width);
    const std::size_t index = m_pieces.size();
    m_pieces.push_back({.kind = Kind::Element, .box = &box, .start = m_text.size(), .raised = raised});
    if (around.left() != 0) {
        addGap(QChar::Nbsp, around.left(), box.style);
    }
    for (const auto &child : box.children) {
        collectChild(*child, width, raised);
    }
    if (element != nullptr && element->endsInSpace) {
        m_hasWaitingSpace = true;
    }
    if (around.right() != 0) {
        addWaitingSpace();
        addGap(QChar::Nbsp, around.right(), box.style);
    }
    m_pieces.at(index).end = m_text.size();
}

void InlineText::collectOther(Box &box, double width, double raised)
{
    m_hasWaitingSpace = m_hasWaitingSpace || (box.element != nullptr && box.element->followsSpace);
    addWaitingSpace();
    const QMarginsF margin = marginOf(box, width);
    ui::place(box, fittingWidth(box, std::max(0.0, width - horizontal(margin))), std::nullopt);
    const Standing standing = standingOf(box, width);
    if (m_text.endsWith(breakingLetter)) {
        m_text += zeroWidthSpace;
    }
    const qsizetype start = m_text.size();
    addGap(breakingLetter, box.rect.width() + horizontal(margin), box.parent->style);
    m_pieces.push_back({.kind = Kind::Other,
                        .box = &box,
                        .start = start,
                        .end = m_text.size(),
                        .raised = raised + raisedBy(box, box.parent->style, standing.height, standing.baseline)});
}

NaturalWidths InlineText::measure()
{
    m_placedHeight.reset();
    collect(unlimitedWidth);
    const ComputedStyle &style = m_container->style;
    const double indent = style.textIndent.resolveOrZero(0);
    breakLines(m_layout, unlimitedWidth, 0, 0);
    double preferred = 0;
    for (int i = 0; i < m_layout.lineCount(); ++i) {
        preferred = std::max(preferred, m_layout.lineAt(i).naturalTextWidth() + (i == 0 ? indent : 0));
    }
    preferred = roundedUp(preferred);
    return {.preferred = preferred, .smallest = style.wrapsText ? roundedUp(m_layout.minimumWidth()) : preferred};
}

// ---- Lines

qsizetype InlineText::shownEnd(double width, double indent)
{
    const ComputedStyle &style = m_container->style;
    if (m_layout.lineCount() == 0) {
        return m_text.size();
    }
    const int lastLine = m_layout.lineCount() - 1;
    const QTextLine last = m_layout.lineAt(lastLine);
    const bool hasMore = last.textStart() + last.textLength() < m_text.size();
    const bool isTooWide = style.endsInDots && !style.wrapsText && last.naturalTextWidth() > width + tolerance;
    if (!hasMore && !isTooWide) {
        return m_text.size();
    }
    const double room = width - (lastLine == 0 ? indent : 0) - QFontMetricsF(style.font).horizontalAdvance(dots);
    qsizetype end = last.textStart() + last.textLength();
    while (end > last.textStart() + 1
           && last.cursorToX(static_cast<int>(end)) - last.cursorToX(last.textStart()) > room) {
        --end;
    }
    while (end > last.textStart() + 1 && (m_text.at(end - 1).isSpace() || isBreak(m_text.at(end - 1)))) {
        --end;
    }
    return end;
}

InlineText::LineHeight InlineText::heightOf(qsizetype start, qsizetype end) const
{
    const auto standing = [](const ComputedStyle &style) {
        const double baseline = baselineOf(style);
        return LineHeight{.above = baseline, .below = lineHeightOf(style) - baseline};
    };
    LineHeight height = standing(m_container->style);
    for (const Piece &piece : m_pieces) {
        if (piece.start >= end || piece.end <= start) {
            continue;
        }
        LineHeight pieceHeight;
        if (piece.kind == Kind::Other) {
            const Standing box = standingOf(*piece.box, m_paragraph.rect.width());
            pieceHeight = {.above = box.baseline, .below = box.height - box.baseline};
        } else {
            pieceHeight = standing(piece.kind == Kind::Text ? piece.box->parent->style : piece.box->style);
        }
        height.above = std::max(height.above, pieceHeight.above + piece.raised);
        height.below = std::max(height.below, pieceHeight.below - piece.raised);
    }
    return height;
}

// Whether another width leaves everything where it is: one line that starts on the left and fits both times.
bool InlineText::staysWith(double width) const
{
    const ComputedStyle &style = m_container->style;
    if (m_layout.lineCount() != 1 || style.textAlignment != Qt::AlignLeft || !style.textIndent.isFixed()) {
        return false;
    }
    const double used = m_layout.lineAt(0).x() + m_layout.lineAt(0).naturalTextWidth();
    const double before = m_paragraph.rect.width();
    return used <= std::min(width, before) && std::ranges::all_of(m_pieces, [width, before](const Piece &piece) {
               return piece.kind == Kind::Text
                   || (piece.kind == Kind::Element && piece.box->style.position == Position::Static
                       && marginOf(*piece.box, width) == marginOf(*piece.box, before)
                       && edgesOf(*piece.box, width) == edgesOf(*piece.box, before));
           });
}

double InlineText::layOut(double width)
{
    if (m_placedHeight && staysWith(width)) {
        m_paragraph.rect.setWidth(width);
        return *m_placedHeight;
    }
    collect(width);
    m_paragraph.rect.setWidth(width);
    const ComputedStyle &style = m_container->style;
    const double indent = style.textIndent.resolveOrZero(width);
    breakLines(m_layout, width, indent, style.mostLines);
    double usedWidth = width;
    // Long texts look the same either way, and are not worth the time.
    constexpr int mostBalancedLines = 10;
    if (style.balancesLines && m_layout.lineCount() > 1 && m_layout.lineCount() <= mostBalancedLines) {
        usedWidth = balancedWidth(m_layout, width, indent, style.mostLines);
    }
    const double left = shareOnTheLeft(style, width - usedWidth);
    const qsizetype shown = shownEnd(usedWidth, indent);

    std::vector<std::vector<Fragment>> fragments(m_pieces.size());
    double top = 0;
    for (int i = 0; i < m_layout.lineCount(); ++i) {
        QTextLine line = m_layout.lineAt(i);
        line.setPosition({left + (i == 0 ? indent : 0), 0});
        const qsizetype start = line.textStart();
        const qsizetype end = std::min<qsizetype>(shown, start + line.textLength());
        const LineHeight height = heightOf(start, std::max(end, start));
        const double baseline = top + height.above;
        if (i == 0) {
            m_baseline = baseline;
        }
        for (std::size_t j = 0; j < m_pieces.size(); ++j) {
            const Piece &piece = m_pieces.at(j);
            const qsizetype from = std::max(piece.start, start);
            const qsizetype to = std::min(piece.end, end);
            if (from >= to) {
                continue;
            }
            QString text = piece.kind == Kind::Text ? m_text.sliced(from, to - from) : QString();
            if (text.endsWith(QChar::LineSeparator)) {
                text.chop(1);
            }
            const double startX = line.cursorToX(static_cast<int>(from));
            const double endX = line.cursorToX(static_cast<int>(to));
            fragments.at(j).push_back({.text = text,
                                       .left = std::min(startX, endX),
                                       .baseline = baseline - piece.raised,
                                       .width = std::abs(endX - startX)});
        }
        top += height.above + height.below;
    }

    const auto isShown = [shown](const Piece &piece) { return piece.kind == Kind::Text && piece.start < shown; };
    const auto backwards = std::views::reverse(m_pieces);
    const auto lastText = std::ranges::find_if(backwards, isShown);
    for (std::size_t j = 0; j < m_pieces.size(); ++j) {
        Piece &piece = m_pieces.at(j);
        if (piece.kind == Kind::Text) {
            const bool endsInDots = shown < m_text.size() && lastText != backwards.end() && &piece == &*lastText;
            placeText(piece, fragments.at(j), endsInDots);
        } else {
            placeElement(piece, width, fragments.at(j));
        }
    }
    placeInParents();
    m_placedHeight = top;
    return top;
}

void InlineText::placeText(Piece &piece, const std::vector<Fragment> &fragments, bool endsInDots)
{
    const ComputedStyle &style = piece.box->parent->style;
    QTextLayout &layout = *piece.box->text;
    QStringList texts;
    piece.area = {};
    for (const Fragment &fragment : fragments) {
        texts.append(fragment.text);
        const QRectF area(fragment.left, fragment.baseline - baselineOf(style), fragment.width, lineHeightOf(style));
        piece.area = piece.area.isNull() ? area : piece.area.united(area);
    }
    QString text = texts.join(QChar::LineSeparator);
    if (endsInDots) {
        text += dots;
        piece.area.setRight(piece.area.right() + QFontMetricsF(style.font).horizontalAdvance(dots));
    }
    if (layout.text() != text) {
        layout.setText(text);
    }
    layout.setTextOption(QTextOption());
    layout.beginLayout();
    for (const Fragment &fragment : fragments) {
        QTextLine line = layout.createLine();
        if (!line.isValid()) {
            break;
        }
        line.setLineWidth(unlimitedWidth);
        line.setPosition(QPointF(fragment.left, fragment.baseline - line.ascent()) - piece.area.topLeft());
    }
    layout.endLayout();
}

void InlineText::placeElement(Piece &piece, double width, const std::vector<Fragment> &fragments)
{
    Box &box = *piece.box;
    const QMarginsF margin = marginOf(box, width);
    if (piece.kind == Kind::Other) {
        const Standing standing = standingOf(box, width);
        const Fragment at = fragments.empty() ? Fragment() : fragments.front();
        piece.area = QRectF({at.left + margin.left(), at.baseline - standing.baseline + margin.top()}, box.rect.size());
        return;
    }
    const QMarginsF edges = edgesOf(box, width);
    const QFontMetricsF metrics(box.style.font);
    const double ascent = std::round(metrics.ascent());
    const double height = ascent + std::round(metrics.descent()) + vertical(edges);
    QList<QRectF> areas;
    piece.area = {};
    for (const Fragment &fragment : fragments) {
        areas.append({fragment.left, fragment.baseline - ascent - edges.top(), fragment.width, height});
    }
    if (!areas.isEmpty()) {
        areas.first().adjust(margin.left(), 0, 0, 0);
        areas.last().adjust(0, 0, -margin.right(), 0);
        piece.area = areas.first();
    }
    for (const QRectF &area : std::as_const(areas)) {
        piece.area |= area;
    }
    box.fragments.clear();
    // With one part, that is the box itself.
    for (qsizetype i = 0; areas.size() > 1 && i < areas.size(); ++i) {
        box.fragments.append(areas.at(i).translated(-piece.area.topLeft()));
    }
    box.rect.setSize(piece.area.size());
    box.contentHeight = height;
}

// Only the outermost ones move with the paragraph.
void InlineText::placeInParents()
{
    std::vector<const Piece *> around;
    for (const Piece &piece : m_pieces) {
        while (!around.empty() && around.back()->box != piece.box->parent) {
            around.pop_back();
        }
        const QPointF origin = around.empty() ? QPointF() : around.back()->area.topLeft();
        const QPointF offset
            = piece.kind == Kind::Text ? QPointF() : relativeOffset(*piece.box, m_paragraph.rect.size());
        piece.box->rect = QRectF(piece.area.topLeft() - origin + offset, piece.area.size());
        if (piece.kind == Kind::Element) {
            around.push_back(&piece);
        }
    }
}

bool InlineText::hasSpaceBefore(const Box &text) const
{
    qsizetype before = 0;
    for (const Piece &piece : m_pieces) {
        if (piece.box == &text) {
            return QStringView(m_text).sliced(before, piece.start - before).contains(u' ');
        }
        if (piece.kind == Kind::Text) {
            before = piece.end;
        }
    }
    return false;
}

void InlineText::updateBoxPositions()
{
    for (const Piece &piece : m_pieces) {
        if (piece.box->parent == m_container) {
            const QPointF offset
                = piece.kind == Kind::Text ? QPointF() : relativeOffset(*piece.box, m_paragraph.rect.size());
            piece.box->rect.moveTopLeft(m_paragraph.rect.topLeft() + piece.area.topLeft() + offset);
        }
    }
}

const InlineText *inlineTextOf(const Box &text)
{
    if (!text.sharesLines) {
        return nullptr;
    }
    const Box *outermost = &text;
    while (outermost->parent->sharesLines) {
        outermost = outermost->parent;
    }
    const auto &children = outermost->parent->children;
    const auto foundChild = std::ranges::find(children, outermost, [](const auto &child) { return child.get(); });
    const auto index = static_cast<std::size_t>(foundChild - children.begin());
    const auto &texts = outermost->parent->inlineTexts;
    const auto found = std::ranges::find_if(texts, [index](const auto &lines) {
        return index >= lines->first() && index < lines->first() + lines->count();
    });
    return found != texts.end() ? found->get() : nullptr;
}

void findInlineText(Box &container)
{
    container.inlineTexts.clear();
    container.knowsInlineText = true;
    const auto &children = container.children;
    for (const auto &child : children) {
        leaveLines(*child);
    }
    if (container.style.display != Display::Block && container.style.display != Display::Inline) {
        return;
    }
    const auto standsInLine = [](const Box &box) { return box.text || box.style.standsInLine; };
    for (std::size_t i = 0; i < children.size(); ++i) {
        if (!standsInLine(*children.at(i)) || (!children.at(i)->text && !isInFlow(*children.at(i)))) {
            continue;
        }
        std::size_t end = i;
        std::size_t inFlow = 0;
        bool hasElement = false;
        for (std::size_t j = i; j < children.size(); ++j) {
            const Box &child = *children.at(j);
            if (!child.text && !isInFlow(child)) {
                continue;
            }
            if (!standsInLine(child)) {
                break;
            }
            hasElement = hasElement || !child.text;
            ++inFlow;
            end = j;
        }
        if (hasElement || inFlow > 1) {
            container.inlineTexts.push_back(std::make_unique<InlineText>(container, i, end - i + 1));
        }
        i = end;
    }
}

} // namespace ao::ui
