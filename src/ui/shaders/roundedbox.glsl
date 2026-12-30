// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

// What every shader with rounded corners shares. The radii of the corners go top left, top right, bottom right,
// bottom left; the first four count across and the others down.

vec2 cornerRadius(vec2 point, vec4 across, vec4 down)
{
    vec2 x = point.x < 0.0 ? across.xw : across.yz;
    vec2 y = point.x < 0.0 ? down.xw : down.yz;
    return point.y < 0.0 ? vec2(x.x, y.x) : vec2(x.y, y.y);
}

// The distance to the edge of a rounded box around the origin, negative inside.
float roundedBox(vec2 point, vec2 halfSize, vec2 radius)
{
    vec2 q = abs(point) - halfSize + radius;
    if (min(q.x, q.y) > 0.0 && min(radius.x, radius.y) > 0.0) {
        // Exact for a circle, and close enough to the edge of an ellipse.
        vec2 share = q / radius;
        float reach = length(share);
        // In the very middle of a circle there is no direction to the edge.
        const float NOWHERE = 0.0001;
        return reach < NOWHERE ? -min(radius.x, radius.y) : (reach - 1.0) * reach / length(share / radius);
    }
    vec2 beyond = q - radius;
    return length(max(beyond, 0.0)) + min(max(beyond.x, beyond.y), 0.0);
}
