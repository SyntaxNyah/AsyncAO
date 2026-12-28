// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "timing/timesource.h"
#include "ui/movingpictures.h"
#include "ui/nodelist.h"
#include "ui/theme.h"

#include <memory>
#include <unordered_set>

namespace ao::ui {

// What the parts of a screen share: its elements, the values they show, and what is to be done before the next frame.
struct Page
{
    Page(QQuickItem &item, std::shared_ptr<const Theme> usedTheme, Model values, timing::TimeSource &usedTime);
    ~Page() = default;
    Q_DISABLE_COPY_MOVE(Page)

    [[nodiscard]] ScreenTime now() const { return time.now() - start; }
    void requestFrame() const;
    [[nodiscard]] Units units() const;
    // What @media rules ask about, as it is now.
    [[nodiscard]] MediaEnvironment environment() const;
    // The value of what the control is bound to.
    [[nodiscard]] QString valueOf(const Node &control) const;
    // The box that a rule or a control added to the element.
    [[nodiscard]] Node *partOf(const Node &node, QStringView generatedBox) const;
    void setText(Box &paragraph, const QString &text);

    // The items of all elements are inside this one.
    QQuickItem &screen;
    std::shared_ptr<const Theme> theme;
    timing::TimeSource &time;
    timing::Clock::time_point start = time.now();
    MovingPictures pictures;
    Model model;
    double zoom = 1;
    // While this is true, the mouse cannot move or resize anything.
    bool isLayoutLocked = false;
    // Declarations of variables that win over those of the theme.
    QString variables;
    std::unique_ptr<Element> content;
    std::unique_ptr<Box> rootBox;
    NodeList nodes;
    SiblingMatches siblingMatches;
    bool needsLayout = true;
    // The model is newer than the elements.
    bool needsRefresh = false;
    // Something else than the layout changed what is drawn.
    bool showsAgain = false;
};

using NodeSet = std::unordered_set<const Node *>;

// What a piece of text shows. Only the spaces of markup run together, so that "&nbsp;" keeps its place.
[[nodiscard]] QString shownText(const Element &text, const ComputedStyle &style);
[[nodiscard]] std::unique_ptr<Box> makeTextBox(const QString &text, const ComputedStyle &style);
// What stands in a box that a rule made: the text of ::before and ::after, or the placeholder of a field.
[[nodiscard]] QString generatedTextOf(const Node &node);

} // namespace ao::ui
