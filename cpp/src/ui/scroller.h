#pragma once

#include "ui/culling.h"
#include "ui/nodelist.h"

#include <QQuickItem>

#include <vector>

namespace ao::ui {

// Scrolls what is inside an element, keeps sticky elements in view, and shows how far it has come.
class Scroller
{
public:
    explicit Scroller(Node &area);

    // The parent for the items that scroll.
    [[nodiscard]] QQuickItem *content() const { return m_content; }
    [[nodiscard]] double farthest() const;
    // What the theme makes of its scrollbar.
    void setTrack(Node &track) { m_track = &track; }
    void setThumb(Node &thumb) { m_thumb = &thumb; }

    void scrollBy(double distance, ScreenTime now);
    // Scrolls as far as it takes to see the part from top to bottom, in the coordinates of the content.
    void reveal(double top, double bottom, ScreenTime now);
    // Without moving there.
    void jumpTo(double position);
    // The mouse was pressed at this place of the element. Next to the thumb, that brings the thumb there.
    void grab(double place, ScreenTime now);
    // The thumb follows the mouse with the next frame.
    void dragTo(double place, ScreenTime now);
    // Moves on to this time; true while it has not arrived.
    bool advance(ScreenTime now);
    [[nodiscard]] bool isMoving() const { return m_isMoving; }

    // Makes the thumb as long as the part that is shown, after a layout and before anything is shown.
    void sizeThumb();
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
    // How far something inside is from what is shown, in heights of the area; 0 when it is in view.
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

    // Whole pixels keep the text sharp.
    [[nodiscard]] double shownPosition() const;
    void placeScrollbar();
    // Where the thumb can be.
    [[nodiscard]] QRectF trackArea() const;

    const Box *m_area = nullptr;
    Culling m_culling;
    // It belongs to the element's item.
    ElementItem *m_content = nullptr;
    Node *m_track = nullptr;
    Node *m_thumb = nullptr;
    // How far below the top of the thumb the mouse holds it.
    double m_grip = 0;
    std::vector<Sticky> m_stickies;
    std::vector<Fixed> m_fixed;

    double m_position = 0;
    double m_start = 0;
    double m_target = 0;
    ScreenTime m_startTime{0};
    bool m_isMoving = false;
};

} // namespace ao::ui
