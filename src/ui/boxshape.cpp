// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/boxshape.h"

#include <algorithm>
#include <cmath>

namespace ao::ui {

double lineOnPixels(double width, double pixelRatio)
{
    // What was calculated can be a hair less than the pixel it stands for.
    constexpr double hair = 0.01;
    return width > 0 ? std::max(1.0, std::floor((width * pixelRatio) + hair)) / pixelRatio : 0;
}

Sides<double> bordersOnPixels(const Sides<double> &border, double pixelRatio)
{
    return {.top = lineOnPixels(border.top, pixelRatio),
            .right = lineOnPixels(border.right, pixelRatio),
            .bottom = lineOnPixels(border.bottom, pixelRatio),
            .left = lineOnPixels(border.left, pixelRatio)};
}

Corners<Radius> resolvedRadii(const Corners<CornerRadius> &radius, QSizeF size)
{
    const auto resolve = [size](const CornerRadius &corner) {
        const Radius result{.across = corner.across.resolveOrZero(size.width()),
                            .down = corner.down.resolveOrZero(size.height())};
        return result.across > 0 && result.down > 0 ? result : Radius();
    };
    Corners<Radius> radii{.topLeft = resolve(radius.topLeft),
                          .topRight = resolve(radius.topRight),
                          .bottomRight = resolve(radius.bottomRight),
                          .bottomLeft = resolve(radius.bottomLeft)};
    double share = 1;
    const auto limitShare = [&share](double first, double second, double side) {
        share = first + second > side ? std::min(share, side / (first + second)) : share;
    };
    limitShare(radii.topLeft.across, radii.topRight.across, size.width());
    limitShare(radii.bottomLeft.across, radii.bottomRight.across, size.width());
    limitShare(radii.topLeft.down, radii.bottomLeft.down, size.height());
    limitShare(radii.topRight.down, radii.bottomRight.down, size.height());
    if (share < 1) {
        for (Radius *corner : {&radii.topLeft, &radii.topRight, &radii.bottomRight, &radii.bottomLeft}) {
            corner->across *= share;
            corner->down *= share;
        }
    }
    return radii;
}

QVector4D acrossOf(const Corners<Radius> &radii)
{
    return {static_cast<float>(radii.topLeft.across), static_cast<float>(radii.topRight.across),
            static_cast<float>(radii.bottomRight.across), static_cast<float>(radii.bottomLeft.across)};
}

QVector4D downOf(const Corners<Radius> &radii)
{
    return {static_cast<float>(radii.topLeft.down), static_cast<float>(radii.topRight.down),
            static_cast<float>(radii.bottomRight.down), static_cast<float>(radii.bottomLeft.down)};
}

Corners<Radius> insideBorder(const Corners<Radius> &radii, const Sides<double> &border)
{
    const auto shrunk = [](const Radius &radius, double across, double down) {
        return Radius{.across = std::max(0.0, radius.across - across), .down = std::max(0.0, radius.down - down)};
    };
    return {.topLeft = shrunk(radii.topLeft, border.left, border.top),
            .topRight = shrunk(radii.topRight, border.right, border.top),
            .bottomRight = shrunk(radii.bottomRight, border.right, border.bottom),
            .bottomLeft = shrunk(radii.bottomLeft, border.left, border.bottom)};
}

PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size, double pixelRatio)
{
    const Sides<double> border = bordersOnPixels(style.borderWidth, pixelRatio);
    return {.rect = QRectF({0, 0}, size).adjusted(border.left, border.top, -border.right, -border.bottom),
            .radii = insideBorder(resolvedRadii(style.radius, size), border)};
}

} // namespace ao::ui
