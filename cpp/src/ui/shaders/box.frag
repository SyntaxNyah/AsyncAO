#version 440

// Draws one box with its border, or one shadow. Everything comes with the vertices instead of as uniforms, so that
// the scene graph can draw the boxes of many elements at once.

layout(location = 0) in vec4 shape;                 // the point, counted from the middle; half of the size
layout(location = 1) flat in vec4 radii;            // top left, top right, bottom right, bottom left
layout(location = 2) flat in vec4 widths;           // of the border: top, right, bottom, left; for a shadow see below
layout(location = 3) flat in vec4 background;       // all colours are multiplied with their alpha
layout(location = 4) flat in vec4 borderTop;
layout(location = 5) flat in vec4 borderRight;
layout(location = 6) flat in vec4 borderBottom;
layout(location = 7) flat in vec4 borderLeft;

layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
};

float cornerRadius(vec2 point, vec4 corners)
{
    vec2 side = point.x < 0.0 ? corners.xw : corners.yz;
    return point.y < 0.0 ? side.x : side.y;
}

// The distance to the edge of a rounded box around the origin, negative inside.
float roundedBox(vec2 point, vec2 halfSize, float radius)
{
    vec2 q = abs(point) - halfSize + radius;
    return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - radius;
}

// How much of the pixel lies inside an edge at this distance.
float coverage(float distance)
{
    float pixel = max(length(vec2(dFdx(distance), dFdy(distance))), 0.00001);
    return clamp(0.5 - distance / pixel, 0.0, 1.0);
}

// The integral of a Gaussian, close enough for a shadow.
vec2 gaussianIntegral(vec2 x)
{
    vec2 s = sign(x);
    vec2 a = abs(x);
    x = 1.0 + (0.278393 + (0.230389 + 0.078108 * (a * a)) * a) * a;
    x *= x;
    return s - s / (x * x);
}

// The blurred box along one line across it, where a rounded corner makes the line shorter.
float shadowLine(vec2 point, vec2 halfSize, float radius, float deviation)
{
    float inCorner = min(halfSize.y - radius - abs(point.y), 0.0);
    float halfLine = halfSize.x - radius + sqrt(max(0.0, radius * radius - inCorner * inCorner));
    vec2 ends = 0.5 + 0.5 * gaussianIntegral((point.x + vec2(-halfLine, halfLine)) * (sqrt(0.5) / deviation));
    return ends.y - ends.x;
}

float shadow(vec2 point, vec2 halfSize, float radius, float deviation)
{
    const int SAMPLES = 5;
    float start = clamp(-3.0 * deviation, point.y - halfSize.y, point.y + halfSize.y);
    float end = clamp(3.0 * deviation, point.y - halfSize.y, point.y + halfSize.y);
    float stepSize = (end - start) / float(SAMPLES);
    float y = start + stepSize * 0.5;
    float sum = 0.0;
    for (int i = 0; i < SAMPLES; ++i) {
        float weight = exp(-(y * y) / (2.0 * deviation * deviation)) / (sqrt(6.28318530718) * deviation);
        sum += shadowLine(vec2(point.x, point.y - y), halfSize, radius, deviation) * weight * stepSize;
        y += stepSize;
    }
    return sum;
}

vec4 borderColor(vec2 point, vec2 halfSize)
{
    // Corners are split where both sides are equally far away, measured in their widths.
    vec4 depth = vec4(point.y + halfSize.y, halfSize.x - point.x, halfSize.y - point.y, point.x + halfSize.x);
    vec4 relative = mix(vec4(1000000.0), depth / max(widths, 0.00001), greaterThan(widths, vec4(0.0)));
    float nearest = min(min(relative.x, relative.y), min(relative.z, relative.w));
    return relative.x == nearest ? borderTop
         : relative.y == nearest ? borderRight
         : relative.z == nearest ? borderBottom
                                 : borderLeft;
}

void main()
{
    // Most pixels are in the middle of a box, which has -2 as its first border width.
    if (widths.x < -1.5) {
        fragColor = background * qt_Opacity;
        return;
    }

    vec2 point = shape.xy;
    vec2 halfSize = shape.zw;
    float radius = cornerRadius(point, radii);

    // A shadow has -1 as its first border width, and its blur as the second.
    if (widths.x < 0.0) {
        float strength = widths.y > 0.0 ? shadow(point, halfSize, radius, widths.y)
                                        : coverage(roundedBox(point, halfSize, radius));
        fragColor = background * strength * qt_Opacity;
        return;
    }

    float outside = coverage(roundedBox(point, halfSize, radius));
    vec4 color = background;
    if (widths != vec4(0.0)) {
        vec2 innerHalf = halfSize - (widths.yx + widths.wz) / 2.0;
        vec2 innerPoint = point - (widths.wx - widths.yz) / 2.0;
        float widest = max(max(widths.x, widths.y), max(widths.z, widths.w));
        float inside = coverage(roundedBox(innerPoint, innerHalf, max(radius - widest, 0.0)));
        vec4 border = borderColor(point, halfSize) * (1.0 - inside);
        color = border + color * (1.0 - border.a);
    }
    fragColor = color * outside * qt_Opacity;
}
