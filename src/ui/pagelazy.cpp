// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pagelazy.h"

#include "ui/scroller.h"

#include <QQuickWindow>

#include <algorithm>
#include <ranges>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// What is inside a box with a height of its own changes nothing around it, so nothing there is worked out again.
class KeptLayout
{
public:
    explicit KeptLayout(const Box &box)
    {
        if (box.style.height.isAuto) {
            return;
        }
        for (Box *around = box.parent; around != nullptr; around = around->parent) {
            m_around.emplace_back(around, around->remembered);
        }
    }
    ~KeptLayout()
    {
        for (const auto &[box, remembered] : m_around) {
            box->remembered = remembered;
        }
    }
    Q_DISABLE_COPY_MOVE(KeptLayout)

private:
    std::vector<std::pair<Box *, Box::Remembered>> m_around;
};

} // namespace

void PageLazy::addInside(const Node &node)
{
    for (const auto &child : node.box->children) {
        if (child->element != nullptr && child->element->attributes.contains(u"lazy"_s)
            && child->generatedBox.isEmpty()) {
            m_boxes.push_back(child.get());
        }
    }
}

Box *PageLazy::find(const QString &id) const
{
    const auto found = std::ranges::find_if(m_boxes, [&id](const Box *box) { return box->element->id == id; });
    return found != m_boxes.end() ? *found : nullptr;
}

PageLazy::Choice PageLazy::choose() const
{
    // In heights of the page. What is this close is filled before it comes into view, a few in every frame.
    constexpr double close = 1.5;
    constexpr double viewsAhead = 4;
    constexpr std::size_t mostAhead = 8;
    Choice choice;
    std::vector<std::pair<double, Box *>> ahead;
    const Box *parent = nullptr;
    std::vector<ScrolledPlace> places;
    for (Box *box : m_boxes) {
        // They stand next to each other as a rule.
        if (box->parent != std::exchange(parent, box->parent)) {
            places = scrolledPlacesOf(*parent);
        }
        double distance = 0;
        for (const ScrolledPlace &place : places) {
            distance = std::max(distance, place.scroller->distanceOf(box->rect.translated(place.offset)));
        }
        if (!box->element->isUnfilled) {
            if (distance > viewsAhead && canBeEmptied(*box)) {
                choice.emptied.push_back(box);
            }
        } else if (distance <= 0) {
            choice.filled.push_back(box);
        } else if (distance < close) {
            ahead.emplace_back(distance, box);
        }
    }
    choice.hasMore = ahead.size() > mostAhead;
    const auto count = static_cast<std::ptrdiff_t>(std::min(ahead.size(), mostAhead));
    std::ranges::partial_sort(ahead, ahead.begin() + count, {}, &std::pair<double, Box *>::first);
    for (const auto &[distance, box] : ahead | std::views::take(count)) {
        choice.filled.push_back(box);
    }
    return choice;
}

std::vector<PageLazy::ScrolledPlace> PageLazy::scrolledPlacesOf(const Box &box) const
{
    std::vector<ScrolledPlace> places;
    QPointF offset;
    for (const Box *around = &box; around != nullptr; around = around->parent) {
        if (const Node *node = m_page.nodes.find(around); node != nullptr && node->scroller != nullptr) {
            places.push_back({.scroller = node->scroller.get(), .offset = offset});
        }
        offset += around->rect.topLeft();
    }
    return places;
}

// Without a height of its own it would shrink, and everything after it would jump.
bool PageLazy::canBeEmptied(const Box &box) const
{
    const Node *node = m_page.nodes.find(&box);
    const QQuickItem *focused = m_page.screen.window() != nullptr ? m_page.screen.window()->activeFocusItem() : nullptr;
    return node != nullptr && !box.style.height.isAuto && node->item != focused
        && (focused == nullptr || !node->item->isAncestorOf(focused));
}

void PageLazy::fillContent(Box &box)
{
    const KeptLayout kept(box);
    // The theme's element is the same one that the box already has.
    Element &element = elementOf(box);
    fillInLazy(element, m_page.model);
    m_page.siblingMatches.clear();
    m_elements.fillContent(element, box);
    if (m_page.theme->styles.looksInside()) {
        m_styles.changedInside(*m_page.nodes.find(&box));
        m_page.screen.polish();
    }
    // Which of the elements inside are the first and the last is only known now.
    m_styles.styleInside(box);
    layoutInside(box);
}

void PageLazy::clearContent(Box &box)
{
    const KeptLayout kept(box);
    m_elements.clearContent(elementOf(box), box);
    m_page.siblingMatches.clear();
}

void PageLazy::restyle()
{
    for (Box *box : m_boxes) {
        if (box->element->isUnfilled) {
            m_styles.styleUnfilled(*box);
        }
    }
}

Element &PageLazy::elementOf(const Box &box) const
{
    const auto &siblings = m_page.nodes.find(box.parent)->element->children;
    const auto found = std::ranges::find(siblings, box.element, [](const auto &element) { return element.get(); });
    return **found;
}

} // namespace ao::ui
