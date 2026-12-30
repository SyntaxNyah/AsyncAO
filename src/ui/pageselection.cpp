// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pageselection.h"

#include "ui/controls.h"
#include "ui/inlinetext.h"
#include "ui/scroller.h"

#include <QMouseEvent>
#include <QQuickWindow>
#include <QTextBoundaryFinder>

#include <algorithm>
#include <cmath>
#include <utility>

namespace ao::ui {

namespace {

// How far the value is outside of the range; negative before it.
double beyond(double value, double low, double high)
{
    return std::min(value - low, 0.0) + std::max(value - high, 0.0);
}

} // namespace

void PageSelection::connectNode(Node &node)
{
    connect(node.item, &ElementItem::pointerPressed, this, [this, &node](QPointF pointer) {
        if (node.item->selectsText()) {
            start(node, pointer);
        }
    });
    connect(node.item, &ElementItem::pointerMoved, this, [this, &node](QPointF pointer) {
        if (m_held == &node) {
            extendTo(pointer);
        }
    });
    connect(node.item, &ElementItem::textDoubleClicked, this,
            [this, &node](QPointF pointer) { selectWord(node, pointer); });
}

void PageSelection::start(Node &node, QPointF pointer)
{
    clear();
    m_scope = &node;
    while (Node *parent = m_page.nodes.find(m_scope->box->parent)) {
        if (!parent->box->style.selectsText) {
            break;
        }
        m_scope = parent;
    }
    const std::optional<TextPosition> place = textPositionAt(pointer);
    if (!place) {
        m_scope = nullptr;
        return;
    }
    m_from = *place;
    m_to = *place;
    m_held = &node;
    // A field keeps the keyboard, so that writing goes on.
    const QQuickItem *focused = m_page.screen.window()->activeFocusItem();
    if (focused == nullptr || !m_page.screen.isAncestorOf(focused)) {
        m_page.screen.forceActiveFocus(Qt::MouseFocusReason);
    }
}

void PageSelection::selectWord(Node &node, QPointF pointer)
{
    start(node, pointer);
    m_held = nullptr;
    if (m_scope == nullptr) {
        return;
    }
    const QString &words = m_from.text->fullText;
    QTextBoundaryFinder finder(QTextBoundaryFinder::Word, words);
    finder.setPosition(std::min(m_from.letter, std::max<qsizetype>(words.size() - 1, 0)));
    const qsizetype first = finder.isAtBoundary() ? finder.position() : finder.toPreviousBoundary();
    const qsizetype end = finder.toNextBoundary();
    select({.text = m_from.text, .letter = std::max<qsizetype>(first, 0)},
           {.text = m_from.text, .letter = end < 0 ? words.size() : end});
}

void PageSelection::extendTo(QPointF pointer)
{
    m_pointer = pointer;
    if (const std::optional<TextPosition> place = textPositionAt(pointer)) {
        select(m_from, *place);
    }
    m_page.requestFrame();
}

void PageSelection::select(const TextPosition &from, const TextPosition &to)
{
    const bool wasEmpty = isEmpty();
    m_from = from;
    m_to = to;
    update();
    if (!wasEmpty || isEmpty()) {
        return;
    }
    m_page.screen.window()->installEventFilter(this);
    // Only one thing is selected at a time.
    for (const auto &node : m_page.nodes) {
        if (node->editor != nullptr) {
            node->editor->deselectText();
        }
    }
}

void PageSelection::update()
{
    if (m_scope == nullptr) {
        return;
    }
    const std::vector<Text> texts = textsIn(*m_scope);
    const auto orderOf = [&texts](const TextPosition &place) {
        return std::pair(std::ranges::find(texts, place.text, &Text::box) - texts.begin(), place.letter);
    };
    const auto [first, last] = std::minmax({orderOf(m_from), orderOf(m_to)});
    if (std::cmp_greater_equal(last.first, texts.size())) {
        clear();
        return;
    }
    for (std::ptrdiff_t i = 0; std::cmp_less(i, texts.size()); ++i) {
        const Text &text = texts.at(static_cast<std::size_t>(i));
        const qsizetype size = text.box->fullText.size();
        Box::Selected selected;
        if (i >= first.first && i <= last.first) {
            selected = {.start = i == first.first ? std::min(first.second, size) : 0,
                        .end = i == last.first ? std::min(last.second, size) : size};
        }
        if (text.box->selected != selected) {
            text.box->selected = selected;
            m_changed.push_back(text.node);
        }
    }
    m_page.screen.polish();
}

void PageSelection::clear()
{
    if (m_scope == nullptr) {
        return;
    }
    for (const Text &text : textsIn(*m_scope)) {
        if (std::exchange(text.box->selected, {}) != Box::Selected()) {
            m_changed.push_back(text.node);
        }
    }
    m_scope = nullptr;
    m_held = nullptr;
    m_page.screen.polish();
}

bool PageSelection::isEmpty() const
{
    return m_scope == nullptr || (m_from.text == m_to.text && m_from.letter == m_to.letter);
}

QString PageSelection::text() const
{
    if (m_scope == nullptr) {
        return {};
    }
    QString text;
    const Box *before = nullptr;
    for (const auto &[node, box] : textsIn(*m_scope)) {
        const auto [start, end] = box->selected;
        if (start == end) {
            continue;
        }
        const InlineText *lines = inlineTextOf(*box);
        if (before != nullptr && (lines == nullptr || lines != inlineTextOf(*before))) {
            text += u'\n';
        } else if (before != nullptr && lines->hasSpaceBefore(*box)) {
            text += u' ';
        }
        text += box->fullText.sliced(start, end - start);
        before = box;
    }
    return text.replace(QChar::LineSeparator, u'\n');
}

std::vector<PageSelection::Text> PageSelection::textsIn(Node &scope) const
{
    std::vector<Text> texts;
    const auto add = [this, &texts](const auto &addInside, Node &node) -> void {
        const ComputedStyle &style = node.box->style;
        if (style.display == Display::None || !node.box->generatedBox.isEmpty()) {
            return;
        }
        for (const auto &child : node.box->children) {
            if (child->text && style.selectsText && style.isVisible) {
                texts.push_back({.node = &node, .box = child.get()});
            } else if (Node *inside = m_page.nodes.find(child.get())) {
                addInside(addInside, *inside);
            }
        }
    };
    add(add, scope);
    return texts;
}

// The letter that is nearest: first the line of text, then the place in it.
std::optional<PageSelection::TextPosition> PageSelection::textPositionAt(QPointF pointer) const
{
    QPointF point = m_page.screen.mapFromScene(pointer);
    if (const Node *area = scrollerAround(*m_scope)) {
        const QRectF shown = area->item->mapRectToItem(&m_page.screen, area->item->boundingRect());
        point
            = {std::clamp(point.x(), shown.left(), shown.right()), std::clamp(point.y(), shown.top(), shown.bottom())};
    }
    struct Line
    {
        const Text *text = nullptr;
        int number = 0;
        QRectF area;
    };
    const std::vector<Text> texts = textsIn(*m_scope);
    std::vector<Line> lines;
    for (const Text &text : texts) {
        if (text.node->isCulled) {
            continue;
        }
        for (int i = 0; i < text.box->text->lineCount(); ++i) {
            const QRectF area = text.box->text->lineAt(i).naturalTextRect().translated(text.box->rect.topLeft());
            lines.push_back({.text = &text, .number = i, .area = text.node->item->mapRectToItem(&m_page.screen, area)});
        }
    }
    if (lines.empty()) {
        return std::nullopt;
    }
    const auto distanceDown
        = [&point](const Line &line) { return std::abs(beyond(point.y(), line.area.top(), line.area.bottom())); };
    const auto distanceAcross
        = [&point](const Line &line) { return std::abs(beyond(point.x(), line.area.left(), line.area.right())); };
    // Smaller letters in the same line do not reach as far up and down.
    const QRectF row = std::ranges::min_element(lines, {}, distanceDown)->area;
    std::erase_if(lines, [&row](const Line &line) {
        const double middle = line.area.center().y();
        return (middle < row.top() || middle > row.bottom())
            && (row.center().y() < line.area.top() || row.center().y() > line.area.bottom());
    });
    const Line &nearest = *std::ranges::min_element(lines, {}, distanceAcross);
    const Box &text = *nearest.text->box;
    const double across = nearest.text->node->item->mapFromItem(&m_page.screen, point).x() - text.rect.x();
    return TextPosition{.text = &text,
                        .letter = writtenLetter(text, text.text->lineAt(nearest.number).xToCursor(across))};
}

Node *PageSelection::scrollerAround(const Node &node) const
{
    for (const Box *box = node.box; box != nullptr; box = box->parent) {
        if (Node *around = m_page.nodes.find(box); around != nullptr && around->scroller != nullptr) {
            return around;
        }
    }
    return nullptr;
}

bool PageSelection::advance(ScreenTime time)
{
    const ScreenTime passed = time - std::exchange(m_scrolledAt, time);
    if (m_held == nullptr || !m_held->item->isPressed()) {
        m_held = nullptr;
        return false;
    }
    const Node *area = scrollerAround(*m_held);
    if (area == nullptr) {
        return false;
    }
    const QPointF point = area->item->mapFromScene(m_pointer);
    const QPointF outside(beyond(point.x(), 0, area->item->width()), beyond(point.y(), 0, area->item->height()));
    if (outside.isNull()) {
        return false;
    }
    // The farther out the mouse is, the faster it goes. After a pause, the first step is a small one.
    constexpr double speed = 0.01;
    constexpr ScreenTime longestStep{50};
    area->scroller->jumpBy(outside * speed * std::min(passed, longestStep).count());
    extendTo(m_pointer);
    return true;
}

void PageSelection::forget(const NodeSet &gone)
{
    if (gone.contains(m_scope)) {
        clear();
    }
    if (gone.contains(m_held)) {
        m_held = nullptr;
    }
    std::erase_if(m_changed, [&gone](const Node *node) { return gone.contains(node); });
}

bool PageSelection::eventFilter(QObject *watched, QEvent *event)
{
    if (event->type() == QEvent::MouseButtonPress
        && static_cast<const QMouseEvent *>(event)->button() == Qt::LeftButton) {
        watched->removeEventFilter(this);
        clear();
    }
    return QObject::eventFilter(watched, event);
}

} // namespace ao::ui

#include "moc_pageselection.cpp"
