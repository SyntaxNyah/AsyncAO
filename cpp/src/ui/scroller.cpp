#include "ui/scroller.h"

#include <algorithm>

namespace ao::ui {

Scroller::Scroller(Node &area)
    : m_area(area.box), m_culling(area), m_content(new ElementItem(area.item)), m_down(*area.box, Qt::Vertical),
      m_across(*area.box, Qt::Horizontal)
{
    area.scrolledContent = m_content;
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

void Scroller::followLayout(const NodeList &nodes)
{
    forgetElements();
    for (const auto &node : nodes) {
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

void Scroller::place()
{
    const QPointF position = shownPosition();
    m_content->setPosition(-position);
    for (const Sticky &sticky : m_stickies) {
        const double edge = position.y() + sticky.box->style.inset.top.resolveOrZero(m_area->rect.height());
        const double offset = std::clamp(edge - sticky.top, 0.0, sticky.room);
        sticky.item->setPosition(sticky.box->rect.topLeft() + QPointF(0, offset));
    }
    for (const Fixed &fixed : m_fixed) {
        QPointF scrolled;
        for (const Scroller *scroller : fixed.around) {
            scrolled += scroller->shownPosition();
        }
        fixed.item->setPosition(fixed.box->rect.topLeft() + scrolled);
    }
    m_down.placeScrollbar();
    m_across.placeScrollbar();
}

double Scroller::distanceOf(const Box &box) const
{
    QPointF place;
    const Box *around = &box;
    for (; around != nullptr && around != m_area; around = around->parent) {
        place += around->rect.topLeft();
    }
    if (around == nullptr) {
        // It does not scroll with this area.
        return 0;
    }
    const QRectF shown(position(), m_area->rect.size());
    const QRectF wanted(place, box.rect.size());
    const double down = std::max(shown.top() - wanted.bottom(), wanted.top() - shown.bottom());
    const double across = std::max(shown.left() - wanted.right(), wanted.left() - shown.right());
    return std::max({0.0, down / std::max(1.0, shown.height()), across / std::max(1.0, shown.width())});
}

void Scroller::cull(const NodeList &nodes)
{
    m_culling.update(nodes, position());
}

bool Scroller::cullAfterScrolling(const NodeList &nodes)
{
    return m_culling.follow(nodes, position());
}

} // namespace ao::ui
