// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/check.h"

#include "values/convert.h"

#include <algorithm>

namespace ao::values {

std::optional<QVariant> fitted(const QVariant &value, QMetaType type, const Check &check)
{
    // Limited before it is converted, so that a number too large for the type is brought into range as well.
    QVariant limited = value;
    if (check.smallest || check.largest) {
        const std::optional<QVariant> number = converted(value, QMetaType::fromType<double>());
        if (!number) {
            return std::nullopt;
        }
        double nearest = number->toDouble();
        if (check.largest) {
            nearest = std::min(nearest, *check.largest);
        }
        if (check.smallest) {
            nearest = std::max(nearest, *check.smallest);
        }
        limited = nearest;
    }
    std::optional<QVariant> result = converted(limited, type);
    const bool isAccepted = result && (check.accepts == nullptr || check.accepts(*result));
    return isAccepted ? result : std::nullopt;
}

} // namespace ao::values
