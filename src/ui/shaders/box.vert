// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec4 position;
layout(location = 1) in vec4 shapeOfVertex;
layout(location = 2) in vec4 radiiOfVertex;
layout(location = 3) in vec4 widthsOfVertex;
layout(location = 4) in vec4 backgroundOfVertex;
layout(location = 5) in vec4 borderTopOfVertex;
layout(location = 6) in vec4 borderRightOfVertex;
layout(location = 7) in vec4 borderBottomOfVertex;
layout(location = 8) in vec4 borderLeftOfVertex;
layout(location = 9) in float extraOfVertex;
layout(location = 10) in vec4 radiiDownOfVertex;

layout(location = 0) out vec4 shape;
layout(location = 1) flat out vec4 radii;
layout(location = 2) flat out vec4 widths;
layout(location = 3) flat out vec4 background;
layout(location = 4) flat out vec4 borderTop;
layout(location = 5) flat out vec4 borderRight;
layout(location = 6) flat out vec4 borderBottom;
layout(location = 7) flat out vec4 borderLeft;
layout(location = 8) flat out float extra;
layout(location = 9) flat out vec4 radiiDown;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

void main()
{
    shape = shapeOfVertex;
    radii = radiiOfVertex;
    widths = widthsOfVertex;
    background = backgroundOfVertex;
    borderTop = borderTopOfVertex;
    borderRight = borderRightOfVertex;
    borderBottom = borderBottomOfVertex;
    borderLeft = borderLeftOfVertex;
    extra = extraOfVertex;
    radiiDown = radiiDownOfVertex;
    gl_Position = qt_Matrix * position;
}
