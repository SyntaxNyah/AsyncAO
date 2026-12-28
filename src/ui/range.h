// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/markup.h"

#include <QString>

namespace ao::ui {

// The numbers of an <input type="range">, and how a value goes to its text and back.
struct RangeValues
{
    static constexpr double usualMaximum = 100;

    double minimum = 0;
    double maximum = usualMaximum;
    double step = 1;

    // From the min, max and step attributes of the element; what cannot be read keeps its usual value.
    [[nodiscard]] static RangeValues of(const Element &element);

    // The value in the text; without a readable one, the middle.
    [[nodiscard]] double valueOf(const QString &text) const;
    // The nearest value that the steps allow, within the limits.
    [[nodiscard]] double snapped(double value) const;
    // From 0 at the minimum to 1 at the maximum.
    [[nodiscard]] double fractionOf(double value) const;
    [[nodiscard]] double atFraction(double fraction) const;
    [[nodiscard]] static QString textOf(double value);
};

} // namespace ao::ui
