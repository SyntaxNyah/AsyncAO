// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "demo/demofile.h"

#include <QHash>
#include <QString>

// Changes to many records at once. Each function returns the records that become different, by their place. Those that
// go stay without packets, so that all others keep their places. They read the packets, which takes time in long demos.
namespace ao::demo {

using Records = QHash<qsizetype, Record>;

// Everything said before this record goes. The background, the songs, the clocks and whatever else still counts there
// is there from the beginning.
[[nodiscard]] Records startingWith(const Script &script, qsizetype record);
// Everything behind it goes.
[[nodiscard]] Records endingWith(const Script &script, qsizetype record);
// The out-of-character chat goes. Everything else keeps its time.
[[nodiscard]] Records withoutOoc(const Script &script);
// All lines that show the same name as this record get another one; empty for that of the character.
[[nodiscard]] Records renamed(const Script &script, qsizetype record, const QString &name);

} // namespace ao::demo
