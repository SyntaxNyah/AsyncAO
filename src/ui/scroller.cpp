// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/scroller.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// How much is drawn around the visible part, in sizes of the area.
constexpr double margin = 0.5;
constexpr double longestStep = margin / 2;

} // namespace

Scroller::Scroller(Node &area)
    : m_area(area.box), m_content(new ElementItem(area.item)), m_down(*area.box, Qt::Vertical),
      m_across(*area.box, Qt::Horizontal)
{
    area.scrolledContent = m_content;
    if (area.element->attributes.contains("stays-at-end"_L1)) {
        m_down.stayAtEnd();
    }
}

Qt::Orientations Scroller::directions() const
{
    Qt::Orientations directions;
    directions.setFlag(Qt::Vertical, m_down.farthest() > 0);
    directions.setFlag(Qt::Horizontal, m_across.farthest() > 0);
    return directions;
}

void Scroller::scrollBy(QPointF distance, ScreenTime now)
{
    m_down.scrollBy(distance.y(), now);
    m_across.scrollBy(distance.x(), now);
}

void Scroller::reveal(const QRectF &part, ScreenTime now)
{
    m_down.reveal(part.top(), part.bottom(), now);
    m_across.reveal(part.left(), part.right(), now);
}

void Scroller::jumpTo(QPointF position)
{
    m_down.jumpTo(position.y());
    m_across.jumpTo(position.x());
    place();
}

bool Scroller::advance(ScreenTime now)
{
    m_down.advance(now);
    m_across.advance(now);
    place();
    return isMoving();
}

void Scroller::sizeThumbs()
{
    m_down.sizeThumb();
    m_across.sizeThumb();
}

void Scroller::onLayoutChanged(const NodeList &nodes, const std::vector<const Node *> &pinned)
{
    forgetElements();
    for (const Node *node : pinned) {
        const Box &box = *node->box;
        if (box.style.position == Position::Fixed) {
            Fixed fixed{.box = &box, .item = node->item};
            for (const Box *around = box.parent; around != nullptr; around = around->parent) {
                if (const Node *area = nodes.find(around); area->scroller != nullptr) {
                    fixed.around.push_back(area->scroller.get());
                }
            }
            if (std::ranges::contains(fixed.around, this)) {
                m_fixed.push_back(std::move(fixed));
            }
        }
        if (box.style.position != Position::Sticky) {
            continue;
        }
        double top = box.rect.top();
        const Box *around = box.parent;
        for (; around != nullptr && around != m_area; around = around->parent) {
            top += around->rect.top();
        }
        if (around == nullptr) {
            // It is outside the area, where nothing scrolls.
            continue;
        }
        const double end = box.parent != nullptr ? box.parent->rect.height() : 0;
        const double room = std::max(0.0, end - box.rect.bottom());
        m_stickies.push_back({.box = &box, .item = node->item, .top = top, .room = room});
    }
    m_down.stayInRange();
    m_across.stayInRange();
    place();
}

QPointF Scroller::shownPosition() const
{
    return onPixels(position(), pixelRatioOf(*m_content));
}

void Scroller::place()
{
    const double pixelRatio = pixelRatioOf(*m_content);
    const QPointF position = shownPosition();
    m_content->setPosition(-position);
    for (const Sticky &sticky : m_stickies) {
        const double edge = position.y() + sticky.box->style.inset.top.resolveOrZero(m_area->rect.height());
        const double offset = std::clamp(edge - sticky.top, 0.0, sticky.room);
        sticky.item->setPosition(drawnRectOf(*sticky.box, pixelRatio).topLeft()
                                 + QPointF(0, onPixels(offset, pixelRatio)));
    }
    for (const Fixed &fixed : m_fixed) {
        QPointF scrolled;
        for (const Scroller *scroller : fixed.around) {
            scrolled += scroller->shownPosition();
        }
        fixed.item->setPosition(drawnRectOf(*fixed.box, pixelRatio).topLeft() + scrolled);
    }
    m_down.placeScrollbar(pixelRatio);
    m_across.placeScrollbar(pixelRatio);
}

double Scroller::distanceOf(const QRectF &part) const
{
    const QRectF shown(position(), m_area->rect.size());
    const double down = std::max(shown.top() - part.bottom(), part.top() - shown.bottom());
    const double across = std::max(shown.left() - part.right(), part.left() - shown.right());
    return std::max({0.0, down / std::max(1.0, shown.height()), across / std::max(1.0, shown.width())});
}

QRectF Scroller::startCulling(const QRectF &visible)
{
    m_culledAt = position();
    const QSizeF size = m_area->rect.size();
    const QRectF shown = visible & QRectF({0, 0}, size);
    const double across = size.width() * margin;
    const double down = size.height() * margin;
    return shown.isEmpty() ? QRectF() : shown.translated(m_culledAt).adjusted(-across, -down, across, down);
}

bool Scroller::needsCulling() const
{
    const QPointF moved = position() - m_culledAt;
    const QSizeF longest = m_area->rect.size() * longestStep;
    return std::abs(moved.x()) > longest.width() || std::abs(moved.y()) > longest.height();
}

} // namespace ao::ui
