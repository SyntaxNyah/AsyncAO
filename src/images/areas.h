// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QImage>
#include <QRect>

namespace ao::images {

// Both are for pictures of 32 bits a pixel with alpha in the highest byte, as the decoder makes them.

// The smallest part of a picture that holds everything that can be seen; empty when nothing can.
[[nodiscard]] QRect visibleArea(const QImage &image);
// The smallest part that holds every pixel in which two pictures differ; all of the second when the sizes differ.
[[nodiscard]] QRect changedArea(const QImage &before, const QImage &after);

} // namespace ao::images
