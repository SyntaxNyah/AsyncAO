// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "stage/preparedmessage.h"

#include <QHash>
#include <QString>

#include <optional>

namespace ao::app {

// The chatbox that a character brings, as the theme gets it: places and sizes in percent of what is around them, and
// colors. None of them is empty but the picture when the theme's own chatbox shows, because styles cannot be.
[[nodiscard]] QHash<QString, QString> chatboxValues(const std::optional<stage::PreparedChatbox> &chatbox);

} // namespace ao::app
