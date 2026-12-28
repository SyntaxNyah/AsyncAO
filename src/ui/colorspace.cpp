// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/colorspace.h"

#include <QtMath>

#include <algorithm>
#include <cmath>
#include <optional>

namespace ao::ui {

namespace {

using Triple = std::array<double, colorCoordinates>;
using Matrix = std::array<Triple, colorCoordinates>;

constexpr double fullTurn = 360;

// From Björn Ottosson's description of Oklab.
constexpr Matrix linearToCone{{{0.4122214708, 0.5363325363, 0.0514459929},
                               {0.2119034982, 0.6806995451, 0.1073969566},
                               {0.0883024619, 0.2817188376, 0.6299787005}}};
constexpr Matrix coneToOklab{{{0.2104542553, 0.7936177850, -0.0040720468},
                              {1.9779984951, -2.4285922050, 0.4505937099},
                              {0.0259040371, 0.7827717662, -0.8086757660}}};
constexpr Matrix oklabToCone{
    {{1, 0.3963377774, 0.2158037573}, {1, -0.1055613458, -0.0638541728}, {1, -0.0894841775, -1.2914855480}}};
constexpr Matrix coneToLinear{{{4.0767416621, -3.3077115913, 0.2309699292},
                               {-1.2684380046, 2.6097574011, -0.3413193965},
                               {-0.0041960863, -0.7034186147, 1.7076147010}}};

// Lab is measured against the light called D50, which these matrices adapt to.
constexpr Matrix linearToXyz{
    {{0.4360747, 0.3850649, 0.1430804}, {0.2225045, 0.7168786, 0.0606169}, {0.0139322, 0.0971045, 0.7141733}}};
constexpr Matrix xyzToLinear{
    {{3.1338561, -1.6168667, -0.4906146}, {-0.9787684, 1.9161415, 0.0334540}, {0.0719453, -0.2289914, 1.4052427}}};
constexpr Triple white{0.96422, 1, 0.82521};
constexpr double labEpsilon = 216.0 / 24389.0;
constexpr double labKappa = 24389.0 / 27.0;
constexpr double labOffset = 16;
constexpr double labScale = 116;
constexpr double labAcross = 500;
constexpr double labUp = 200;

Triple multiplied(const Matrix &matrix, const Triple &vector)
{
    Triple result{};
    for (std::size_t row = 0; row < result.size(); ++row) {
        result[row] = (matrix[row][0] * vector[0]) + (matrix[row][1] * vector[1]) + (matrix[row][2] * vector[2]);
    }
    return result;
}

// The curve of sRGB, as its standard gives it.
constexpr double curveOffset = 0.055;
constexpr double curveExponent = 2.4;
constexpr double straightSlope = 12.92;
constexpr double straightEndEncoded = 0.04045;
constexpr double straightEndLinear = 0.0031308;

double toLinear(double value)
{
    const double size = std::abs(value);
    const double linear = size <= straightEndEncoded
        ? size / straightSlope
        : std::pow((size + curveOffset) / (1 + curveOffset), curveExponent);
    return std::copysign(linear, value);
}

double fromLinear(double value)
{
    const double size = std::abs(value);
    const double encoded = size <= straightEndLinear
        ? size * straightSlope
        : ((1 + curveOffset) * std::pow(size, 1 / curveExponent)) - curveOffset;
    return std::copysign(encoded, value);
}

QColor fromEncoded(const Triple &rgb, double alpha)
{
    const auto limited = [](double value) { return static_cast<float>(std::clamp(value, 0.0, 1.0)); };
    return QColor::fromRgbF(limited(rgb[0]), limited(rgb[1]), limited(rgb[2]), limited(alpha));
}

QColor fromLinearParts(const Triple &rgb, double alpha)
{
    return fromEncoded({fromLinear(rgb[0]), fromLinear(rgb[1]), fromLinear(rgb[2])}, alpha);
}

Triple hslToEncoded(const Triple &hsl)
{
    const QColor color = QColor::fromHslF(
        static_cast<float>(std::fmod(std::fmod(hsl[0], fullTurn) + fullTurn, fullTurn) / fullTurn),
        static_cast<float>(std::clamp(hsl[1], 0.0, 1.0)), static_cast<float>(std::clamp(hsl[2], 0.0, 1.0)));
    return {color.redF(), color.greenF(), color.blueF()};
}

// Which of the coordinates is a hue, if any.
std::optional<std::size_t> hueIndex(ColorSpace space)
{
    switch (space) {
    case ColorSpace::Hsl:
    case ColorSpace::Hwb:
        return 0;
    case ColorSpace::Lch:
    case ColorSpace::Oklch:
        return 2;
    case ColorSpace::Srgb:
    case ColorSpace::SrgbLinear:
    case ColorSpace::Lab:
    case ColorSpace::Oklab:
        break;
    }
    return std::nullopt;
}

// A gray has no hue of its own.
bool hasNoHue(ColorSpace space, const SpaceColor &color)
{
    // Rounding leaves a little colour in a gray.
    constexpr double nothing = 0.0005;
    constexpr double nothingInLch = 0.05;
    switch (space) {
    case ColorSpace::Hsl:
        return color.parts[1] < nothing;
    case ColorSpace::Hwb:
        return color.parts[1] + color.parts[2] > 1 - nothing;
    case ColorSpace::Lch:
        return color.parts[1] < nothingInLch;
    case ColorSpace::Oklch:
        return color.parts[1] < nothing;
    case ColorSpace::Srgb:
    case ColorSpace::SrgbLinear:
    case ColorSpace::Lab:
    case ColorSpace::Oklab:
        break;
    }
    return false;
}

// Chroma and hue as the two coordinates across and up, and back.
Triple rectangular(const Triple &polar)
{
    const double angle = qDegreesToRadians(polar[2]);
    return {polar[0], polar[1] * std::cos(angle), polar[1] * std::sin(angle)};
}

Triple polar(const Triple &flat)
{
    const double hue = qRadiansToDegrees(std::atan2(flat[2], flat[1]));
    return {flat[0], std::hypot(flat[1], flat[2]), hue < 0 ? hue + fullTurn : hue};
}

} // namespace

QColor toColor(ColorSpace space, const SpaceColor &color)
{
    const Triple &parts = color.parts;
    switch (space) {
    case ColorSpace::Srgb:
        return fromEncoded(parts, color.alpha);
    case ColorSpace::SrgbLinear:
        return fromLinearParts(parts, color.alpha);
    case ColorSpace::Hsl:
        return fromEncoded(hslToEncoded(parts), color.alpha);
    case ColorSpace::Hwb: {
        const double whiteShare = std::clamp(parts[1], 0.0, 1.0);
        const double blackShare = std::clamp(parts[2], 0.0, 1.0);
        if (whiteShare + blackShare >= 1) {
            const double gray = whiteShare / (whiteShare + blackShare);
            return fromEncoded({gray, gray, gray}, color.alpha);
        }
        Triple rgb = hslToEncoded({parts[0], 1, 0.5});
        for (double &channel : rgb) {
            channel = (channel * (1 - whiteShare - blackShare)) + whiteShare;
        }
        return fromEncoded(rgb, color.alpha);
    }
    case ColorSpace::Lab: {
        const double fy = (parts[0] + labOffset) / labScale;
        const Triple roots{(parts[1] / labAcross) + fy, fy, fy - (parts[2] / labUp)};
        Triple xyz{};
        for (std::size_t i = 0; i < xyz.size(); ++i) {
            const double cube = roots[i] * roots[i] * roots[i];
            const double value = cube > labEpsilon ? cube : ((labScale * roots[i]) - labOffset) / labKappa;
            xyz[i] = value * white[i];
        }
        return fromLinearParts(multiplied(xyzToLinear, xyz), color.alpha);
    }
    case ColorSpace::Lch:
        return toColor(ColorSpace::Lab, {.parts = rectangular(parts), .alpha = color.alpha});
    case ColorSpace::Oklab: {
        Triple cone = multiplied(oklabToCone, parts);
        for (double &value : cone) {
            value = value * value * value;
        }
        return fromLinearParts(multiplied(coneToLinear, cone), color.alpha);
    }
    case ColorSpace::Oklch:
        return toColor(ColorSpace::Oklab, {.parts = rectangular(parts), .alpha = color.alpha});
    }
    return {};
}

SpaceColor fromColor(ColorSpace space, const QColor &color)
{
    const Triple encoded{color.redF(), color.greenF(), color.blueF()};
    const Triple linear{toLinear(encoded[0]), toLinear(encoded[1]), toLinear(encoded[2])};
    SpaceColor result{.parts = encoded, .alpha = color.alphaF()};
    switch (space) {
    case ColorSpace::Srgb:
        break;
    case ColorSpace::SrgbLinear:
        result.parts = linear;
        break;
    case ColorSpace::Hsl: {
        const double hue = std::max(0.0F, color.hslHueF());
        result.parts = {hue * fullTurn, color.hslSaturationF(), color.lightnessF()};
        break;
    }
    case ColorSpace::Hwb: {
        const double hue = std::max(0.0F, color.hslHueF());
        const auto [low, high] = std::ranges::minmax(encoded);
        result.parts = {hue * fullTurn, low, 1 - high};
        break;
    }
    case ColorSpace::Lab:
    case ColorSpace::Lch: {
        const Triple xyz = multiplied(linearToXyz, linear);
        Triple roots{};
        for (std::size_t i = 0; i < roots.size(); ++i) {
            const double value = xyz[i] / white[i];
            roots[i] = value > labEpsilon ? std::cbrt(value) : ((labKappa * value) + labOffset) / labScale;
        }
        const Triple lab{(labScale * roots[1]) - labOffset, labAcross * (roots[0] - roots[1]),
                         labUp * (roots[1] - roots[2])};
        result.parts = space == ColorSpace::Lab ? lab : polar(lab);
        break;
    }
    case ColorSpace::Oklab:
    case ColorSpace::Oklch: {
        Triple cone = multiplied(linearToCone, linear);
        for (double &value : cone) {
            value = std::cbrt(value);
        }
        const Triple lab = multiplied(coneToOklab, cone);
        result.parts = space == ColorSpace::Oklab ? lab : polar(lab);
        break;
    }
    }
    return result;
}

QColor mixColors(ColorSpace space, const QColor &first, double firstShare, const QColor &second, double secondShare)
{
    const double sum = firstShare + secondShare;
    const double share = secondShare / sum;
    SpaceColor from = fromColor(space, first);
    SpaceColor to = fromColor(space, second);
    const auto hue = hueIndex(space);
    if (hue) {
        if (hasNoHue(space, from)) {
            from.parts[*hue] = to.parts[*hue];
        } else if (hasNoHue(space, to)) {
            to.parts[*hue] = from.parts[*hue];
        }
    }
    const auto between = [share](double a, double b) { return a + ((b - a) * share); };
    SpaceColor mixed{.parts = {}, .alpha = between(from.alpha, to.alpha)};
    for (std::size_t i = 0; i < mixed.parts.size(); ++i) {
        if (i == hue) {
            // The shorter way around.
            constexpr double halfTurn = fullTurn / 2;
            double hueDistance = std::fmod(to.parts[i] - from.parts[i], fullTurn);
            hueDistance += hueDistance > halfTurn ? -fullTurn : hueDistance < -halfTurn ? fullTurn : 0;
            mixed.parts[i] = from.parts[i] + (hueDistance * share);
        } else if (mixed.alpha > 0) {
            // A transparent colour adds less of its own.
            mixed.parts[i] = between(from.parts[i] * from.alpha, to.parts[i] * to.alpha) / mixed.alpha;
        }
    }
    mixed.alpha *= std::min(sum, 1.0);
    return toColor(space, mixed);
}

} // namespace ao::ui
