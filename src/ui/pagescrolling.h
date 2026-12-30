// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/page.h"
#include "ui/scroller.h"

#include <vector>

namespace ao::ui {

// Everything on a page that scrolls. The first area that is no list is the main one, which the keyboard and the wheel
// move wherever the mouse is.
class PageScrolling
{
public:
    explicit PageScrolling(Page &page) : m_page(page) { }
    ~PageScrolling() = default;
    Q_DISABLE_COPY_MOVE(PageScrolling)

    void add(Node &node);
    // The track or the thumb of what scrolls.
    void addScrollbar(Node &node, Node &part);

    // These two move the main area.
    void scrollBy(QPointF distance);
    void scrollByLines(QPointF lines);
    // How far down the main area goes.
    [[nodiscard]] double farthest() const { return m_main != nullptr ? m_main->down().farthest() : 0; }
    // Scrolls whatever is around the item until it is in view.
    void reveal(const ElementItem &item);

    // After a layout, before and after the elements are shown.
    void sizeThumbs();
    void onLayoutChanged();
    struct Advanced
    {
        bool hasScrolled = false;
        bool isMoving = false;
    };
    [[nodiscard]] Advanced advance(ScreenTime time);
    // After something moved without the page being scrolled.
    void placeMain();
    // Where something scrolled far enough, other elements are drawn from now on. Returns whether that is so anywhere.
    [[nodiscard]] bool cull();

    // To be called before these are deleted.
    void forget(const NodeSet &gone);

private:
    [[nodiscard]] Scroller *scrollerAround(const ElementItem &item) const;

    Page &m_page;
    std::vector<Node *> m_scrolling;
    Scroller *m_main = nullptr;
};

} // namespace ao::ui
