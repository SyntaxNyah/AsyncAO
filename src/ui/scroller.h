// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/nodelist.h"
#include "ui/scrollaxis.h"

#include <QQuickItem>

#include <vector>

namespace ao::ui {

// Scrolls what is inside an element in both directions, and keeps sticky and fixed elements in view.
class Scroller
{
public:
    explicit Scroller(Node &area);

    // The parent for the items that scroll.
    [[nodiscard]] QQuickItem *content() const { return m_content; }
    [[nodiscard]] ScrollAxis &axis(Qt::Orientation orientation)
    {
        return orientation == Qt::Vertical ? m_down : m_across;
    }
    [[nodiscard]] const ScrollAxis &down() const { return m_down; }
    // Where there is something to scroll.
    [[nodiscard]] Qt::Orientations directions() const;

    void scrollBy(QPointF distance, ScreenTime now);
    // Scrolls as far as it takes to see this part of the content.
    void reveal(const QRectF &part, ScreenTime now);
    // Scrolls at once, without an animation.
    void jumpTo(QPointF position);
    void jumpBy(QPointF distance) { jumpTo(position() + distance); }
    // Moves on to this time; true while it has not arrived.
    bool advance(ScreenTime now);
    [[nodiscard]] bool isMoving() const { return m_down.isMoving() || m_across.isMoving(); }

    // After a layout and before anything is shown.
    void sizeThumbs();
    // To be called before elements are removed.
    void forgetElements()
    {
        m_stickies.clear();
        m_fixed.clear();
    }
    // To be called after every layout, with every sticky and fixed element of the page.
    void onLayoutChanged(const NodeList &nodes, const std::vector<const Node *> &pinned);
    // Puts everything where the current position asks for.
    void place();
    // How far this part of the content is from what is shown, in sizes of the area; 0 when it is in view.
    [[nodiscard]] double distanceOf(const QRectF &part) const;
    // Takes the part of the area that is in view, and returns the part of the content to draw. That is more than what
    // is in view, so that not every step changes what is drawn.
    [[nodiscard]] QRectF startCulling(const QRectF &visible);
    // Whether it scrolled so far since then that this has to be done again.
    [[nodiscard]] bool needsCulling() const;

private:
    struct Sticky
    {
        const Box *box = nullptr;
        ElementItem *item = nullptr;
        // Where it is in the content, and how far down it can go within its parent.
        double top = 0;
        double room = 0;
    };

    struct Fixed
    {
        const Box *box = nullptr;
        ElementItem *item = nullptr;
        // Everything around it that scrolls, this one included.
        std::vector<const Scroller *> around{}; // NOLINT(readability-redundant-member-init)
    };

    [[nodiscard]] QPointF position() const { return {m_across.position(), m_down.position()}; }
    // Whole pixels keep the text sharp.
    [[nodiscard]] QPointF shownPosition() const;

    const Box *m_area = nullptr;
    // Where it was when it was last worked out what to draw.
    QPointF m_culledAt;
    // It belongs to the element's item.
    ElementItem *m_content = nullptr;
    ScrollAxis m_down;
    ScrollAxis m_across;
    std::vector<Sticky> m_stickies;
    std::vector<Fixed> m_fixed;
};

} // namespace ao::ui
