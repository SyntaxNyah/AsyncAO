#include "ui/scroller.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

namespace {

constexpr ScreenTime scrollDuration{140};

} // namespace

Scroller::Scroller(Node &area) : m_area(area.box), m_culling(area), m_content(new ElementItem(area.item))
{
    area.scrolledContent = m_content;
}

double Scroller::farthest() const
{
    return std::max(0.0, m_area->contentHeight - m_area->rect.height());
}

void Scroller::scrollBy(double distance, ScreenTime now)
{
    m_start = m_position;
    m_target = std::clamp(m_target + distance, 0.0, farthest());
    m_startTime = now;
    m_isMoving = true;
}

void Scroller::reveal(double top, double bottom, ScreenTime now)
{
    const double shown = m_area->rect.height();
    if (top < m_target) {
        scrollBy(top - m_target, now);
    } else if (bottom > m_target + shown) {
        scrollBy(bottom - shown - m_target, now);
    }
}

void Scroller::jumpTo(double position)
{
    m_position = m_target = m_start = std::clamp(position, 0.0, farthest());
    m_isMoving = false;
    place();
}

void Scroller::grab(double place, ScreenTime now)
{
    const QRectF thumb = m_thumb != nullptr ? m_thumb->box->rect : QRectF();
    const bool isOnThumb = place >= thumb.top() && place <= thumb.bottom();
    m_grip = isOnThumb ? place - thumb.top() : thumb.height() / 2;
    dragTo(place, now);
}

void Scroller::dragTo(double place, ScreenTime now)
{
    const QRectF track = trackArea();
    const double room = track.height() - (m_thumb != nullptr ? m_thumb->box->rect.height() : 0);
    const double share = room > 0 ? (place - m_grip - track.top()) / room : 0;
    m_start = m_target = std::clamp(share, 0.0, 1.0) * farthest();
    m_startTime = now;
    m_isMoving = true;
}

bool Scroller::advance(ScreenTime now)
{
    const double share = std::clamp((now - m_startTime) / scrollDuration, 0.0, 1.0);
    // Fast at first, then slowing down into its place.
    const double rest = 1 - share;
    m_position = between(m_start, m_target, 1 - (rest * rest * rest));
    m_isMoving = share < 1;
    place();
    return m_isMoving;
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
    m_target = std::min(m_target, farthest());
    m_position = std::min(m_position, farthest());
    place();
}

void Scroller::place()
{
    const double position = shownPosition();
    m_content->setY(-position);
    for (const Sticky &sticky : m_stickies) {
        const double edge = position + sticky.box->style.inset.top.resolveOrZero(m_area->rect.height());
        const double offset = std::clamp(edge - sticky.top, 0.0, sticky.room);
        sticky.item->setPosition(sticky.box->rect.topLeft() + QPointF(0, offset));
    }
    for (const Fixed &fixed : m_fixed) {
        double scrolled = 0;
        for (const Scroller *scroller : fixed.around) {
            scrolled += scroller->shownPosition();
        }
        fixed.item->setPosition(fixed.box->rect.topLeft() + QPointF(0, scrolled));
    }
    placeScrollbar();
}

double Scroller::shownPosition() const
{
    return std::round(m_position);
}

double Scroller::distanceOf(const Box &box) const
{
    double top = 0;
    const Box *around = &box;
    for (; around != nullptr && around != m_area; around = around->parent) {
        top += around->rect.top();
    }
    if (around == nullptr) {
        // It does not scroll with this area.
        return 0;
    }
    const double height = m_area->rect.height();
    const double above = m_position - (top + box.rect.height());
    const double below = top - (m_position + height);
    return std::max({0.0, above, below}) / std::max(1.0, height);
}

void Scroller::cull(const NodeList &nodes)
{
    m_culling.update(nodes, m_position);
}

bool Scroller::cullAfterScrolling(const NodeList &nodes)
{
    return m_culling.follow(nodes, m_position);
}

QRectF Scroller::trackArea() const
{
    return m_track != nullptr ? m_track->box->rect : QRectF({0, 0}, m_area->rect.size());
}

void Scroller::sizeThumb()
{
    if (m_thumb == nullptr) {
        return;
    }
    // The layout gave it the least height that the theme allows.
    const double track = trackArea().height();
    const double shownShare = m_area->rect.height() / std::max(1.0, m_area->contentHeight);
    QRectF &thumb = m_thumb->box->rect;
    thumb.setHeight(std::min(track, std::max(thumb.height(), track * shownShare)));
}

void Scroller::placeScrollbar()
{
    const auto isShown = [this](const Node *part) {
        const ComputedStyle &style = part->box->style;
        return farthest() > 0 && style.isVisible && style.display != Display::None;
    };
    const bool hasTrack = m_track != nullptr && isShown(m_track);
    if (m_track != nullptr) {
        m_track->item->setVisible(hasTrack);
    }
    if (m_thumb == nullptr) {
        return;
    }
    const QRectF track = trackArea();
    const double share = farthest() > 0 ? m_position / farthest() : 0;
    QRectF &thumb = m_thumb->box->rect;
    thumb.moveTop(track.top() + (share * (track.height() - thumb.height())));
    // Only its place is another one, so it is not drawn again.
    m_thumb->shownRect.moveTop(thumb.top());
    m_thumb->item->setPosition(thumb.topLeft());
    m_thumb->item->setVisible(hasTrack && isShown(m_thumb));
}

} // namespace ao::ui
