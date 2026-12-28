// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec4 position;
layout(location = 1) in vec2 coordinate;

layout(location = 0) out vec2 place;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

void main()
{
    place = coordinate;
    gl_Position = qt_Matrix * position;
}
