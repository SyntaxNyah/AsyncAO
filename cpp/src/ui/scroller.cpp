#include "ui/scroller.h"

#include "ui/controls.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

namespace {

constexpr ScreenTime scrollDuration{140};
constexpr double thumbWidth = 8;
constexpr double shortestThumb = 32;
constexpr double thumbOpacity = 0.25;
constexpr double usedThumbOpacity = 0.5;
// Easier to hit than the thumb is wide.
constexpr double trackWidth = 14;

} // namespace

Scroller::Scroller(Node &area)
    : m_area(area.box), m_culling(area), m_content(new ElementItem(area.item)), m_thumb(new ElementItem(area.item)),
      m_track(new ScrollTrack(area.item))
{
    area.scrolledContent = m_content;
    const Length radius{.isAuto = false, .pixels = thumbWidth / 2};
    m_thumbBox.style.radius = {.topLeft = radius, .topRight = radius, .bottomRight = radius, .bottomLeft = radius};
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
    const double top = m_thumbBox.rect.top();
    const bool isOnThumb = place >= top && place <= top + thumbHeight();
    m_grip = isOnThumb ? place - top : thumbHeight() / 2;
    dragTo(place, now);
}

void Scroller::dragTo(double place, ScreenTime now)
{
    const double room = m_area->rect.height() - thumbHeight();
    const double share = room > 0 ? (place - m_grip) / room : 0;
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
    m_stickies.clear();
    for (const auto &node : nodes) {
        const Box &box = *node->box;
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
    // Whole pixels keep the text sharp.
    const double position = std::round(m_position);
    m_content->setY(-position);
    for (const Sticky &sticky : m_stickies) {
        const double edge = position + sticky.box->style.inset.top.resolveOrZero(m_area->rect.height());
        const double offset = std::clamp(edge - sticky.top, 0.0, sticky.room);
        sticky.item->setPosition(sticky.box->rect.topLeft() + QPointF(0, offset));
    }
    placeThumb();
}

void Scroller::cull(const NodeList &nodes)
{
    m_culling.update(nodes, m_position);
}

bool Scroller::cullAfterScrolling(const NodeList &nodes)
{
    return m_culling.follow(nodes, m_position);
}

double Scroller::thumbHeight() const
{
    const double shown = m_area->rect.height();
    return std::max(shortestThumb, shown * shown / std::max(1.0, m_area->contentHeight));
}

void Scroller::placeThumb()
{
    const QSizeF area = m_area->rect.size();
    const double height = thumbHeight();
    const double share = farthest() > 0 ? m_position / farthest() : 0;
    m_thumbBox.rect = {area.width() - thumbWidth, share * (area.height() - height), thumbWidth, height};
    m_thumbBox.style.background = m_area->style.color;
    m_thumbBox.style.opacity = farthest() <= 0 ? 0 : m_track->isInUse() ? usedThumbOpacity : thumbOpacity;
    m_thumb->showOwnBox(m_thumbBox, m_thumbBox.rect.topLeft());
    m_thumb->setOpacity(m_thumbBox.style.opacity);
    m_track->setPosition({area.width() - trackWidth, 0});
    m_track->setSize({trackWidth, area.height()});
    m_track->setVisible(farthest() > 0);
}

} // namespace ao::ui
