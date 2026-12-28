// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

namespace ao::update {

// Where the player's files of AsyncAO 2 go, next to the program.
inline constexpr QLatin1StringView version2SavedFolderName{"asyncao-2-data"};

struct Version2Remains
{
    // Where AsyncAO 2 installed this program over itself. Empty where it cannot.
    QString folder;
    // This program's file, which had the same name in AsyncAO 2.
    QString program;
    // The folders AsyncAO 2 has outside of its own; empty when there is none.
    QString settings;
    QString cache;
    // The registry key that has the one of its notifications, and the name of that.
    QString registryParent;
    QString registryKey;
};

// Moves the settings, themes, logs, recordings and pictures of AsyncAO 2 into one folder, then deletes its libraries
// and downloads. Without its libraries next to the program nothing is touched, and what is in use stays for the next
// start.
void removeVersion2(const Version2Remains &remains);

} // namespace ao::update
