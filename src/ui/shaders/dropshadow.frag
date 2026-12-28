// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
    vec4 color;   // multiplied with its alpha
    vec4 offset;  // as a share of the picture
};
layout(binding = 1) uniform sampler2D source;
layout(binding = 2) uniform sampler2D blurred;

void main()
{
    vec4 picture = texture(source, place);
    vec4 shadow = color * texture(blurred, place - offset.xy).a;
    fragColor = (picture + shadow * (1.0 - picture.a)) * qt_Opacity;
}
