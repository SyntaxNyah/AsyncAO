// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/nodelist.h"

namespace ao::ui {

// Qt draws every item it knows, on screen or not. These tell the items out of view that they are not to be drawn: what
// lies outside the page, and in everything that scrolls what is far from the part that is shown.

// To be called when something changed its place or size.
void cullAll(const NodeList &nodes);
// After some elements changed their look, but none its place.
void cullLooks(const NodeList &nodes);
// After one of them scrolled.
void cullInside(const NodeList &nodes, Node &area);

// After only this one changed its look. What is around it counts as painted at least where it was before.
// Returns whether it reaches further than before.
[[nodiscard]] bool measurePaintedAgain(const NodeList &nodes, Node &node);

} // namespace ao::ui
