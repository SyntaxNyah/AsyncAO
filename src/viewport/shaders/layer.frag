// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(binding = 0) uniform sampler2D picture;

void main()
{
    fragColor = texture(picture, place);
}
