// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

const int MAXIMUM_SAMPLES = 40;

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
    vec4 blur;  // one pixel in the direction of the blur, as a share of the picture; standard deviation in pixels
};
layout(binding = 1) uniform sampler2D source;

void main()
{
    float deviation = max(blur.z, 0.001);
    // Beyond three standard deviations, nothing visible is left.
    float reach = 3.0 * deviation;
    int samples = int(clamp(ceil(reach), 1.0, float(MAXIMUM_SAMPLES)));
    float stepSize = reach / float(samples);

    vec4 sum = texture(source, place);
    float total = 1.0;
    for (int i = 1; i <= samples; ++i) {
        float distance = float(i) * stepSize;
        float weight = exp(-0.5 * distance * distance / (deviation * deviation));
        sum += weight * (texture(source, place + blur.xy * distance) + texture(source, place - blur.xy * distance));
        total += 2.0 * weight;
    }
    fragColor = sum / total * qt_Opacity;
}
