// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>
#include <QUrl>

namespace ao::identity {

// What a server recognises a player by, for example to keep a banned one out. It stays the same for this computer and
// account, and every server gets another one, so that servers cannot compare them.
// Its value may never change, or bans and moderator notes no longer find anyone.
[[nodiscard]] QString hardwareIdFor(const QUrl &server);

// For tests: the same for a computer with these properties.
[[nodiscard]] QString hardwareIdFor(const QUrl &server, const QStringList &machine);

} // namespace ao::identity
