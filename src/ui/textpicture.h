// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/layout.h"

#include <QImage>
#include <QRectF>

namespace ao::ui {

// What the text of an element needs besides its letters, painted into a picture. The area is in the element's
// coordinates; without anything to paint, the picture has no size.
struct TextPicture
{
    QImage image;
    QRectF area;
};

// Shadows, if one of them is blurred, and the lines under and over the text.
[[nodiscard]] TextPicture paintUnderText(const Box &box, double pixelRatio);
// The line along the letters' edges, and the one through the text.
[[nodiscard]] TextPicture paintOverText(const Box &box, double pixelRatio);

[[nodiscard]] bool hasBlurredTextShadow(const ComputedStyle &style);
// Everything that the element's text covers, with its shadows and lines; empty without text.
[[nodiscard]] QRectF textAreaOf(const Box &box);

} // namespace ao::ui
