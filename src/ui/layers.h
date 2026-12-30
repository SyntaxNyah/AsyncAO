// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/nodelist.h"

namespace ao::ui {

// Decides which item draws which elements. An element is drawn by the nearest item around it that is a layer; it only
// becomes a layer itself when it fades, turns, sticks, scrolls or has an effect, or when it lies on one that does.
// To be called after places, looks, effects or culling changed.
void updateLayers(const NodeList &nodes);

} // namespace ao::ui
