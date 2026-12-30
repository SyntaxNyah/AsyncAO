// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"

#include <QList>
#include <QString>

namespace ao::app {

// What servers only name in their commands because the client has it: "person", "character" and "song".
[[nodiscard]] QList<courtroom::CommandValue> knownValues(const Room &room, const QString &list);

// The name that a server gives to a picture, for the name of a class; empty when it cannot be one.
[[nodiscard]] QString iconName(const QString &given);

} // namespace ao::app
