// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/values.h"

#include <QHash>
#include <QString>

#include <optional>

namespace ao::ui {

// How wide a side of the frame is, or how far it reaches out of the element.
struct BorderImageSize
{
    // A multiple of that side's border width; without it the length counts, where auto is the slice's own size.
    std::optional<double> borderWidths;
    Length length{.isAuto = false};
    bool operator==(const BorderImageSize &) const = default;
};

enum class BorderImageRepeat {
    Stretch,
    // Tiles from the middle outwards, cut off at the ends.
    Repeat,
    // Whole tiles, made larger or smaller to fit.
    Round,
    // Whole tiles with gaps around them.
    Space,
};

// A picture that is cut into corners, edges and a middle, which frame an element in place of its border colours.
struct BorderImage
{
    static inline const Length wholeSlice{.isAuto = false, .percent = 100};

    // The full name of the picture's file; empty for none.
    QString picture;
    // From each side of the picture, in its pixels or as a share of it.
    Sides<Length> slice{.top = wholeSlice, .right = wholeSlice, .bottom = wholeSlice, .left = wholeSlice};
    bool fillsMiddle = false;
    Sides<BorderImageSize> width{
        .top{.borderWidths = 1}, .right{.borderWidths = 1}, .bottom{.borderWidths = 1}, .left{.borderWidths = 1}};
    Sides<BorderImageSize> outset{};
    BorderImageRepeat repeatX = BorderImageRepeat::Stretch;
    BorderImageRepeat repeatY = BorderImageRepeat::Stretch;
    bool operator==(const BorderImage &) const = default;
};

// Each reads one longhand into the frame, and leaves it alone when the text is not valid.
[[nodiscard]] bool readBorderImageSource(const QString &text, BorderImage &frame);
[[nodiscard]] bool readBorderImageSlice(const QString &text, BorderImage &frame);
[[nodiscard]] bool readBorderImageWidth(const QString &text, const Units &units, BorderImage &frame);
[[nodiscard]] bool readBorderImageOutset(const QString &text, const Units &units, BorderImage &frame);
[[nodiscard]] bool readBorderImageRepeat(const QString &text, BorderImage &frame);

// The longhands that "border-image: ..." stands for.
[[nodiscard]] QHash<QString, QString> borderImageDeclarations(const QString &value);

} // namespace ao::ui
