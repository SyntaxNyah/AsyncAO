// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"
#include "courtroom/serverstate.h"
#include "ui/theme.h"

#include <QString>

#include <optional>

namespace ao::app {

// What the lists of several panels have in common.

// For an entry of a list that the server can replace while the player clicks it. The list has a number of its own.
[[nodiscard]] QString entryId(int list, qsizetype index);
// Nothing for an entry of an older list. The id can go on after another "-".
[[nodiscard]] std::optional<int> entryIndex(const QString &id, int list);

// As they are called everywhere; by their number when they have no name at all.
[[nodiscard]] QString shownName(const courtroom::PlayerInfo &player);
[[nodiscard]] QString shownName(const Room &room, int player);
// Everything that a player can be found by.
[[nodiscard]] QString searchedText(const courtroom::PlayerInfo &player);
// "id", "name", and what modules/face.html shows: "icon" and "initials".
[[nodiscard]] ui::Model::Entry playerEntry(const Room &room, const courtroom::PlayerInfo &player);

} // namespace ao::app
