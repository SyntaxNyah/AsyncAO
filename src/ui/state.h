// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QFlags>

namespace ao::ui {

// What a player does with an element, as selectors name it.
enum class State {
    Hover = 1,
    Active = 2,
    Focus = 4,
    Checked = 8,
    Disabled = 16,
    Open = 32,
    // A text field without text.
    PlaceholderShown = 64,
    FocusVisible = 128,
    FocusWithin = 256,
};
Q_DECLARE_FLAGS(States, State)
Q_DECLARE_OPERATORS_FOR_FLAGS(States)

} // namespace ao::ui
