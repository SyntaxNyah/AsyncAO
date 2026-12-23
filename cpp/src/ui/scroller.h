#pragma once

#include "ui/culling.h"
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
    // Without moving there.
    void jumpTo(QPointF position);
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
    // To be called after every layout.
    void followLayout(const NodeList &nodes);
    // Puts everything where the current position asks for.
    void place();
    // How far something inside is from what is shown, in sizes of the area; 0 when it is in view.
    [[nodiscard]] double distanceOf(const Box &box) const;
    // Works out what is out of view, to be called when something inside changed its place.
    void cull(const NodeList &nodes);
    // The same after some elements changed their look, but none its place.
    void cullLooks(const NodeList &nodes) { m_culling.updateLooks(nodes); }
    // Only does so again after scrolling far enough, and returns whether it did.
    [[nodiscard]] bool cullAfterScrolling(const NodeList &nodes);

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
    [[nodiscard]] QPointF shownPosition() const { return {m_across.shownPosition(), m_down.shownPosition()}; }

    const Box *m_area = nullptr;
    Culling m_culling;
    // It belongs to the element's item.
    ElementItem *m_content = nullptr;
    ScrollAxis m_down;
    ScrollAxis m_across;
    std::vector<Sticky> m_stickies;
    std::vector<Fixed> m_fixed;
};

} // namespace ao::ui
