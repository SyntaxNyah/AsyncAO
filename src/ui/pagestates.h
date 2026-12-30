// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/pagescrolling.h"
#include "ui/pagestyles.h"
#include "ui/request.h"

#include <optional>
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

    void connectNode(Node &node);
    // Connects a generated box that the mouse can move, such as the thumb of a slider.
    void connectPart(Node &part);
    // Returns the preview= of the innermost element under the mouse when it is another one, and empty when there is
    // none.
    [[nodiscard]] std::optional<Argument> updateHover();
    // To be called before these are deleted.
    void forget(const NodeSet &gone);

private:
    [[nodiscard]] Argument previewUnderMouse() const;
    void onStatesChanged(Node &node, States states);
    void showFocusWithin(const Node &node, bool hasFocus);

    Page &m_page;
    PageStyles &m_styles;
    PageScrolling &m_scrolling;
    NodeSet m_underMouse;
    std::vector<const Node *> m_hovered;
    Argument m_pointedAt;
    // The mouse came to an element or left one.
    bool m_needsHover = false;
};

} // namespace ao::ui
