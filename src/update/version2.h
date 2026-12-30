// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

namespace ao::update {

// Where AsyncAO 2 goes, next to this program.
inline constexpr QLatin1StringView version2FolderName{"asyncao-2"};

struct Version2Remains
{
    // Where AsyncAO 2 installed this program over itself. Empty where it cannot.
    QString folder;
    // This program's file, which had the same name in AsyncAO 2.
    QString program;
};

// Moves AsyncAO 2 with all of its files into a folder of its own, where it can still be started. Nothing is deleted.
// Its settings and downloads outside of the program's folder stay, because it looks for them there. What is in use
// stays for the next start.
void keepVersion2(const Version2Remains &remains);

} // namespace ao::update
