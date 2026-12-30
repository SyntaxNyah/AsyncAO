// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec4 position;
layout(location = 1) in vec4 gridOfVertex;
layout(location = 2) in vec4 tileOfVertex;
layout(location = 3) in vec4 partOfVertex;
layout(location = 4) in vec4 shapeOfVertex;
layout(location = 5) in vec4 radiiOfVertex;
layout(location = 6) in vec4 boundsOfVertex;
layout(location = 7) in vec4 radiiDownOfVertex;

layout(location = 0) out vec4 grid;
layout(location = 1) flat out vec4 tile;
layout(location = 2) flat out vec4 part;
layout(location = 3) out vec4 shape;
layout(location = 4) flat out vec4 radii;
layout(location = 5) flat out vec4 bounds;
layout(location = 6) flat out vec4 radiiDown;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

void main()
{
    grid = gridOfVertex;
    tile = tileOfVertex;
    part = partOfVertex;
    shape = shapeOfVertex;
    radii = radiiOfVertex;
    bounds = boundsOfVertex;
    radiiDown = radiiDownOfVertex;
    gl_Position = qt_Matrix * position;
}
