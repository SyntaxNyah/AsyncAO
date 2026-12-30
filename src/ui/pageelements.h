// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/pageassets.h"
#include "ui/pagecontrols.h"
#include "ui/pagescrolling.h"
#include "ui/pageselection.h"
#include "ui/pagestates.h"
#include "ui/pagestyles.h"

#include <QHash>
#include <QPointer>

#include <cstddef>
#include <memory>
#include <vector>

namespace ao::ui {

// Gives the elements of a page their boxes and items, and takes them away again.
class PageElements
{
public:
    PageElements(Page &page, PageStyles &styles, PageScrolling &scrolling, PageStates &states, PageControls &controls,
                 PageSelection &selection, const PageAssets &assets)
        : m_page(page), m_styles(styles), m_scrolling(scrolling), m_states(states), m_controls(controls),
          m_selection(selection), m_assets(assets)
    {
    }
    ~PageElements() = default;
    Q_DISABLE_COPY_MOVE(PageElements)

    // Builds the elements of the whole page.
    void build();
    void addChildren(Node &node, std::size_t index, std::vector<std::unique_ptr<Element>> added);
    void removeChildren(Node &node, std::size_t index, std::size_t count);
    // The indexes go up.
    void removeChildren(Node &node, const std::vector<std::size_t> &indexes);
    // Gives an element that only had its place everything else.
    void fillContent(Element &element, Box &box);
    // Takes that away. The box is replaced by one that only has its place.
    void clearContent(Element &element, Box &box);

    void applyAttributes(Node &node);
    void updatePlaceholder(Node &field);
    // Works out the styles that a change of the elements asks for.
    void restyleChanged();
    // Shows the item inside every element with this id, from now on.
    void embed(const QString &id, QQuickItem &item);

    // Removed elements only leave their parent at first. Whoever still knows one of these forgets it, and then
    // deleteRemoved() deletes everything that went at once.
    [[nodiscard]] NodeSet removed() const;
    void deleteRemoved(const NodeSet &gone);
    // Whatever items still announce while the screen is deleted, nobody listens any more.
    void letGoOfAll() const;

private:
    Node &addNode(Element &element, Box &box, QQuickItem *parentItem);
    // The element itself already has its node; this adds what is inside it.
    void addNodes(Node &node);
    // For the elements from the index up to the end, which are in their list already.
    void addBoxes(Node &node, std::size_t index, std::size_t end);
    std::size_t addUnfilled(Node &node, std::size_t index, std::size_t end);
    void insertChild(Node &node, std::size_t index);
    [[nodiscard]] static QQuickItem *itemFor(const Node &parent);
    void putInOrder(const Node &parent, const Node &added, std::size_t position);
    void addGeneratedBoxes(Node &node);
    void addGeneratedBox(Node &node, QStringView name);
    void addGeneratedBoxesInside(Node &node);
    void attachEmbedded(Node &node);
    void letGo(const Node &node) const;

    struct Removed
    {
        // Nothing when only what was inside goes.
        std::unique_ptr<Element> element;
        std::vector<std::unique_ptr<Element>> contents = {}; // NOLINT(readability-redundant-member-init)
        std::unique_ptr<Box> box;
    };

    Page &m_page;
    PageStyles &m_styles;
    PageScrolling &m_scrolling;
    PageStates &m_states;
    PageControls &m_controls;
    PageSelection &m_selection;
    const PageAssets &m_assets;
    std::vector<Removed> m_removed;
    // By the id of the element; attached whenever there is one.
    QHash<QString, QPointer<QQuickItem>> m_embedded;
};

// Where the box of an element inside is in the list. The search begins where it is as a rule, because a list can have
// thousands of them. Every element there has one.
[[nodiscard]] std::size_t indexOfBox(const Box &parent, const Element &element, std::size_t likely);

} // namespace ao::ui
