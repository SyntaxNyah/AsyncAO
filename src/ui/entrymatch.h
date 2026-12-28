// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/theme.h"

#include <QList>

#include <optional>
#include <vector>

namespace ao::ui {

// Finds out which entries of a list are still there, so that those keep their elements wherever they moved to. For
// every new entry, this is the place of the same one among the old; they come in the same order as before, and as many
// of them as possible.
[[nodiscard]] std::vector<std::optional<std::size_t>> matchEntries(const QList<Model::Entry> &before,
                                                                   const QList<Model::Entry> &after);

} // namespace ao::ui
