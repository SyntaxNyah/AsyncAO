#version 440

// The values of ClipShape::Kind and BlendMode in values.h.
const int CLIP_ELLIPSE = 1;
const int CLIP_INSET = 2;
const int CLIP_POLYGON = 3;

layout(location = 0) in vec2 place;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4 qt_Matrix;
    float qt_Opacity;
    vec4 area;            // the part of the element's surroundings that the picture covers: position, size
    vec4 box;             // the element's size; blend mode; whether the backdrop shows through
    vec4 use;             // clip kind, number of polygon points, whether there is a mask
    vec4 radii;           // of the element's corners, for the backdrop
    vec4 colorRows[4];    // what red, green, blue and alpha become
    vec4 colorOffset;
    vec4 clip;            // ellipse: centre, radii; inset: left, top, right, bottom
    vec4 clipRadii;
    vec4 clipPoints[16];  // two points in each
};
layout(binding = 1) uniform sampler2D source;
layout(binding = 2) uniform sampler2D backdrop;
layout(binding = 3) uniform sampler2D mask;

float roundedBox(vec2 point, vec2 center, vec2 halfSize, vec4 corners)
{
    vec2 fromCenter = point - center;
    vec2 side = fromCenter.x < 0.0 ? corners.xw : corners.yz;
    float radius = fromCenter.y < 0.0 ? side.x : side.y;
    vec2 q = abs(fromCenter) - halfSize + radius;
    return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - radius;
}

vec2 clipPoint(int index)
{
    vec4 pair = clipPoints[index / 2];
    return index % 2 == 0 ? pair.xy : pair.zw;
}

// The distance to the polygon's edge, negative inside.
float polygon(vec2 point)
{
    int count = int(use.y);
    float nearest = 1000000.0;
    bool inside = false;
    for (int i = 0; i < count; ++i) {
        vec2 a = clipPoint(i);
        vec2 b = clipPoint((i + 1) % count);
        vec2 edge = b - a;
        vec2 fromA = point - a;
        float along = clamp(dot(fromA, edge) / max(dot(edge, edge), 0.00001), 0.0, 1.0);
        nearest = min(nearest, length(fromA - edge * along));
        if ((a.y > point.y) != (b.y > point.y) && point.x < edge.x * (point.y - a.y) / edge.y + a.x) {
            inside = !inside;
        }
    }
    return inside ? -nearest : nearest;
}

float clipCoverage(vec2 point)
{
    int kind = int(use.x);
    float outside = -1.0;
    if (kind == CLIP_ELLIPSE) {
        vec2 scaled = (point - clip.xy) / max(clip.zw, vec2(0.00001));
        outside = (length(scaled) - 1.0) * min(clip.z, clip.w);
    } else if (kind == CLIP_INSET) {
        outside = roundedBox(point, (clip.xy + clip.zw) / 2.0, (clip.zw - clip.xy) / 2.0, clipRadii);
    } else if (kind == CLIP_POLYGON) {
        outside = polygon(point);
    }
    return clamp(0.5 - outside, 0.0, 1.0);
}

vec3 plain(vec4 color)
{
    return color.a > 0.0 ? color.rgb / color.a : vec3(0.0);
}

float luminosity(vec3 color)
{
    return dot(color, vec3(0.3, 0.59, 0.11));
}

vec3 withLuminosity(vec3 color, float wanted)
{
    color += wanted - luminosity(color);
    float light = luminosity(color);
    float low = min(color.r, min(color.g, color.b));
    float high = max(color.r, max(color.g, color.b));
    if (low < 0.0) {
        color = light + (color - light) * light / (light - low);
    }
    if (high > 1.0) {
        color = light + (color - light) * (1.0 - light) / (high - light);
    }
    return color;
}

float saturation(vec3 color)
{
    return max(color.r, max(color.g, color.b)) - min(color.r, min(color.g, color.b));
}

vec3 withSaturation(vec3 color, float wanted)
{
    float low = min(color.r, min(color.g, color.b));
    float range = saturation(color);
    return range > 0.0 ? (color - low) * wanted / range : vec3(0.0);
}

vec3 hardLight(vec3 under, vec3 over)
{
    return mix(2.0 * under * over, 1.0 - 2.0 * (1.0 - under) * (1.0 - over), step(0.5, over));
}

vec3 softLight(vec3 under, vec3 over)
{
    vec3 lighter = mix(((16.0 * under - 12.0) * under + 4.0) * under, sqrt(under), step(0.25, under));
    return mix(under - (1.0 - 2.0 * over) * under * (1.0 - under),
               under + (2.0 * over - 1.0) * (lighter - under), step(0.5, over));
}

vec3 colorDodge(vec3 under, vec3 over)
{
    vec3 result = min(vec3(1.0), under / max(1.0 - over, 0.00001));
    return mix(result, vec3(0.0), vec3(equal(under, vec3(0.0))));
}

vec3 colorBurn(vec3 under, vec3 over)
{
    vec3 result = 1.0 - min(vec3(1.0), (1.0 - under) / max(over, 0.00001));
    return mix(result, vec3(1.0), vec3(equal(under, vec3(1.0))));
}

// The formulas of the CSS compositing specification.
vec3 blended(int mode, vec3 under, vec3 over)
{
    switch (mode) {
    case 1: return under * over;
    case 2: return under + over - under * over;
    case 3: return hardLight(over, under);
    case 4: return min(under, over);
    case 5: return max(under, over);
    case 6: return colorDodge(under, over);
    case 7: return colorBurn(under, over);
    case 8: return hardLight(under, over);
    case 9: return softLight(under, over);
    case 10: return abs(under - over);
    case 11: return under + over - 2.0 * under * over;
    case 12: return withLuminosity(withSaturation(over, saturation(under)), luminosity(under));
    case 13: return withLuminosity(withSaturation(under, saturation(over)), luminosity(under));
    case 14: return withLuminosity(over, luminosity(under));
    case 15: return withLuminosity(under, luminosity(over));
    case 16: return min(vec3(1.0), under + over);
    }
    return over;
}

void main()
{
    vec2 point = area.xy + place * area.zw;

    vec4 picture = texture(source, place);
    vec4 color = vec4(plain(picture), picture.a);
    color = vec4(dot(colorRows[0], color), dot(colorRows[1], color), dot(colorRows[2], color),
                 dot(colorRows[3], color)) + colorOffset;
    color = clamp(color, 0.0, 1.0);

    vec4 under = texture(backdrop, place);
    if (int(box.z) > 0) {
        color.rgb = mix(color.rgb, blended(int(box.z), plain(under), color.rgb), under.a);
    }
    vec4 result = vec4(color.rgb * color.a, color.a);
    if (box.w > 0.0) {
        float inBox = clamp(0.5 - roundedBox(point, box.xy / 2.0, box.xy / 2.0, radii), 0.0, 1.0);
        result += under * inBox * (1.0 - result.a);
    }

    float coverage = clipCoverage(point);
    if (use.z > 0.0) {
        coverage *= texture(mask, place).a;
    }
    fragColor = result * coverage * qt_Opacity;
}
