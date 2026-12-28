// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>

namespace ao::app {

// The folders below `folder`, first those that its sorting.txt names, in that order, then the others by name. Reads the
// disk.
[[nodiscard]] QStringList packagesIn(const QString &folder);

} // namespace ao::app
