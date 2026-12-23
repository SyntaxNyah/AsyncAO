#pragma once

#include "ui/nodelist.h"

namespace ao::ui {

// Finds out for every element which area it paints. A page that scrolls does it with its culling.
void measurePainted(const NodeList &nodes);
// After only this one changed its look. What is around it counts as painted at least where it was before.
// Returns whether it reaches further than before.
[[nodiscard]] bool measurePaintedAgain(const NodeList &nodes, Node &node);

// Qt draws every item it knows, on screen or not. This tells the items inside a scroll area which of them to skip.
class Culling
{
public:
    explicit Culling(const Node &area) : m_area(area.box) { }

    // To be called when something inside the area changed its place or size.
    void update(const NodeList &nodes, double position);
    // Does nothing, and returns false, until the position is far enough from where it was last time.
    [[nodiscard]] bool follow(const NodeList &nodes, double position);
    // After some elements changed their look, but none its place.
    void updateLooks(const NodeList &nodes) { cullInside(nodes, *m_area, false); }

private:
    // Elements out of view stay so without a look at what is inside them, unless everything is asked for.
    void cullInside(const NodeList &nodes, const Box &box, bool isEverything);
    [[nodiscard]] QRectF visibleArea() const;

    const Box *m_area = nullptr;
    double m_position = 0;
};

} // namespace ao::ui
