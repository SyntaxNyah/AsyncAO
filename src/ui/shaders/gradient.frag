// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440
#extension GL_GOOGLE_include_directive : enable

// The values of Gradient::Kind in values.h.
const int LINEAR = 0;
const int RADIAL = 1;
const float FULL_TURN = 6.28318530718;

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
    vec4 kind;          // kind, whether it repeats, number of stops
    vec4 box;           // size, centre
    vec4 line;          // linear: direction and length; radial: both radii; conic: start in turns
    vec4 radii;         // top left, top right, bottom right, bottom left
    vec4 positions[4];  // of the stops, four in each
    vec4 colors[16];    // multiplied with their alpha
    vec4 part;          // the drawn part's top left in the area that cuts it off, and that area's size
    vec4 tile;          // the first tile's top left in that area, and a tile's size
    vec4 repeat;        // whether tiles repeat across and down, and the empty space after each one
    vec4 radiiDown;     // the same as the radii, which count across
};

#include "roundedbox.glsl"

float positionOf(vec2 point)
{
    vec2 distance = point - box.zw;
    if (int(kind.x) == LINEAR) {
        return 0.5 + dot(distance, line.xy) / line.z;
    }
    if (int(kind.x) == RADIAL) {
        return length(distance / line.xy);
    }
    return fract(atan(distance.x, -distance.y) / FULL_TURN - line.x);
}

float stopAt(int index)
{
    return positions[index / 4][index % 4];
}

vec4 colorAt(float position)
{
    int last = int(kind.z) - 1;
    if (kind.y > 0.0) {
        float start = stopAt(0);
        position = start + mod(position - start, max(stopAt(last) - start, 0.00001));
    }
    if (position <= stopAt(0)) {
        return colors[0];
    }
    for (int i = 1; i <= last; ++i) {
        if (position < stopAt(i)) {
            float before = stopAt(i - 1);
            return mix(colors[i - 1], colors[i], (position - before) / (stopAt(i) - before));
        }
    }
    return colors[last];
}

float insideRoundedBox(vec2 point)
{
    vec2 fromCenter = point - part.zw / 2.0;
    float outside = roundedBox(fromCenter, part.zw / 2.0, cornerRadius(fromCenter, radii, radiiDown));
    return clamp(0.5 - outside, 0.0, 1.0);
}

// The point counted from the top left of the first tile, moved into that tile when the tiles repeat.
vec2 pointInTile(vec2 pointInArea)
{
    vec2 point = pointInArea - tile.xy;
    vec2 period = tile.zw + repeat.zw;
    if (repeat.x > 0.0) {
        point.x = mod(point.x, period.x);
    }
    if (repeat.y > 0.0) {
        point.y = mod(point.y, period.y);
    }
    return point;
}

void main()
{
    vec2 pointInArea = place * box.xy + part.xy;
    float coverage = radii == vec4(0.0) ? 1.0 : insideRoundedBox(pointInArea);
    vec2 point = pointInTile(pointInArea);
    if (point.x < 0.0 || point.y < 0.0 || point.x > tile.z || point.y > tile.w) {
        fragColor = vec4(0.0);
        return;
    }
    fragColor = colorAt(positionOf(point)) * coverage * qt_Opacity;
}
