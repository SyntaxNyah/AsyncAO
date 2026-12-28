// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/range.h"

#include <algorithm>
#include <cmath>
#include <optional>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Enough for any value that steps of an input can make, and short of the errors of adding fractions.
constexpr int shownDigits = 12;

std::optional<double> numberOf(const QString &text)
{
    bool isNumber = false;
    const double number = text.toDouble(&isNumber);
    return isNumber && std::isfinite(number) ? std::optional(number) : std::nullopt;
}

} // namespace

RangeValues RangeValues::of(const Element &element)
{
    RangeValues values;
    values.minimum = numberOf(element.attributes.value(u"min"_s)).value_or(values.minimum);
    values.maximum = std::max(values.minimum, numberOf(element.attributes.value(u"max"_s)).value_or(values.maximum));
    const auto step = numberOf(element.attributes.value(u"step"_s));
    values.step = step && *step > 0 ? *step : values.step;
    return values;
}

double RangeValues::valueOf(const QString &text) const
{
    return snapped(numberOf(text).value_or((minimum + maximum) / 2));
}

double RangeValues::snapped(double value) const
{
    const double steps = std::round((std::clamp(value, minimum, maximum) - minimum) / step);
    const double onStep = minimum + (steps * step);
    // The last step can lie past the maximum.
    return onStep > maximum ? minimum + (std::floor((maximum - minimum) / step) * step) : onStep;
}

double RangeValues::fractionOf(double value) const
{
    return maximum > minimum ? std::clamp((value - minimum) / (maximum - minimum), 0.0, 1.0) : 0;
}

double RangeValues::atFraction(double fraction) const
{
    return snapped(minimum + (std::clamp(fraction, 0.0, 1.0) * (maximum - minimum)));
}

QString RangeValues::textOf(double value)
{
    return QString::number(value, 'g', shownDigits);
}

} // namespace ao::ui
