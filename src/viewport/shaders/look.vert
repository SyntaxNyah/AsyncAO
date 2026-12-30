// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec2 position;
layout(location = 1) in vec2 coordinate;
layout(location = 2) in vec4 color;
layout(location = 3) in vec4 upper;
layout(location = 4) in vec4 lower;
layout(location = 5) in vec4 part;
layout(location = 6) in vec2 kinds;

layout(location = 0) out vec2 place;
layout(location = 1) out vec4 multiplied;
layout(location = 2) out vec4 upperPaint;
layout(location = 3) out vec4 lowerPaint;
layout(location = 4) out vec4 partOfPicture;
layout(location = 5) out vec2 copyAndFilter;

void main()
{
    place = coordinate;
    multiplied = color;
    upperPaint = upper;
    lowerPaint = lower;
    partOfPicture = part;
    copyAndFilter = kinds;
    gl_Position = vec4(position, 0.0, 1.0);
}
