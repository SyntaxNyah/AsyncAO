#pragma once

#include "ui/pagescrolling.h"
#include "ui/pagestyles.h"

#include <vector>

namespace ao::ui {

// Follows the mouse and the keyboard: which elements are hovered, pressed or focused, and what looks different then.
class PageStates
{
public:
    PageStates(Page &page, PageStyles &styles, PageScrolling &scrolling)
        : m_page(page), m_styles(styles), m_scrolling(scrolling)
    {
    }
    ~PageStates() = default;
    Q_DISABLE_COPY_MOVE(PageStates)

    void follow(Node &node);
    // For a generated box that the mouse can move.
    void followPart(Node &part);
    // Returns the actions of the elements that the mouse has left, and then of those it has come to.
    [[nodiscard]] QStringList updateHover();
    // To be called before these are deleted.
    void forget(const NodeSet &gone);

private:
    void onStatesChanged(Node &node, States states);
    void showFocusWithin(const Node &node, bool hasFocus);

    Page &m_page;
    PageStyles &m_styles;
    PageScrolling &m_scrolling;
    NodeSet m_underMouse;
    std::vector<const Node *> m_hovered;
    // The mouse came to an element or left one.
    bool m_needsHover = false;
};

} // namespace ao::ui
