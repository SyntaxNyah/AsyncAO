// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/pageelements.h"

#include <cstddef>
#include <memory>

namespace ao::ui {

// Makes the elements of a page follow its model, and changes only what is different.
class PageUpdate
{
public:
    PageUpdate(Page &page, PageStyles &styles, PageElements &elements)
        : m_page(page), m_styles(styles), m_elements(elements)
    {
    }
    ~PageUpdate() = default;
    Q_DISABLE_COPY_MOVE(PageUpdate)

    // The elements were just filled in from the model.
    void start() { m_filledIn = m_page.model; }
    void applyModel();

private:
    void updateElement(Node &node, Element &fresh, ModelChanges &changes);
    [[nodiscard]] std::size_t updateRepeat(Node &node, std::size_t index, const Element &repeat, ModelChanges &changes);
    std::size_t updateEntry(Node &node, std::size_t index, std::size_t shownCount, Element &filled,
                            ModelChanges &changes);
    [[nodiscard]] std::unique_ptr<Element> complete(std::unique_ptr<Element> wanted) const;
    std::size_t updateChild(Node &node, std::size_t index, std::unique_ptr<Element> wanted, ModelChanges &changes,
                            std::size_t end);
    void updateUnfilled(Node &parent, Element &element, Box &box, Element &fresh);

    Page &m_page;
    PageStyles &m_styles;
    PageElements &m_elements;
    Model m_filledIn;
};

} // namespace ao::ui
