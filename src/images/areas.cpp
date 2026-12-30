// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/areas.h"

#include <QRgb>
#include <QSpan>

namespace ao::images {

namespace {

// QImage hands out its pixels only as a bare pointer, and reading them one by one through pixel() takes several times
// as long.
QSpan<const QRgb> pixelsOf(const QImage &image)
{
    // NOLINTNEXTLINE(cppcoreguidelines-pro-type-reinterpret-cast)
    const auto *first = reinterpret_cast<const QRgb *>(image.constBits());
    const qsizetype count = image.sizeInBytes() / qsizetype{sizeof(QRgb)};
    return {first, count};
}

// Rows of 32-bit pixels follow each other without a gap.
constexpr qsizetype indexOf(int x, int y, int width)
{
    return (qsizetype{y} * width) + x;
}

// Around all pixels for which isWanted(x, y) holds.
template<typename Test> QRect boundsOf(QSize size, const Test &isWanted)
{
    const auto hasWanted = [&](int y) {
        for (int x = 0; x < size.width(); ++x) {
            if (isWanted(x, y)) {
                return true;
            }
        }
        return false;
    };
    int top = 0;
    while (top < size.height() && !hasWanted(top)) {
        ++top;
    }
    if (top == size.height()) {
        return {};
    }
    int bottom = size.height() - 1;
    while (!hasWanted(bottom)) {
        --bottom;
    }
    int left = size.width();
    int right = -1;
    // Only what lies outside the bounds so far can still move them.
    for (int y = top; y <= bottom; ++y) {
        int x = 0;
        while (x < left && !isWanted(x, y)) {
            ++x;
        }
        left = x;
        x = size.width() - 1;
        while (x > right && !isWanted(x, y)) {
            --x;
        }
        right = x;
    }
    return {QPoint(left, top), QPoint(right, bottom)};
}

} // namespace

QRect visibleArea(const QImage &image)
{
    if (!image.hasAlphaChannel()) {
        return image.rect();
    }
    const auto pixels = pixelsOf(image);
    const int width = image.width();
    return boundsOf(image.size(), [&](int x, int y) { return qAlpha(pixels[indexOf(x, y, width)]) != 0; });
}

QRect changedArea(const QImage &before, const QImage &after)
{
    if (before.size() != after.size()) {
        return after.rect();
    }
    if (before.cacheKey() == after.cacheKey()) {
        return {};
    }
    const auto pixelsBefore = pixelsOf(before);
    const auto pixelsAfter = pixelsOf(after);
    const int width = after.width();
    return boundsOf(after.size(), [&](int x, int y) {
        const qsizetype index = indexOf(x, y, width);
        return pixelsBefore[index] != pixelsAfter[index];
    });
}

} // namespace ao::images
