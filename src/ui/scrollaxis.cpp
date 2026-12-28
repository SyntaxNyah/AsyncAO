// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/scrollaxis.h"

#include <QEasingCurve>

#include <algorithm>
#include <cmath>

namespace ao::ui {

namespace {

constexpr ScreenTime scrollDuration{140};

} // namespace

double ScrollAxis::coordinateOf(QPointF place) const
{
    return m_orientation == Qt::Vertical ? place.y() : place.x();
}

double ScrollAxis::length(const QRectF &area) const
{
    return m_orientation == Qt::Vertical ? area.height() : area.width();
}

double ScrollAxis::farthest() const
{
    const ComputedStyle &style = m_area->style;
    const bool canScroll = (m_orientation == Qt::Vertical ? style.overflowY : style.overflowX) == Overflow::Scroll;
    const double whole = m_orientation == Qt::Vertical ? m_area->contentSize.height() : m_area->contentSize.width();
    return canScroll ? std::max(0.0, whole - shownLength()) : 0;
}

void ScrollAxis::scrollBy(double distance, ScreenTime now)
{
    m_start = m_position;
    m_target = std::clamp(m_target + distance, 0.0, farthest());
    m_startTime = now;
    m_isMoving = m_target != m_position;
}

void ScrollAxis::reveal(double start, double end, ScreenTime now)
{
    if (start < m_target) {
        scrollBy(start - m_target, now);
    } else if (end > m_target + shownLength()) {
        // The start matters more when it does not fit.
        scrollBy(std::min(start, end - shownLength()) - m_target, now);
    }
}

void ScrollAxis::jumpTo(double position)
{
    m_position = m_target = m_start = std::clamp(position, 0.0, farthest());
    m_isMoving = false;
}

void ScrollAxis::grab(QPointF place, ScreenTime now)
{
    const QRectF thumb = m_thumb != nullptr ? m_thumb->box->rect : QRectF();
    const double onThumb = coordinateOf(place) - start(thumb);
    const bool isOnThumb = onThumb >= 0 && onThumb <= length(thumb);
    m_grip = isOnThumb ? onThumb : length(thumb) / 2;
    dragTo(place, now);
}

void ScrollAxis::dragTo(QPointF place, ScreenTime now)
{
    const QRectF track = trackArea();
    const double room = length(track) - (m_thumb != nullptr ? length(m_thumb->box->rect) : 0);
    const double share = room > 0 ? (coordinateOf(place) - m_grip - start(track)) / room : 0;
    m_start = m_target = std::clamp(share, 0.0, 1.0) * farthest();
    m_startTime = now;
    m_isMoving = true;
}

void ScrollAxis::advance(ScreenTime now)
{
    if (!m_isMoving) {
        return;
    }
    const double share = std::clamp((now - m_startTime) / scrollDuration, 0.0, 1.0);
    // Fast at first, then slowing down into its place.
    static const QEasingCurve curve(QEasingCurve::OutCubic);
    m_position = between(m_start, m_target, curve.valueForProgress(share));
    m_isMoving = share < 1;
}

void ScrollAxis::stayInRange()
{
    const bool wasAtEnd = m_target >= m_lastFarthest;
    m_lastFarthest = farthest();
    if (m_staysAtEnd && wasAtEnd) {
        jumpTo(m_lastFarthest);
        return;
    }
    m_target = std::min(m_target, m_lastFarthest);
    m_position = std::min(m_position, m_lastFarthest);
}

QRectF ScrollAxis::trackArea() const
{
    return m_track != nullptr ? m_track->box->rect : QRectF({0, 0}, m_area->rect.size());
}

void ScrollAxis::sizeThumb()
{
    if (m_thumb == nullptr) {
        return;
    }
    // The layout gave it the least size that the theme allows.
    const double track = length(trackArea());
    const double shownShare = shownLength() / std::max(1.0, shownLength() + farthest());
    QRectF &thumb = m_thumb->box->rect;
    const double size = std::min(track, std::max(length(thumb), track * shownShare));
    if (m_orientation == Qt::Vertical) {
        thumb.setHeight(size);
    } else {
        thumb.setWidth(size);
    }
}

void ScrollAxis::placeScrollbar(double pixelRatio)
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
    QRectF &thumb = m_thumb->box->rect;
    const double share = farthest() > 0 ? m_position / farthest() : 0;
    const double place = start(track) + (share * (length(track) - length(thumb)));
    if (m_orientation == Qt::Vertical) {
        thumb.moveTop(place);
    } else {
        thumb.moveLeft(place);
    }
    // Only its place is another one, so it is not drawn again.
    m_thumb->shownRect = drawnRectOf(*m_thumb->box, pixelRatio);
    m_thumb->item->setPosition(m_thumb->shownRect.topLeft());
    m_thumb->item->setSize(m_thumb->shownRect.size());
    m_thumb->item->setVisible(hasTrack && isShown(m_thumb));
}

} // namespace ao::ui
