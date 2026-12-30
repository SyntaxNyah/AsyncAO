// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QDateTime>
#include <QString>

namespace ao::presence {

// What others see on the player's Discord profile below the program's name. Empty fields are left out.
struct Activity
{
    QString details;
    QString state;
    // Discord counts the time from here; nothing is counted when it is invalid.
    QDateTime start;

    bool operator==(const Activity &other) const = default;
};

} // namespace ao::presence
