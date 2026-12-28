// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/colortransform.h"

#include <QtMath>

#include <algorithm>
#include <array>
#include <cmath>
#include <initializer_list>

namespace ao::ui {

namespace {

// How much red, green and blue give to each of the three; the tables are from the filter effects specification.
constexpr std::size_t colorCount = 3;
using ColorTable = std::array<std::array<double, colorCount>, colorCount>;

// All colours as grey as they are bright to the eye.
constexpr ColorTable grayTable{{{0.213, 0.715, 0.072}, {0.213, 0.715, 0.072}, {0.213, 0.715, 0.072}}};
constexpr ColorTable identityTable{{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}};
constexpr ColorTable sepiaTable{{{0.393, 0.769, 0.189}, {0.349, 0.686, 0.168}, {0.272, 0.534, 0.131}}};
// Turning a hue is gray, plus the first of these times the cosine and the second times the sine.
constexpr ColorTable hueCosineTable{{{0.787, -0.715, -0.072}, {-0.213, 0.285, -0.072}, {-0.213, -0.715, 0.928}}};
constexpr ColorTable hueSineTable{{{-0.213, -0.715, 0.928}, {0.143, 0.140, -0.283}, {-0.787, 0.715, 0.072}}};

struct WeightedTable
{
    ColorTable table{};
    double weight = 1;
};

ColorTransform sumOf(std::initializer_list<WeightedTable> tables)
{
    ColorTransform result;
    for (std::size_t row = 0; row < identityTable.size(); ++row) {
        QVector4D &target = result.rows.at(row);
        target = {};
        for (const WeightedTable &weighted : tables) {
            const auto &source = weighted.table.at(row);
            const QVector4D colors(static_cast<float>(source.at(0)), static_cast<float>(source.at(1)),
                                   static_cast<float>(source.at(2)), 0);
            target += static_cast<float>(weighted.weight) * colors;
        }
    }
    return result;
}

ColorTransform scaled(double factor, double offset)
{
    const auto constant = static_cast<float>(offset);
    ColorTransform result = sumOf({{.table = identityTable, .weight = factor}});
    result.offset = {constant, constant, constant, 0};
    return result;
}

ColorTransform saturated(double amount)
{
    return sumOf({{.table = identityTable, .weight = amount}, {.table = grayTable, .weight = 1 - amount}});
}

ColorTransform sepia(double amount)
{
    return sumOf({{.table = sepiaTable, .weight = amount}, {.table = identityTable, .weight = 1 - amount}});
}

ColorTransform hueRotated(double degrees)
{
    const double radians = qDegreesToRadians(degrees);
    return sumOf({{.table = grayTable},
                  {.table = hueCosineTable, .weight = std::cos(radians)},
                  {.table = hueSineTable, .weight = std::sin(radians)}});
}

} // namespace

ColorTransform ColorTransform::after(const ColorTransform &other) const
{
    ColorTransform result;
    for (std::size_t i = 0; i < rows.size(); ++i) {
        const QVector4D &own = rows.at(i);
        QVector4D &target = result.rows.at(i);
        target = {};
        for (std::size_t channel = 0; channel < rows.size(); ++channel) {
            target += own[static_cast<int>(channel)] * other.rows.at(channel);
        }
        const auto index = static_cast<int>(i);
        result.offset[index] = QVector4D::dotProduct(own, other.offset) + offset[index];
    }
    return result;
}

ColorTransform colorTransformOf(const FilterStep &step)
{
    const double amount = step.amount;
    const double upToOne = std::clamp(amount, 0.0, 1.0);
    switch (step.kind) {
    case FilterStep::Kind::Brightness:
        return scaled(amount, 0);
    case FilterStep::Kind::Contrast:
        return scaled(amount, (1 - amount) / 2);
    case FilterStep::Kind::Grayscale:
        return saturated(1 - upToOne);
    case FilterStep::Kind::HueRotate:
        return hueRotated(amount);
    case FilterStep::Kind::Invert:
        return scaled(1 - (2 * upToOne), upToOne);
    case FilterStep::Kind::Opacity: {
        ColorTransform result;
        result.rows.back().setW(static_cast<float>(upToOne));
        return result;
    }
    case FilterStep::Kind::Saturate:
        return saturated(amount);
    case FilterStep::Kind::Sepia:
        return sepia(upToOne);
    case FilterStep::Kind::Blur:
    case FilterStep::Kind::DropShadow:
        break;
    }
    return {};
}

bool staysInRange(const FilterStep &step)
{
    switch (step.kind) {
    case FilterStep::Kind::Grayscale:
    case FilterStep::Kind::Invert:
    case FilterStep::Kind::Opacity:
        return true;
    case FilterStep::Kind::Brightness:
    case FilterStep::Kind::Contrast:
    case FilterStep::Kind::Saturate:
        return step.amount <= 1;
    case FilterStep::Kind::Sepia:
    case FilterStep::Kind::HueRotate:
    case FilterStep::Kind::Blur:
    case FilterStep::Kind::DropShadow:
        break;
    }
    return false;
}

} // namespace ao::ui
