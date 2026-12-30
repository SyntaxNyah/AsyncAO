// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/nodelist.h"

namespace ao::ui {

// How far an element is scrolled in one direction, with the scrollbar that shows and changes it.
// Places are measured along that direction.
class ScrollAxis
{
public:
    ScrollAxis(const Box &area, Qt::Orientation orientation) : m_area(&area), m_orientation(orientation) { }

    [[nodiscard]] Qt::Orientation orientation() const { return m_orientation; }
    // How far it can be scrolled.
    [[nodiscard]] double farthest() const;
    [[nodiscard]] double position() const { return m_position; }
    // The size of the visible part.
    [[nodiscard]] double shownLength() const { return length(m_area->rect); }

    // What the theme makes of its scrollbar.
    void setTrack(Node &track) { m_track = &track; }
    void setThumb(Node &thumb) { m_thumb = &thumb; }

    void scrollBy(double distance, ScreenTime now);
    // Scrolls as far as it takes to see the part from start to end, in the coordinates of the content.
    void reveal(double start, double end, ScreenTime now);
    // Scrolls at once, without an animation.
    void jumpTo(double position);
    // The mouse was pressed at this place of the element. Next to the thumb, that brings the thumb there.
    void grab(QPointF place, ScreenTime now);
    // The thumb follows the mouse with the next frame.
    void dragTo(QPointF place, ScreenTime now);
    void advance(ScreenTime now);
    [[nodiscard]] bool isMoving() const { return m_isMoving; }

    // After a layout, which can leave less to scroll.
    void stayInRange();
    // When the view is at the end, it stays there when content is added.
    void stayAtEnd() { m_staysAtEnd = true; }
    // Makes the thumb as long as the part that is shown, after a layout and before anything is shown.
    void sizeThumb();
    void placeScrollbar(double pixelRatio);

private:
    [[nodiscard]] double coordinateOf(QPointF place) const;
    [[nodiscard]] double start(const QRectF &area) const { return coordinateOf(area.topLeft()); }
    [[nodiscard]] double length(const QRectF &area) const;
    // Where the thumb can be.
    [[nodiscard]] QRectF trackArea() const;

    const Box *m_area = nullptr;
    Qt::Orientation m_orientation = Qt::Vertical;
    Node *m_track = nullptr;
    Node *m_thumb = nullptr;
    // How far from the start of the thumb the mouse holds it.
    double m_grip = 0;

    double m_position = 0;
    double m_start = 0;
    double m_target = 0;
    ScreenTime m_startTime{0};
    bool m_isMoving = false;
    bool m_staysAtEnd = false;
    // After the last layout.
    double m_lastFarthest = 0;
};

} // namespace ao::ui
