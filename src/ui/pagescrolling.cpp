// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pagescrolling.h"

#include "ui/culling.h"

#include <algorithm>

namespace ao::ui {

namespace {

// As in browsers, whatever the size of the letters.
constexpr double lineHeight = 100.0 / 3;

} // namespace

void PageScrolling::add(Node &node)
{
    node.scroller = std::make_unique<Scroller>(node);
    m_scrolling.push_back(&node);
    if (!node.isOverlay && m_main == nullptr && node.box->style.overflowY == Overflow::Scroll) {
        m_main = node.scroller.get();
        return;
    }
    QObject::connect(node.item, &ElementItem::scrolled, &m_page.screen, [this, &node](QPointF lines) {
        node.scroller->scrollBy(lines * lineHeight, m_page.now());
        m_page.requestFrame();
    });
}

void PageScrolling::addScrollbar(Node &node, Node &part)
{
    const QString &name = part.box->generatedBox;
    const bool isDown = name == scrollbarBox || name == scrollbarThumbBox;
    ScrollAxis &axis = node.scroller->axis(isDown ? Qt::Vertical : Qt::Horizontal);
    if (name == scrollbarBox || name == scrollbarXBox) {
        axis.setTrack(part);
    } else {
        axis.setThumb(part);
    }
    // Whoever writes keeps the keyboard.
    part.item->setTakesFocus(false);
    QObject::connect(part.item, &ElementItem::pointerPressed, &m_page.screen, [this, &node, &axis](QPointF position) {
        axis.grab(node.item->mapFromScene(position), m_page.now());
        m_page.requestFrame();
    });
    QObject::connect(part.item, &ElementItem::pointerMoved, &m_page.screen, [this, &node, &axis](QPointF position) {
        axis.dragTo(node.item->mapFromScene(position), m_page.now());
        m_page.requestFrame();
    });
}

void PageScrolling::scrollBy(QPointF distance)
{
    if (m_main != nullptr) {
        m_main->scrollBy(distance, m_page.now());
        m_page.requestFrame();
    }
}

void PageScrolling::scrollByLines(QPointF lines)
{
    scrollBy(lines * lineHeight);
}

// Whatever scrolls around the item, and nothing for an item that is not in an area that scrolls.
Scroller *PageScrolling::scrollerAround(const ElementItem &item) const
{
    const auto area = std::ranges::find_if(m_page.nodes, [&item](const auto &node) {
        return node->scroller != nullptr && node->scroller->content()->isAncestorOf(&item);
    });
    return area != m_page.nodes.end() ? (*area)->scroller.get() : nullptr;
}

void PageScrolling::reveal(const ElementItem &item)
{
    Scroller *scroller = scrollerAround(item);
    if (scroller == nullptr) {
        return;
    }
    const QRectF place = item.mapRectToItem(scroller->content(), QRectF({0, 0}, item.size()));
    scroller->reveal(place, m_page.now());
    m_page.requestFrame();
}

void PageScrolling::sizeThumbs()
{
    for (const Node *node : m_scrolling) {
        node->scroller->sizeThumbs();
    }
}

void PageScrolling::onLayoutChanged()
{
    std::vector<const Node *> pinned;
    for (const auto &node : m_page.nodes) {
        const Position position = node->box->style.position;
        if (position == Position::Sticky || position == Position::Fixed) {
            pinned.push_back(node.get());
        }
    }
    for (const Node *node : m_scrolling) {
        node->scroller->onLayoutChanged(m_page.nodes, pinned);
        if (node->scroller.get() != m_main) {
            node->item->setTakesScrolling(node->scroller->directions());
        }
    }
}

PageScrolling::Advanced PageScrolling::advance(ScreenTime time)
{
    Advanced result;
    for (const Node *node : m_scrolling) {
        if (node->scroller->isMoving()) {
            result.hasScrolled = true;
            result.isMoving = node->scroller->advance(time) || result.isMoving;
        }
    }
    return result;
}

void PageScrolling::placeMain()
{
    if (m_main != nullptr) {
        m_main->place();
    }
}

bool PageScrolling::cull()
{
    bool isAny = false;
    for (Node *node : m_scrolling) {
        if (!node->isCulled && node->scroller->needsCulling()) {
            cullInside(m_page.nodes, *node);
            isAny = true;
        }
    }
    return isAny;
}

void PageScrolling::forget(const NodeSet &gone)
{
    for (const Node *node : m_scrolling) {
        if (gone.contains(node) && node->scroller.get() == m_main) {
            m_main = nullptr;
        }
    }
    std::erase_if(m_scrolling, [&gone](const Node *node) { return gone.contains(node); });
}

} // namespace ao::ui
