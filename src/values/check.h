// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QMetaType>
#include <QVariant>

#include <optional>

namespace ao::values {

// What a value has to be like. The limits can also be shown, for example by a slider.
struct Check
{
    std::optional<double> smallest;
    std::optional<double> largest;
    // A check of its own, for rules that a minimum and a maximum cannot express.
    bool (*accepts)(const QVariant &value) = nullptr;
};

[[nodiscard]] constexpr Check atLeast(double smallest)
{
    return {.smallest = smallest, .largest = {}};
}

[[nodiscard]] constexpr Check atMost(double largest)
{
    return {.smallest = {}, .largest = largest};
}

[[nodiscard]] constexpr Check inRange(double smallest, double largest)
{
    return {.smallest = smallest, .largest = largest};
}

// The value in the type asked for, or nothing when it cannot be used. A number outside the limits becomes the nearest
// one allowed.
[[nodiscard]] std::optional<QVariant> fitted(const QVariant &value, QMetaType type, const Check &check);

} // namespace ao::values
