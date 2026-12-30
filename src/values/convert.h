// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QMetaType>
#include <QVariant>

#include <optional>

namespace ao::values {

// A value as another type, or nothing when it does not fit. Unlike QVariant's own conversion, it does not make true
// out of any text, 0 out of a word, or 2 out of 1.5. An enum is read by the names of its values.
[[nodiscard]] std::optional<QVariant> converted(const QVariant &value, QMetaType type);

// The whole number that the text is, or nothing for any other text.
[[nodiscard]] std::optional<int> numberIn(const QString &text);

} // namespace ao::values
