// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440
#extension GL_GOOGLE_include_directive : enable

// Draws one box with its border, or one shadow. Everything comes with the vertices instead of as uniforms, so that
// the scene graph can draw the boxes of many elements at once.

layout(location = 0) in vec4 shape;                 // the point, counted from the middle; half of the size
layout(location = 1) flat in vec4 radii;            // top left, top right, bottom right, bottom left
layout(location = 2) flat in vec4 widths;           // of the border: top, right, bottom, left; for a shadow see below
layout(location = 3) flat in vec4 background;       // all colours are multiplied with their alpha
layout(location = 4) flat in vec4 borderTop;
layout(location = 5) flat in vec4 borderRight;
layout(location = 6) flat in vec4 borderBottom;
layout(location = 7) flat in vec4 borderLeft;
// The spread of an inset shadow, or the line styles of the four sides as one number in base 4.
layout(location = 8) flat in float extra;
layout(location = 9) flat in vec4 radiiDown;        // the same as the radii, which count across

layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

#include "roundedbox.glsl"

// How much of the pixel lies inside an edge at this distance.
float coverage(float distance)
{
    float pixel = max(length(vec2(dFdx(distance), dFdy(distance))), 0.00001);
    return clamp(0.5 - distance / pixel, 0.0, 1.0);
}

// How much of the pixel lies in a box. The distance to a sharp corner jumps too much for its softness, so each
// direction counts by itself there.
float boxCoverage(vec2 point, vec2 halfSize, vec2 radius)
{
    if (max(radius.x, radius.y) > 0.0) {
        return coverage(roundedBox(point, halfSize, radius));
    }
    vec2 pixel = max(vec2(length(vec2(dFdx(point.x), dFdy(point.x))), length(vec2(dFdx(point.y), dFdy(point.y)))),
                     0.00001);
    vec2 inside = clamp(0.5 - (abs(point) - halfSize) / pixel, 0.0, 1.0);
    return inside.x * inside.y;
}

// The integral of a Gaussian, close enough for a shadow.
vec2 gaussianIntegral(vec2 x)
{
    vec2 s = sign(x);
    vec2 a = abs(x);
    x = 1.0 + (0.278393 + (0.230389 + 0.078108 * (a * a)) * a) * a;
    x *= x;
    return s - s / (x * x);
}

// The blurred box along one line across it, where a rounded corner makes the line shorter.
float shadowLine(vec2 point, vec2 halfSize, vec2 radius, float deviation)
{
    float inCorner = min(halfSize.y - radius.y - abs(point.y), 0.0) / max(radius.y, 0.00001);
    float halfLine = halfSize.x - radius.x + radius.x * sqrt(max(0.0, 1.0 - inCorner * inCorner));
    vec2 ends = 0.5 + 0.5 * gaussianIntegral((point.x + vec2(-halfLine, halfLine)) * (sqrt(0.5) / deviation));
    return ends.y - ends.x;
}

float shadow(vec2 point, vec2 halfSize, vec2 radius, float deviation)
{
    const int SAMPLES = 5;
    float start = clamp(-3.0 * deviation, point.y - halfSize.y, point.y + halfSize.y);
    float end = clamp(3.0 * deviation, point.y - halfSize.y, point.y + halfSize.y);
    float stepSize = (end - start) / float(SAMPLES);
    float y = start + stepSize * 0.5;
    float sum = 0.0;
    for (int i = 0; i < SAMPLES; ++i) {
        float weight = exp(-(y * y) / (2.0 * deviation * deviation)) / (sqrt(6.28318530718) * deviation);
        sum += shadowLine(vec2(point.x, point.y - y), halfSize, radius, deviation) * weight * stepSize;
        y += stepSize;
    }
    return sum;
}

// Top, right, bottom or left, counted from 0.
int borderSide(vec2 point, vec2 halfSize)
{
    // Corners are split where both sides are equally far away, measured in their widths.
    vec4 depth = vec4(point.y + halfSize.y, halfSize.x - point.x, halfSize.y - point.y, point.x + halfSize.x);
    vec4 relative = mix(vec4(1000000.0), depth / max(widths, 0.00001), greaterThan(widths, vec4(0.0)));
    float nearest = min(min(relative.x, relative.y), min(relative.z, relative.w));
    return relative.x == nearest ? 0 : relative.y == nearest ? 1 : relative.z == nearest ? 2 : 3;
}

// The box that is left inside a part of the border.
float within(vec2 point, vec2 halfSize, vec2 radius, float part)
{
    // Where no border ends at a sharp corner, the soft pixel of the edge is not a part of one.
    const float NOTHING = -2.0;
    vec4 inner = widths * part;
    if (max(radius.x, radius.y) == 0.0) {
        inner = mix(inner, vec4(NOTHING), equal(widths, vec4(0.0)));
    }
    vec2 innerHalf = halfSize - (inner.yx + inner.wz) * 0.5;
    vec2 innerPoint = point - (inner.wx - inner.yz) * 0.5;
    vec2 beside = vec2(point.x < 0.0 ? widths.w : widths.y, point.y < 0.0 ? widths.x : widths.z);
    return boxCoverage(innerPoint, innerHalf, max(radius - beside * part, 0.0));
}

// How much of the border is there at this point, for lines that are not solid. Dashes and dots follow the straight
// sides, and each side starts and ends with one.
float linePattern(vec2 point, vec2 halfSize, vec2 radius, int side)
{
    float style = mod(floor((extra + 0.5) / exp2(2.0 * float(side))), 4.0);
    if (style < 0.5) {
        return 1.0;
    }
    if (style > 2.5) {
        return 1.0 - (within(point, halfSize, radius, 1.0 / 3.0) - within(point, halfSize, radius, 2.0 / 3.0));
    }
    bool isFlat = side == 0 || side == 2;
    float along = isFlat ? point.x + halfSize.x : point.y + halfSize.y;
    float sideLength = 2.0 * (isFlat ? halfSize.x : halfSize.y);
    float width = side == 0 ? widths.x : side == 1 ? widths.y : side == 2 ? widths.z : widths.w;
    if (style < 1.5) {
        float dash = 2.0 * width;
        float count = max(floor((sideLength + width) / (dash + width) + 0.5), 1.0);
        float period = count > 1.0 ? (sideLength - dash) / (count - 1.0) : sideLength + width;
        float t = mod(along, period);
        return coverage(t < dash ? -min(t, dash - t) : min(t - dash, period - t));
    }
    float depth = side == 0 ? point.y + halfSize.y : side == 1 ? halfSize.x - point.x
                : side == 2 ? halfSize.y - point.y : point.x + halfSize.x;
    float count = max(floor((sideLength - width) / (2.0 * width) + 0.5), 0.0) + 1.0;
    float period = count > 1.0 ? (sideLength - width) / (count - 1.0) : sideLength;
    float nearest = clamp(floor((along - 0.5 * width) / period + 0.5), 0.0, count - 1.0);
    vec2 fromDot = vec2(along - 0.5 * width - nearest * period, depth - 0.5 * width);
    return coverage(length(fromDot) - 0.5 * width);
}

// What an inset shadow leaves of the box, seen from the padding box whose edges cast it.
float insetShadow(vec2 point, vec2 halfSize, vec2 radius)
{
    vec2 holeHalf = halfSize - extra;
    float hole = 0.0;
    if (min(holeHalf.x, holeHalf.y) > 0.0) {
        vec2 holeRadius = min(radius.x, radius.y) > 0.0 ? clamp(radius - extra, vec2(0.0), holeHalf) : vec2(0.0);
        vec2 moved = point - widths.zw;
        hole = widths.y > 0.0 ? shadow(moved, holeHalf, holeRadius, widths.y)
                              : boxCoverage(moved, holeHalf, holeRadius);
    }
    return (1.0 - hole) * boxCoverage(point, halfSize, radius);
}

void main()
{
    // Most pixels are in the middle of a box, which has -2 as its first border width.
    if (widths.x < -1.5 && widths.x > -2.5) {
        fragColor = background * qt_Opacity;
        return;
    }

    vec2 point = shape.xy;
    vec2 halfSize = shape.zw;
    vec2 radius = cornerRadius(point, radii, radiiDown);

    // An inset shadow has -3 as its first border width, then its blur and its offset.
    if (widths.x < -2.5) {
        fragColor = background * insetShadow(point, halfSize, radius) * qt_Opacity;
        return;
    }

    // A shadow has -1 as its first border width, and its blur as the second.
    if (widths.x < 0.0) {
        float strength = widths.y > 0.0 ? shadow(point, halfSize, radius, widths.y)
                                        : boxCoverage(point, halfSize, radius);
        fragColor = background * strength * qt_Opacity;
        return;
    }

    float outside = boxCoverage(point, halfSize, radius);
    vec4 color = background;
    if (widths != vec4(0.0)) {
        int side = borderSide(point, halfSize);
        vec4 sideColor = side == 0 ? borderTop : side == 1 ? borderRight : side == 2 ? borderBottom : borderLeft;
        float line = (1.0 - within(point, halfSize, radius, 1.0)) * linePattern(point, halfSize, radius, side);
        vec4 border = sideColor * line;
        color = border + color * (1.0 - border.a);
    }
    fragColor = color * outside * qt_Opacity;
}
