// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/layout.h"

#include <QMarginsF>

#include <optional>

// What the parts of the layout share with each other, and nobody else needs.
namespace ao::ui {

// Sums of fractions may miss their target by this much.
constexpr double tolerance = 0.01;
// Far wider than any text.
constexpr double unlimitedWidth = 1e6;

struct NaturalWidths
{
    double preferred = 0;
    double smallest = 0;
};

[[nodiscard]] double horizontal(const QMarginsF &margins);
[[nodiscard]] double vertical(const QMarginsF &margins);
[[nodiscard]] QMarginsF marginOf(const Box &box, double containerWidth);
// Border and padding.
[[nodiscard]] QMarginsF edgesOf(const Box &box, double containerWidth);

// Without a height, the box is as tall as its style or its content asks for.
void place(Box &box, double width, std::optional<double> height);
// The width that the box gets where it does not fill its container.
[[nodiscard]] double fittingWidth(Box &box, double available);
// Where the first line of text in a box stands, counted from its top.
[[nodiscard]] std::optional<double> firstBaseline(const Box &box);
// As far beside its place as "position: relative" says.
[[nodiscard]] QPointF relativeOffset(const Box &box, QSizeF container);
[[nodiscard]] bool isInFlow(const Box &box);

// Widths are kept in steps small enough not to show, and never too small for the text itself.
[[nodiscard]] double roundedUp(double width);
// The indent is that of the first line, which has so much less room.
void breakLines(QTextLayout &text, double width, double indent, int mostLines);
// The least width at which the text still has as many lines as it has now, which makes them about equally long.
[[nodiscard]] double balancedWidth(QTextLayout &text, double width, double indent, int mostLines);
// How much of the unused width lies to the left of the text.
[[nodiscard]] double shareOnTheLeft(const ComputedStyle &style, double unused);

} // namespace ao::ui
