#pragma once

#include "ui/nodelist.h"

namespace ao::ui {

// Finds out for every element which area it paints. A page that scrolls does it with its culling.
void measurePainted(const NodeList &nodes);

// Qt draws every item it knows, on screen or not. This tells the items inside a scroll area which of them to skip.
class Culling
{
public:
    explicit Culling(const Node &area) : m_area(area.box) { }

    // To be called when something inside the area changed its place or size.
    void update(const NodeList &nodes, double position);
    // Does nothing, and returns false, until the position is far enough from where it was last time.
    [[nodiscard]] bool follow(const NodeList &nodes, double position);

private:
    const Box *m_area = nullptr;
    double m_position = 0;
};

} // namespace ao::ui
