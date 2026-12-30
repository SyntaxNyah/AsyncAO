// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440
#extension GL_GOOGLE_include_directive : enable

// Draws the tiles of background and border pictures in many elements at once. Everything comes with the vertices, so that the
// scene graph can draw the pictures of all elements that share a texture in one go.

layout(location = 0) in vec4 grid;                  // the point counted from the first tile, and which directions repeat
layout(location = 1) flat in vec4 tile;             // size of a tile, and the empty space after it
layout(location = 2) flat in vec4 part;             // of the texture that holds the picture: left, top, width, height
layout(location = 3) in vec4 shape;                 // the point counted from the middle of the area that cuts it off; half its size
layout(location = 4) flat in vec4 radii;            // of that area: top left, top right, bottom right, bottom left
layout(location = 5) flat in vec4 bounds;           // of the texture that may be read: left, top, right, bottom
layout(location = 6) flat in vec4 radiiDown;        // the same as the radii, which count across

layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

layout(binding = 1) uniform sampler2D picture;

#include "roundedbox.glsl"

// How much of the pixel lies inside a rounded box around the origin.
float coverage(vec2 point, vec2 halfSize, vec2 radius)
{
    float distance = roundedBox(point, halfSize, radius);
    float pixel = max(length(vec2(dFdx(distance), dFdy(distance))), 0.00001);
    return clamp(0.5 - distance / pixel, 0.0, 1.0);
}

void main()
{
    // The steps are taken before the point is moved into the first tile, which would make them jump at its edges.
    vec2 along = grid.xy / tile.xy;
    vec2 stepX = dFdx(along) * part.zw;
    vec2 stepY = dFdy(along) * part.zw;

    vec2 point = grid.xy;
    vec2 period = tile.xy + tile.zw;
    if (grid.z > 0.0) {
        point.x = mod(point.x, period.x);
    }
    if (grid.w > 0.0) {
        point.y = mod(point.y, period.y);
    }
    vec4 color;
    if (point.x < 0.0 || point.y < 0.0 || point.x > tile.x || point.y > tile.y) {
        color = vec4(0.0);
    } else {
        vec2 at = clamp(part.xy + (point / tile.xy) * part.zw, bounds.xy, bounds.zw);
        color = textureGrad(picture, at, stepX, stepY);
    }
    float inside = radii == vec4(0.0) ? 1.0 : coverage(shape.xy, shape.zw, cornerRadius(shape.xy, radii, radiiDown));
    fragColor = color * inside * qt_Opacity;
}
