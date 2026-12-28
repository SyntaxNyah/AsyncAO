// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/values.h"

#include <QVector4D>

#include <array>

namespace ao::ui {

// What a colour becomes: every channel is a mix of all four, plus a constant.
struct ColorTransform
{
    static constexpr std::size_t channelCount = 4;

    std::array<QVector4D, channelCount> rows{QVector4D(1, 0, 0, 0), QVector4D(0, 1, 0, 0), QVector4D(0, 0, 1, 0),
                                             QVector4D(0, 0, 0, 1)};
    QVector4D offset;

    // A transform that does the other one first, and then this one.
    [[nodiscard]] ColorTransform after(const ColorTransform &other) const;
};

// For every filter function that only changes colours.
[[nodiscard]] ColorTransform colorTransformOf(const FilterStep &step);

// Whether valid colours always become valid colours, so that nothing is cut off afterwards.
[[nodiscard]] bool staysInRange(const FilterStep &step);

} // namespace ao::ui
