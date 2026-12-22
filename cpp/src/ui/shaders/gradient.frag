#version 440

// The values of Gradient::Kind in values.h.
const int LINEAR = 0;
const int RADIAL = 1;
const float FULL_TURN = 6.28318530718;

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
    vec4 kind;          // kind, whether it repeats, number of stops
    vec4 box;           // size, centre
    vec4 line;          // linear: direction and length; radial: both radii; conic: start in turns
    vec4 radii;         // top left, top right, bottom right, bottom left
    vec4 positions[4];  // of the stops, four in each
    vec4 colors[16];    // multiplied with their alpha
};

float positionOf(vec2 point)
{
    vec2 distance = point - box.zw;
    if (int(kind.x) == LINEAR) {
        return 0.5 + dot(distance, line.xy) / line.z;
    }
    if (int(kind.x) == RADIAL) {
        return length(distance / line.xy);
    }
    return fract(atan(distance.x, -distance.y) / FULL_TURN - line.x);
}

float stopAt(int index)
{
    return positions[index / 4][index % 4];
}

vec4 colorAt(float position)
{
    int last = int(kind.z) - 1;
    if (kind.y > 0.0) {
        float start = stopAt(0);
        position = start + mod(position - start, max(stopAt(last) - start, 0.00001));
    }
    if (position <= stopAt(0)) {
        return colors[0];
    }
    for (int i = 1; i <= last; ++i) {
        if (position < stopAt(i)) {
            float before = stopAt(i - 1);
            return mix(colors[i - 1], colors[i], (position - before) / (stopAt(i) - before));
        }
    }
    return colors[last];
}

float insideRoundedBox(vec2 point)
{
    vec2 fromCenter = point - box.xy / 2.0;
    vec2 side = fromCenter.x < 0.0 ? radii.xw : radii.yz;
    float radius = fromCenter.y < 0.0 ? side.x : side.y;
    vec2 q = abs(fromCenter) - box.xy / 2.0 + radius;
    float outside = length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - radius;
    return clamp(0.5 - outside, 0.0, 1.0);
}

void main()
{
    vec2 point = place * box.xy;
    float coverage = radii == vec4(0.0) ? 1.0 : insideRoundedBox(point);
    fragColor = colorAt(positionOf(point)) * coverage * qt_Opacity;
}
