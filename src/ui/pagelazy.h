// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/pageelements.h"

#include <QHash>

#include <vector>

namespace ao::ui {

class Scroller;

// The elements with the attribute "lazy". Those far from the view only have a box with their place.
class PageLazy
{
public:
    PageLazy(Page &page, PageStyles &styles, PageElements &elements)
        : m_page(page), m_styles(styles), m_elements(elements)
    {
    }
    ~PageLazy() = default;
    Q_DISABLE_COPY_MOVE(PageLazy)

    // Lists them again: clear(), and then addInside() for every element.
    void clear() { m_boxes.clear(); }
    void addInside(const Node &node);
    // Nothing when none of them has this id.
    [[nodiscard]] Box *find(const QString &id) const;

    struct Choice
    {
        std::vector<Box *> filled;
        std::vector<Box *> emptied;
        // Others are close as well and can wait for the next frame.
        bool hasMore = false;
    };
    // Those in view and a few around it are to be filled, and those far away emptied.
    [[nodiscard]] Choice choose() const;
    void fillContent(Box &box);
    void clearContent(Box &box);
    // Those that are not filled, for a new size of the window.
    void restyle();

private:
    struct ScrolledPlace
    {
        const Scroller *scroller = nullptr;
        // From what is scrolled there.
        QPointF offset;
    };
    // Where the inside of the box is in everything around it that scrolls.
    [[nodiscard]] std::vector<ScrolledPlace> scrolledPlacesOf(const Box &box) const;
    [[nodiscard]] bool canBeEmptied(const Box &box) const;
    [[nodiscard]] Element &elementOf(const Box &box) const;

    Page &m_page;
    PageStyles &m_styles;
    PageElements &m_elements;
    std::vector<Box *> m_boxes;
};

} // namespace ao::ui
