// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#version 440

layout(location = 0) in vec2 place;
// What the colors are multiplied by, and the opacity.
layout(location = 1) in vec4 multiplied;
// The color above the split, and the row where that is; below 0 without a paint.
layout(location = 2) in vec4 upperPaint;
// The color below it, and half the rows of the soft edge between them.
layout(location = 3) in vec4 lowerPaint;
// Where the texture lies in the picture, and its size, in pixels.
layout(location = 4) in vec4 partOfPicture;
// The numbers of Copy::Kind and look::Filter.
layout(location = 5) in vec2 copyAndFilter;
layout(location = 0) out vec4 fragColor;

layout(binding = 0) uniform sampler2D picture;

float lightness(vec3 color)
{
    return dot(color, vec3(0.299, 0.587, 0.114));
}

vec3 painted(vec3 paint, float light)
{
    return light < 0.5 ? paint * light * 2.0 : paint + (1.0 - paint) * (light - 0.5) * 2.0;
}

vec3 filtered(vec3 color, float number)
{
    float light = lightness(color);
    if (number < 1.5) return vec3(light);
    if (number < 2.5) return 1.0 - color;
    if (number < 3.5) return min(vec3(dot(color, vec3(0.393, 0.769, 0.189)), dot(color, vec3(0.349, 0.686, 0.168)),
                                      dot(color, vec3(0.272, 0.534, 0.131))), 1.0);
    if (number < 4.5) return min(floor(color * 4.0), 3.0) / 3.0;
    if (number < 5.5) return vec3(light, 0.0, 0.0);
    if (number < 6.5) return vec3(0.0, light, 0.0);
    if (number < 7.5) return vec3(0.0, 0.0, light);
    if (number < 8.5) return mix(color, 1.0 - color, step(0.5, color));
    if (number < 9.5) return vec3(step(0.5, light));
    if (number < 10.5) return mix(vec3(0.157, 0.118, 0.314), vec3(1.0, 0.824, 0.471), light);
    if (number < 11.5) return clamp(color + vec3(0.125, 0.0, -0.125), 0.0, 1.0);
    if (number < 12.5) return clamp(color + vec3(-0.125, 0.0, 0.125), 0.0, 1.0);
    if (number < 13.5) return clamp((color - 0.5) * 1.5 + 0.5, 0.0, 1.0);
    if (number < 14.5) return color.gbr;
    // The colors of pixel art.
    return floor(color * 5.0 + 0.5) / 5.0;
}

// The average of a block of 6 pixels of the picture.
vec4 block()
{
    vec2 pixel = partOfPicture.xy + place * partOfPicture.zw;
    vec2 middle = floor(pixel / 6.0) * 6.0 + 3.0;
    vec4 sum = vec4(0.0);
    for (int x = -1; x <= 1; ++x) {
        for (int y = -1; y <= 1; ++y) {
            sum += texture(picture, (middle + vec2(float(x), float(y)) * 2.0 - partOfPicture.xy) / partOfPicture.zw);
        }
    }
    return sum / 9.0;
}

void main()
{
    float copy = copyAndFilter.x;
    float number = copyAndFilter.y;
    vec4 pixel = number > 14.5 ? block() : texture(picture, place);
    float opacity = pixel.a * multiplied.a;
    vec3 color = pixel.rgb / max(pixel.a, 0.001);
    if (copy > 0.5 && copy < 1.5) {
        fragColor = vec4(multiplied.rgb * opacity, opacity);
        return;
    }
    if (upperPaint.a >= 0.0) {
        float row = partOfPicture.y + place.y * partOfPicture.w;
        float isLower = clamp((row - upperPaint.a + lowerPaint.a) / (2.0 * lowerPaint.a), 0.0, 1.0);
        color = painted(mix(upperPaint.rgb, lowerPaint.rgb, isLower), lightness(color));
    } else if (number > 0.5) {
        color = filtered(color, number);
    }
    color = clamp(color * multiplied.rgb, 0.0, 1.0);
    fragColor = vec4(color * opacity, copy > 1.5 ? 0.0 : opacity);
}
