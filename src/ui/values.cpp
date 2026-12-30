// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/values.h"

#include "ui/colorspace.h"

#include <QFontMetricsF>
#include <QHash>
#include <QRegularExpression>
#include <QtMath>

#include <algorithm>
#include <array>
#include <cmath>
#include <numbers>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr double wholePercent = 100;
constexpr double fullTurn = 360;

// Every argument that min() and the others cannot compare right away is kept until the size is known.
constexpr std::size_t mostChoices = 32;
// Colour functions inside colour functions are read by a call inside the call before it.
constexpr qsizetype mostColorBrackets = 16;

std::size_t choiceCount(const Length &length)
{
    if (!length.choices) {
        return 1;
    }
    std::size_t count = 0;
    for (const Length &choice : *length.choices) {
        count += choiceCount(choice);
    }
    return count;
}

} // namespace

// The length times the scale, plus pixels and percent. Turned round by a negative scale, the largest of several
// is the smallest.
Length adjusted(Length length, double scale, double pixels, double percent)
{
    if (!length.choices) {
        length.pixels = (length.pixels * scale) + pixels;
        length.percent = (length.percent * scale) + percent;
        return length;
    }
    length.takesLargest = length.takesLargest != (scale < 0);
    std::vector<Length> choices = *length.choices;
    for (Length &choice : choices) {
        choice = adjusted(choice, scale, pixels, percent);
    }
    length.choices = std::make_shared<const std::vector<Length>>(std::move(choices));
    return length;
}

namespace {

bool isFiniteLength(const Length &length)
{
    return std::isfinite(length.pixels) && std::isfinite(length.percent)
        && (!length.choices || std::ranges::all_of(*length.choices, isFiniteLength));
}

Length choiceOf(bool takesLargest, std::vector<Length> choices)
{
    return {.isAuto = false,
            .takesLargest = takesLargest,
            .choices = std::make_shared<const std::vector<Length>>(std::move(choices))};
}

// Works out sums such as "calc(100% - 2 * 8px)". A plain number is a length without a unit.
class LengthReader
{
public:
    LengthReader(QString text, const Units &units) : m_text(std::move(text)), m_units(units) { }

    std::optional<Length> read()
    {
        const Term term = readSum();
        m_isNumber = term.isNumber;
        skipSpace();
        if (m_isBroken || !isFiniteLength(term.length) || m_position != m_text.size()) {
            return std::nullopt;
        }
        return term.length;
    }

    // Of what was read last: whether it was a plain number.
    [[nodiscard]] bool isNumber() const { return m_isNumber; }

private:
    struct Term
    {
        Length length;
        // A plain number, which is all that lengths can be multiplied with or divided by.
        bool isNumber = false;
    };

    void skipSpace()
    {
        while (m_position < m_text.size() && m_text.at(m_position).isSpace()) {
            ++m_position;
        }
    }

    bool take(QChar c)
    {
        skipSpace();
        if (m_position >= m_text.size() || m_text.at(m_position) != c) {
            return false;
        }
        ++m_position;
        return true;
    }

    Term readSum()
    {
        Term sum = readProduct();
        while (!m_isBroken) {
            double sign = 0;
            if (take(u'+')) {
                sign = 1;
            } else if (take(u'-')) {
                sign = -1;
            } else {
                break;
            }
            const Term term = readProduct();
            if (!term.length.choices) {
                sum.length = adjusted(sum.length, 1, sign * term.length.pixels, sign * term.length.percent);
            } else if (!sum.length.choices) {
                sum.length = adjusted(term.length, sign, sum.length.pixels, sum.length.percent);
            } else {
                return broken();
            }
            sum.isNumber = sum.isNumber && term.isNumber;
        }
        return sum;
    }

    Term readProduct()
    {
        Term product = readValue();
        while (!m_isBroken) {
            if (take(u'*')) {
                const Term factor = readValue();
                if (!product.isNumber && !factor.isNumber) {
                    return broken();
                }
                const Length scaled = product.isNumber ? factor.length : product.length;
                const double scale = product.isNumber ? product.length.pixels : factor.length.pixels;
                product.length = adjusted(scaled, scale, 0, 0);
                product.isNumber = product.isNumber && factor.isNumber;
            } else if (take(u'/')) {
                const Term divisor = readValue();
                if (!divisor.isNumber || divisor.length.pixels == 0) {
                    return broken();
                }
                product.length = adjusted(product.length, 1 / divisor.length.pixels, 0, 0);
            } else {
                break;
            }
        }
        return product;
    }

    Term readValue()
    {
        skipSpace();
        const QStringView number
            = takeWhile([](QChar c) { return c.isDigit() || c == u'.' || c == u'-' || c == u'+'; });
        const QStringView word = takeWhile([](QChar c) { return c.isLetter() || c == u'%'; });
        if (!number.isEmpty()) {
            bool isNumber = false;
            const double value = number.toDouble(&isNumber);
            return isNumber ? withUnit(value, word) : broken();
        }
        // Every bracket is read by a call inside the call before it, and the stack has an end.
        constexpr int deepestNesting = 100;
        if (m_nesting == deepestNesting || !take(u'(')) {
            return broken();
        }
        ++m_nesting;
        const Term result = callFunction(word);
        --m_nesting;
        return result;
    }

    template<typename Condition> QStringView takeWhile(Condition belongs)
    {
        const auto start = m_position;
        while (m_position < m_text.size() && belongs(m_text.at(m_position))) {
            ++m_position;
        }
        return QStringView(m_text).sliced(start, m_position - start);
    }

    Term broken()
    {
        m_isBroken = true;
        return {.length = {.isAuto = false}};
    }

    Term callFunction(QStringView name)
    {
        std::vector<Length> values;
        bool areNumbers = true;
        do {
            const Term value = readSum();
            values.push_back(value.length);
            areNumbers = areNumbers && value.isNumber;
        } while (take(u','));
        if (!take(u')')) {
            return broken();
        }
        if (name.isEmpty() || name == u"calc") {
            return values.size() == 1 ? Term{.length = values.front(), .isNumber = areNumbers} : broken();
        }

        constexpr std::size_t clampArguments = 3;
        const bool isMinimum = name == u"min";
        const bool isClamp = name == u"clamp" && values.size() == clampArguments;
        if (!isMinimum && name != u"max" && !isClamp) {
            return broken();
        }
        // Pixels and percentages can only be compared once the size is known.
        const auto isPlain = [](const Length &value) { return !value.choices; };
        const bool areKnown = std::ranges::all_of(values, isPlain)
            && (std::ranges::all_of(values, [](const Length &value) { return value.percent == 0; })
                || std::ranges::all_of(values, [](const Length &value) { return value.pixels == 0; }));
        if (areKnown) {
            const auto smaller
                = [](const Length &a, const Length &b) { return a.pixels + a.percent < b.pixels + b.percent; };
            Length result;
            if (isClamp) {
                const Length upper = std::min(values.at(1), values.at(2), smaller);
                result = std::max(values.at(0), upper, smaller);
            } else {
                result = isMinimum ? std::ranges::min(values, smaller) : std::ranges::max(values, smaller);
            }
            return {.length = result, .isNumber = areNumbers};
        }
        const Length result = isClamp ? choiceOf(true, {values.at(0), choiceOf(false, {values.at(1), values.at(2)})})
                                      : choiceOf(!isMinimum, std::move(values));
        return choiceCount(result) > mostChoices ? broken() : Term{.length = result};
    }

    Term withUnit(double value, QStringView unit)
    {
        const QSizeF &viewport = m_units.viewport;
        if (unit == u"%") {
            return {.length = {.isAuto = false, .percent = value}};
        }
        double scale = 0;
        if (unit.isEmpty()) {
            scale = 1;
        } else if (unit == u"px") {
            scale = m_units.zoom;
        } else if (unit == u"em") {
            scale = m_units.fontSize;
        } else if (unit == u"ch") {
            scale
                = m_units.font != nullptr ? QFontMetricsF(*m_units.font).horizontalAdvance(u'0') : m_units.fontSize / 2;
        } else if (unit == u"ex") {
            scale = m_units.font != nullptr ? QFontMetricsF(*m_units.font).xHeight() : m_units.fontSize / 2;
        } else if (unit == u"rem") {
            scale = m_units.rootFontSize;
        } else if (unit == u"vw") {
            scale = viewport.width() / wholePercent;
        } else if (unit == u"vh") {
            scale = viewport.height() / wholePercent;
        } else if (unit == u"vmin") {
            scale = std::min(viewport.width(), viewport.height()) / wholePercent;
        } else if (unit == u"vmax") {
            scale = std::max(viewport.width(), viewport.height()) / wholePercent;
        } else {
            return broken();
        }
        return {.length = {.isAuto = false, .pixels = value * scale}, .isNumber = unit.isEmpty()};
    }

    QString m_text;
    Units m_units;
    qsizetype m_position = 0;
    int m_nesting = 0;
    bool m_isBroken = false;
    bool m_isNumber = false;
};

// A number or a percentage as a share of the whole, for colours.
std::optional<float> readShare(const QString &text, double whole)
{
    const bool isPercent = text.endsWith(u'%');
    return readNumber(isPercent ? text.chopped(1) : text).transform([isPercent, whole](double value) {
        return static_cast<float>(std::clamp(value / (isPercent ? wholePercent : whole), 0.0, 1.0));
    });
}

// A plain number means degrees.
std::optional<float> readHue(const QString &text)
{
    const auto number = readNumber(text);
    return (number ? number : readAngle(text)).transform([](double degrees) {
        const double turned = std::fmod(degrees, fullTurn);
        return static_cast<float>((turned < 0 ? turned + fullTurn : turned) / fullTurn);
    });
}

// What "50%" and "50" stand for in one part of a colour function.
struct ColorPart
{
    double ofPercent = 0;
    double ofNumber = 1;
    bool isHue = false;
};

struct ColorModel
{
    ColorSpace space = ColorSpace::Srgb;
    std::array<ColorPart, colorCoordinates> parts;
};

// "hwb(...)", "lab(...)", "lch(...)", "oklab(...)" and "oklch(...)".
std::optional<QColor> readSpaceColor(const FunctionCall &call)
{
    constexpr ColorPart hue{.isHue = true};
    // The percentages that CSS gives for 100% of each part; a share can be written without the sign.
    constexpr ColorPart share{.ofPercent = 0.01, .ofNumber = 0.01};
    constexpr ColorPart lightness{.ofPercent = 1, .ofNumber = 1};
    constexpr ColorPart labAxis{.ofPercent = 1.25, .ofNumber = 1};
    constexpr ColorPart chroma{.ofPercent = 1.5, .ofNumber = 1};
    constexpr ColorPart okLightness{.ofPercent = 0.01, .ofNumber = 1};
    constexpr ColorPart okAxis{.ofPercent = 0.004, .ofNumber = 1};
    static const QHash<QString, ColorModel> models{
        {u"hwb"_s, {.space = ColorSpace::Hwb, .parts = {hue, share, share}}},
        {u"lab"_s, {.space = ColorSpace::Lab, .parts = {lightness, labAxis, labAxis}}},
        {u"lch"_s, {.space = ColorSpace::Lch, .parts = {lightness, chroma, hue}}},
        {u"oklab"_s, {.space = ColorSpace::Oklab, .parts = {okLightness, okAxis, okAxis}}},
        {u"oklch"_s, {.space = ColorSpace::Oklch, .parts = {okLightness, okAxis, hue}}},
    };
    const auto model = models.constFind(call.name);
    const QString joined = QString(call.arguments.join(u' ')).replace(u'/', u" / "_s);
    QStringList words = splitValue(joined, u' ');
    words.removeAll(QString());
    constexpr qsizetype withoutAlpha = 3;
    constexpr qsizetype withAlpha = 5;
    const bool hasAlpha = words.size() == withAlpha && words.at(withoutAlpha) == u"/";
    if (model == models.cend() || (words.size() != withoutAlpha && !hasAlpha)) {
        return std::nullopt;
    }
    SpaceColor color;
    for (std::size_t i = 0; i < color.parts.size(); ++i) {
        const QString &word = words.at(static_cast<qsizetype>(i));
        const ColorPart &part = model->parts[i];
        const bool isPercent = word.endsWith(u'%');
        std::optional<double> value;
        if (word == u"none") {
            value = 0;
        } else if (part.isHue) {
            value = readNumber(word);
            value = value ? value : readAngle(word);
        } else {
            value = readNumber(isPercent ? word.chopped(1) : word);
        }
        if (!value) {
            return std::nullopt;
        }
        color.parts[i] = part.isHue ? *value : *value * (isPercent ? part.ofPercent : part.ofNumber);
    }
    if (hasAlpha) {
        const auto alpha = readShare(words.last(), 1);
        if (!alpha) {
            return std::nullopt;
        }
        color.alpha = *alpha;
    }
    return toColor(model->space, color);
}

// "color-mix(in oklab, red 30%, blue)".
std::optional<QColor> readColorMix(const QStringList &arguments)
{
    static const QHash<QString, ColorSpace> spaces{
        {u"srgb"_s, ColorSpace::Srgb},   {u"srgb-linear"_s, ColorSpace::SrgbLinear},
        {u"hsl"_s, ColorSpace::Hsl},     {u"hwb"_s, ColorSpace::Hwb},
        {u"lab"_s, ColorSpace::Lab},     {u"lch"_s, ColorSpace::Lch},
        {u"oklab"_s, ColorSpace::Oklab}, {u"oklch"_s, ColorSpace::Oklch},
    };
    constexpr qsizetype withColors = 3;
    if (arguments.size() != withColors) {
        return std::nullopt;
    }
    QStringList method = arguments.first().simplified().split(u' ');
    // Hues only go the shorter way, which is what happens when nothing is said.
    if (method.size() > 2 && method.sliced(2) == QStringList{u"shorter"_s, u"hue"_s}) {
        method.resize(2);
    }
    if (method.size() != 2 || method.first() != u"in" || !spaces.contains(method.last())) {
        return std::nullopt;
    }
    std::array<QColor, 2> colors;
    std::array<std::optional<double>, 2> shares;
    for (std::size_t i = 0; i < colors.size(); ++i) {
        const QStringList words = splitValue(arguments.at(static_cast<qsizetype>(i) + 1).trimmed(), u' ');
        for (const QString &word : words) {
            if (word.endsWith(u'%') && !word.startsWith(u"calc")) {
                const auto percent = readNumber(word.chopped(1));
                if (!percent || *percent < 0 || *percent > wholePercent || shares[i]) {
                    return std::nullopt;
                }
                shares[i] = *percent / wholePercent;
            } else if (!word.isEmpty()) {
                const auto color = readColor(word);
                if (!color || colors[i].isValid()) {
                    return std::nullopt;
                }
                colors[i] = *color;
            }
        }
        if (!colors[i].isValid()) {
            return std::nullopt;
        }
    }
    const auto [one, other] = shares;
    // A share that is not given is what the other leaves.
    const double first = one ? *one : other ? 1 - *other : 0.5;
    const double second = other.value_or(1 - first);
    if (first + second <= 0) {
        return std::nullopt;
    }
    return mixColors(spaces.value(method.last()), colors[0], first, colors[1], second);
}

std::optional<QColor> readColorFunction(const FunctionCall &call)
{
    if (call.name == u"color-mix") {
        return readColorMix(call.arguments);
    }
    // Both "rgb(1, 2, 3)" and "rgb(1 2 3 / 50%)" are allowed.
    const QString joined = QString(call.arguments.join(u' ')).replace(u'/', u' ');
    QStringList parts = splitValue(joined, u' ');
    parts.removeAll(QString());
    const bool isRgb = call.name == u"rgb" || call.name == u"rgba";
    const bool isHsl = call.name == u"hsl" || call.name == u"hsla";
    constexpr qsizetype withAlpha = 4;
    if (!isRgb && !isHsl) {
        return readSpaceColor(call);
    }
    if (parts.size() != withAlpha && parts.size() != withAlpha - 1) {
        return std::nullopt;
    }
    constexpr double maximumChannel = 255;
    const double whole = isRgb ? maximumChannel : wholePercent;
    const auto first = isRgb ? readShare(parts.at(0), whole) : readHue(parts.at(0));
    const auto second = readShare(parts.at(1), whole);
    const auto third = readShare(parts.at(2), whole);
    const auto alpha = readShare(parts.value(withAlpha - 1, u"1"_s), 1);
    if (!first || !second || !third || !alpha) {
        return std::nullopt;
    }
    return isRgb ? QColor::fromRgbF(*first, *second, *third, *alpha)
                 : QColor::fromHslF(*first, *second, *third, *alpha);
}

std::optional<QList<double>> readNumbers(const QStringList &texts)
{
    QList<double> numbers;
    for (const QString &text : texts) {
        const auto number = readNumber(text);
        if (!number) {
            return std::nullopt;
        }
        numbers.append(*number);
    }
    return numbers;
}

bool readLinearShape(const QString &shape, const Units &units, Gradient &gradient)
{
    if (!shape.startsWith(u"to ")) {
        const auto angle = readAngle(shape);
        gradient.angle = angle.value_or(gradient.angle);
        return angle.has_value();
    }
    const auto end = readPoint(shape.section(u' ', 1), units);
    if (!end) {
        return false;
    }
    const QPointF direction(end->front().percent - (wholePercent / 2), end->back().percent - (wholePercent / 2));
    gradient.angle = qRadiansToDegrees(std::atan2(direction.x(), -direction.y()));
    if (direction.x() != 0 && direction.y() != 0) {
        gradient.corner = direction;
    }
    return true;
}

// The part before the colours: a direction, a shape or a starting angle.
bool readGradientShape(const QString &text, const Units &units, Gradient &gradient)
{
    const QString center = text.section(u"at "_s, 1);
    if (!center.isEmpty()) {
        const auto point = readPoint(center, units);
        if (!point) {
            return false;
        }
        gradient.centerX = point->front();
        gradient.centerY = point->back();
    }
    const QString shape = text.section(u"at "_s, 0, 0).trimmed();
    switch (gradient.kind) {
    case Gradient::Kind::Linear:
        return readLinearShape(shape, units, gradient);
    case Gradient::Kind::Radial:
        gradient.isCircle = shape == u"circle";
        return gradient.isCircle || shape.isEmpty() || shape == u"ellipse";
    case Gradient::Kind::Conic: {
        const auto angle = readAngle(shape.isEmpty() ? u"0"_s : shape.section(u' ', 1));
        gradient.angle = angle.value_or(0);
        return angle.has_value() && (shape.isEmpty() || shape.startsWith(u"from "));
    }
    }
    return false;
}

// A conic gradient's stops can be angles; they are kept as a share of the full turn.
std::optional<Length> readStopPosition(const QString &text, const Units &units)
{
    if (const auto angle = readAngle(text); angle && text != u"0") {
        return Length{.isAuto = false, .percent = *angle * wholePercent / fullTurn};
    }
    return readLength(text, units);
}

bool readStops(const QStringList &texts, const Units &units, Gradient &gradient)
{
    for (const QString &text : texts) {
        const QStringList parts = splitValue(text, u' ');
        const auto color = readColor(parts.first());
        if (!color) {
            return false;
        }
        if (parts.size() == 1) {
            gradient.stops.append({.color = *color, .position = {}});
        }
        // Two positions make a stripe of one colour.
        for (qsizetype i = 1; i < parts.size(); ++i) {
            const auto position = readStopPosition(parts.at(i), units);
            if (!position) {
                return false;
            }
            gradient.stops.append({.color = *color, .position = *position});
        }
    }
    return !gradient.stops.isEmpty() && gradient.stops.size() <= Gradient::maximumStops;
}

// The amount at which a filter function changes nothing.
double neutralAmount(FilterStep::Kind kind)
{
    switch (kind) {
    case FilterStep::Kind::Brightness:
    case FilterStep::Kind::Contrast:
    case FilterStep::Kind::Opacity:
    case FilterStep::Kind::Saturate:
        return 1;
    case FilterStep::Kind::Blur:
    case FilterStep::Kind::Grayscale:
    case FilterStep::Kind::HueRotate:
    case FilterStep::Kind::Invert:
    case FilterStep::Kind::Sepia:
    case FilterStep::Kind::DropShadow:
        break;
    }
    return 0;
}

// A length that cannot be given in percent.
std::optional<double> readPixels(const QString &text, const Units &units)
{
    const auto length = readLength(text, units);
    return length && length->isFixed() ? std::optional(length->pixels) : std::nullopt;
}

std::optional<double> readAmount(FilterStep::Kind kind, const QString &text, const Units &units)
{
    if (kind == FilterStep::Kind::HueRotate) {
        return readAngle(text);
    }
    if (kind == FilterStep::Kind::Blur) {
        const auto radius = readPixels(text, units);
        return radius && *radius >= 0 ? radius : std::nullopt;
    }
    const bool isPercent = text.endsWith(u'%');
    const auto amount = readNumber(isPercent ? text.chopped(1) : text);
    if (!amount || *amount < 0) {
        return std::nullopt;
    }
    return isPercent ? *amount / wholePercent : *amount;
}

bool readLengthsInto(QList<Length> &lengths, const QStringList &texts, const Units &units)
{
    for (const QString &text : texts) {
        const auto length = readLength(text, units);
        if (!length) {
            return false;
        }
        lengths.append(*length);
    }
    return true;
}

bool readPolygon(const QStringList &points, const Units &units, ClipShape &shape)
{
    shape.kind = ClipShape::Kind::Polygon;
    const bool isRead = std::ranges::all_of(points, [&shape, &units](const QString &point) {
        const QStringList numbers = splitValue(point, u' ');
        return numbers.size() == 2 && readLengthsInto(shape.lengths, numbers, units);
    });
    return isRead && points.size() <= ClipShape::maximumPoints;
}

bool readEllipse(const QString &text, const Units &units, ClipShape &shape)
{
    shape.kind = ClipShape::Kind::Ellipse;
    QStringList radii = splitValue(text.section(u"at "_s, 0, 0), u' ');
    if (radii.first().isEmpty()) {
        // Auto reaches to the closest side.
        radii = QStringList{u"auto"_s};
    }
    const qsizetype mostRadii = shape.isCircle ? 1 : 2;
    if (radii.size() > mostRadii) {
        return false;
    }
    radii = QStringList{radii.first(), radii.last()};
    const QString center = text.section(u"at "_s, 1);
    const auto point = readPoint(center.isEmpty() ? u"center"_s : center, units);
    if (!point || !readLengthsInto(shape.lengths, radii, units)) {
        return false;
    }
    shape.lengths.append({point->front(), point->back()});
    return true;
}

bool readInset(const QString &text, const Units &units, ClipShape &shape)
{
    shape.kind = ClipShape::Kind::Inset;
    const QStringList insets = splitValue(text.section(u"round "_s, 0, 0), u' ');
    const QString &top = insets.first();
    const QString right = insets.value(1, top);
    constexpr qsizetype leftIndex = 3;
    const QString round = text.section(u"round "_s, 1);
    const auto radius = readLength(round.isEmpty() ? u"0"_s : round, units);
    shape.radius = radius.value_or(shape.radius);
    return radius.has_value() && insets.size() <= leftIndex + 1
        && readLengthsInto(shape.lengths, {top, right, insets.value(2, top), insets.value(leftIndex, right)}, units);
}

std::optional<TransformStep> readTranslate(const FunctionCall &call, const Units &units)
{
    QList<Length> lengths;
    for (const QString &argument : call.arguments) {
        const auto length = readLength(argument, units);
        if (!length) {
            return std::nullopt;
        }
        lengths.append(*length);
    }
    const Length zero{.isAuto = false};
    TransformStep step{.kind = TransformStep::Kind::Translate, .numbers = {0}};
    if (call.name == u"translateY") {
        step.y = lengths.first();
    } else if (call.name == u"translateZ") {
        step.numbers.first() = lengths.first().pixels;
    } else {
        step.x = lengths.first();
        step.y = lengths.value(1, zero);
        step.numbers.first() = lengths.value(2, zero).pixels;
    }
    return step;
}

std::optional<TransformStep> readScale(const FunctionCall &call)
{
    const auto numbers = readNumbers(call.arguments);
    if (!numbers) {
        return std::nullopt;
    }
    const double first = numbers->first();
    TransformStep step{.kind = TransformStep::Kind::Scale, .numbers = {}};
    if (call.name == u"scaleX") {
        step.numbers = {first, 1, 1};
    } else if (call.name == u"scaleY") {
        step.numbers = {1, first, 1};
    } else if (call.name == u"scaleZ") {
        step.numbers = {1, 1, first};
    } else {
        step.numbers = {first, numbers->value(1, first), numbers->value(2, 1)};
    }
    return step;
}

std::optional<TransformStep> readRotate(const FunctionCall &call)
{
    const auto angle = readAngle(call.arguments.last());
    if (!angle) {
        return std::nullopt;
    }
    QList<double> axis{0, 0, 1};
    if (call.name == u"rotateX") {
        axis = {1, 0, 0};
    } else if (call.name == u"rotateY") {
        axis = {0, 1, 0};
    } else if (call.name == u"rotate3d") {
        const auto numbers = readNumbers(call.arguments.first(call.arguments.size() - 1));
        if (!numbers || numbers->size() != axis.size()) {
            return std::nullopt;
        }
        axis = *numbers;
    }
    axis.append(*angle);
    return TransformStep{.kind = TransformStep::Kind::Rotate, .numbers = axis};
}

std::optional<TransformStep> readSkew(const FunctionCall &call)
{
    const auto first = readAngle(call.arguments.first());
    const auto second = readAngle(call.arguments.value(1, u"0deg"_s));
    if (!first || !second) {
        return std::nullopt;
    }
    const bool onlyY = call.name == u"skewY";
    return TransformStep{.kind = TransformStep::Kind::Skew, .numbers = {onlyY ? 0 : *first, onlyY ? *first : *second}};
}

QList<double> identityNumbers()
{
    return {1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1};
}

std::optional<TransformStep> readMatrix(const FunctionCall &call)
{
    const auto numbers = readNumbers(call.arguments);
    constexpr qsizetype flatSize = 6;
    constexpr qsizetype fullSize = 16;
    if (!numbers || (numbers->size() != flatSize && numbers->size() != fullSize)) {
        return std::nullopt;
    }
    TransformStep step{.kind = TransformStep::Kind::Matrix, .numbers = *numbers};
    if (numbers->size() == flatSize) {
        // matrix(a, b, c, d, x, y) names six places of the full matrix, counted column by column.
        constexpr std::array<qsizetype, flatSize> places{0, 1, 4, 5, 12, 13};
        step.numbers = identityNumbers();
        for (std::size_t i = 0; i < places.size(); ++i) {
            step.numbers[places.at(i)] = numbers->at(static_cast<qsizetype>(i));
        }
    }
    return step;
}

std::optional<TransformStep> readTransformStep(const FunctionCall &call, const Units &units)
{
    // How many arguments each function can have.
    static const QHash<QString, QList<qsizetype>> functions{
        {u"translate"_s, {1, 2}}, {u"translate3d"_s, {3}}, {u"translateX"_s, {1}}, {u"translateY"_s, {1}},
        {u"translateZ"_s, {1}},   {u"scale"_s, {1, 2}},    {u"scale3d"_s, {3}},    {u"scaleX"_s, {1}},
        {u"scaleY"_s, {1}},       {u"scaleZ"_s, {1}},      {u"rotate"_s, {1}},     {u"rotate3d"_s, {4}},
        {u"rotateX"_s, {1}},      {u"rotateY"_s, {1}},     {u"rotateZ"_s, {1}},    {u"skew"_s, {1, 2}},
        {u"skewX"_s, {1}},        {u"skewY"_s, {1}},       {u"matrix"_s, {6}},     {u"matrix3d"_s, {16}},
        {u"perspective"_s, {1}},
    };
    if (!functions.value(call.name).contains(call.arguments.size())) {
        return std::nullopt;
    }
    if (call.name.startsWith(u"translate")) {
        return readTranslate(call, units);
    }
    if (call.name.startsWith(u"scale")) {
        return readScale(call);
    }
    if (call.name.startsWith(u"rotate")) {
        return readRotate(call);
    }
    if (call.name.startsWith(u"skew")) {
        return readSkew(call);
    }
    if (call.name.startsWith(u"matrix")) {
        return readMatrix(call);
    }
    // A distance of nothing would put everything infinitely far away.
    const auto distance = readPixels(call.arguments.first(), units);
    return distance && *distance > 0
        ? std::optional(TransformStep{.kind = TransformStep::Kind::Perspective, .numbers = {*distance}})
        : std::nullopt;
}

void applyStep(const TransformStep &step, QSizeF size, QMatrix4x4 &matrix)
{
    const auto number = [&step](qsizetype index) { return static_cast<float>(step.numbers.at(index)); };
    switch (step.kind) {
    case TransformStep::Kind::Translate:
        matrix.translate(static_cast<float>(step.x.resolveOrZero(size.width())),
                         static_cast<float>(step.y.resolveOrZero(size.height())), number(0));
        break;
    case TransformStep::Kind::Scale:
        matrix.scale(number(0), number(1), number(2));
        break;
    case TransformStep::Kind::Rotate:
        matrix.rotate(number(step.numbers.size() - 1), number(0), number(1), number(2));
        break;
    case TransformStep::Kind::Skew: {
        QMatrix4x4 skew;
        skew(0, 1) = static_cast<float>(std::tan(qDegreesToRadians(step.numbers.at(0))));
        skew(1, 0) = static_cast<float>(std::tan(qDegreesToRadians(step.numbers.at(1))));
        matrix *= skew;
        break;
    }
    case TransformStep::Kind::Perspective: {
        QMatrix4x4 perspective;
        constexpr int lastRow = 3;
        perspective(lastRow, 2) = -1 / number(0);
        matrix *= perspective;
        break;
    }
    case TransformStep::Kind::Matrix: {
        QMatrix4x4 full;
        constexpr int side = 4;
        for (int i = 0; i < step.numbers.size(); ++i) {
            full(i % side, i / side) = number(i);
        }
        matrix *= full;
        break;
    }
    case TransformStep::Kind::Mix:
        break;
    }
}

// A matrix of two dimensions as a place, a size, a turn and a slant.
struct Parts
{
    QPointF place;
    double width = 1;
    double height = 1;
    double angle = 0;
    double slant = 0;
};

// Nothing for a matrix that leaves no area, or that is not flat.
std::optional<Parts> partsOf(const QMatrix4x4 &matrix)
{
    constexpr int moveColumn = 3;
    const bool isFlat = matrix(2, 0) == 0 && matrix(2, 1) == 0 && matrix(2, 2) == 1 && matrix(2, moveColumn) == 0
        && matrix(0, 2) == 0 && matrix(1, 2) == 0 && matrix.isAffine();
    double a = matrix(0, 0);
    double b = matrix(1, 0);
    double c = matrix(0, 1);
    double d = matrix(1, 1);
    const double determinant = (a * d) - (b * c);
    if (!isFlat || qFuzzyIsNull(determinant)) {
        return std::nullopt;
    }
    Parts parts{.place = {matrix(0, moveColumn), matrix(1, moveColumn)}};
    parts.width = std::copysign(std::hypot(a, b), determinant);
    a /= parts.width;
    b /= parts.width;
    const double shear = (a * c) + (b * d);
    c -= a * shear;
    d -= b * shear;
    parts.height = std::hypot(c, d);
    parts.slant = shear / parts.height;
    parts.angle = std::atan2(b, a);
    return parts;
}

QMatrix4x4 matrixOfParts(const Parts &parts)
{
    const auto cosine = static_cast<float>(std::cos(parts.angle));
    const auto sine = static_cast<float>(std::sin(parts.angle));
    QMatrix4x4 result;
    result.translate(static_cast<float>(parts.place.x()), static_cast<float>(parts.place.y()));
    result *= QMatrix4x4(cosine, -sine, 0, 0, sine, cosine, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1);
    result *= QMatrix4x4(1, static_cast<float>(parts.slant), 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1);
    result.scale(static_cast<float>(parts.width), static_cast<float>(parts.height));
    return result;
}

QMatrix4x4 mixedMatrix(const QMatrix4x4 &from, const QMatrix4x4 &to, double progress)
{
    const auto a = partsOf(from);
    auto b = partsOf(to);
    if (!a || !b) {
        return progress < 0.5 ? from : to;
    }
    // Turns go the shorter way round.
    b->angle = a->angle + std::remainder(b->angle - a->angle, 2 * std::numbers::pi);
    return matrixOfParts({.place = between(a->place, b->place, progress),
                          .width = between(a->width, b->width, progress),
                          .height = between(a->height, b->height, progress),
                          .angle = between(a->angle, b->angle, progress),
                          .slant = between(a->slant, b->slant, progress)});
}

// A transform that is itself partway between two others is taken as the nearer one, so that transitions which are
// interrupted again and again do not pile up.
Transform unmixed(const Transform &transform)
{
    if (transform.size() == 1 && transform.first().kind == TransformStep::Kind::Mix) {
        const TransformStep &mix = transform.first();
        return mix.ends->at(mix.numbers.first() < 0.5 ? 0 : 1);
    }
    return transform;
}

Transform mixOf(const Transform &from, const Transform &to, double progress)
{
    auto ends = std::make_shared<const std::array<Transform, 2>>(std::array{unmixed(from), unmixed(to)});
    return {TransformStep{.kind = TransformStep::Kind::Mix, .numbers = {progress}, .ends = std::move(ends)}};
}

// The step that changes nothing, to animate from or to when the other side has more steps.
TransformStep neutral(const TransformStep &step)
{
    TransformStep result = step;
    result.x = {.isAuto = false};
    result.y = {.isAuto = false};
    switch (step.kind) {
    case TransformStep::Kind::Scale:
        result.numbers.fill(1);
        break;
    case TransformStep::Kind::Rotate:
        result.numbers.last() = 0;
        break;
    case TransformStep::Kind::Matrix:
        result.numbers = identityNumbers();
        break;
    case TransformStep::Kind::Translate:
    case TransformStep::Kind::Skew:
        result.numbers.fill(0);
        break;
    case TransformStep::Kind::Perspective:
    case TransformStep::Kind::Mix:
        break;
    }
    return result;
}

} // namespace

std::optional<double> Length::resolve(std::optional<double> whole) const
{
    if (isAuto || (percent != 0 && !whole)) {
        return std::nullopt;
    }
    if (choices) {
        std::optional<double> result;
        for (const Length &choice : *choices) {
            const auto value = choice.resolve(whole);
            if (!value) {
                return std::nullopt;
            }
            result = !result ? *value : takesLargest ? std::max(*result, *value) : std::min(*result, *value);
        }
        return result;
    }
    return pixels + (percent * whole.value_or(0) / wholePercent);
}

QMatrix4x4 toMatrix(const Transform &transform, QSizeF size)
{
    QMatrix4x4 matrix;
    for (const TransformStep &step : transform) {
        if (step.kind == TransformStep::Kind::Mix) {
            matrix *= mixedMatrix(toMatrix(step.ends->front(), size), toMatrix(step.ends->back(), size),
                                  step.numbers.first());
            continue;
        }
        applyStep(step, size, matrix);
    }
    return matrix;
}

std::optional<Length> readLength(const QString &text, const Units &units)
{
    if (text == u"auto" || text == u"none") {
        return Length{};
    }
    return LengthReader(text, units).read();
}

qsizetype closingBracket(QStringView text, qsizetype start, QChar open, QChar close)
{
    int depth = 1;
    QChar quote;
    for (qsizetype i = start; i < text.size(); ++i) {
        const QChar c = text.at(i);
        if (!quote.isNull()) {
            quote = c == quote ? QChar() : quote;
        } else if (c == u'"' || c == u'\'') {
            quote = c;
        } else if (c == open) {
            ++depth;
        } else if (c == close && --depth == 0) {
            return i;
        }
    }
    return -1;
}

std::optional<double> readNumber(const QString &text)
{
    bool isNumber = false;
    const double value = text.toDouble(&isNumber);
    if (isNumber) {
        return std::isfinite(value) ? std::optional(value) : std::nullopt;
    }
    if (!text.contains(u'(')) {
        return std::nullopt;
    }
    LengthReader reader(text, {});
    const auto sum = reader.read();
    return sum && reader.isNumber() && !sum->choices ? std::optional(sum->pixels) : std::nullopt;
}

std::optional<QColor> readColor(const QString &text)
{
    if (text.count(u'(') > mostColorBrackets) {
        return std::nullopt;
    }
    if (const auto call = readFunction(text)) {
        return readColorFunction(*call);
    }
    QString name = text;
    constexpr qsizetype shortWithAlpha = 5;
    constexpr qsizetype longWithAlpha = 9;
    if (text.startsWith(u'#') && (text.size() == shortWithAlpha || text.size() == longWithAlpha)) {
        // CSS puts the alpha digits last, Qt puts them first.
        const qsizetype digits = text.size() == shortWithAlpha ? 1 : 2;
        QString alpha = text.last(digits);
        QString color = text.sliced(1, text.size() - 1 - digits);
        if (digits == 1) {
            alpha += alpha;
            QString full;
            for (const QChar c : std::as_const(color)) {
                full += QString(2, c);
            }
            color = full;
        }
        name = u"#"_s + alpha + color;
    }
    if (name == u"rebeccapurple") {
        // The one CSS colour name Qt does not know.
        name = u"#663399"_s;
    }
    const QColor color = QColor::fromString(name);
    return color.isValid() ? std::optional(color) : std::nullopt;
}

std::optional<double> readAngle(const QString &text)
{
    if (text == u"0") {
        return 0;
    }
    static const QRegularExpression angle(u"^([-+]?[0-9]*\\.?[0-9]+)(deg|rad|turn|grad)$"_s);
    const QRegularExpressionMatch match = angle.match(text);
    if (!match.hasMatch()) {
        return std::nullopt;
    }
    const double value = match.captured(1).toDouble();
    const QString unit = match.captured(2);
    constexpr double gradiansPerTurn = 400;
    return unit == u"rad" ? qRadiansToDegrees(value)
        : unit == u"turn" ? value * fullTurn
        : unit == u"grad" ? value * fullTurn / gradiansPerTurn
                          : value;
}

std::optional<std::chrono::milliseconds> readTime(const QString &text)
{
    static const QRegularExpression time(u"^(-?[0-9]*\\.?[0-9]+)(m?s)$"_s);
    const QRegularExpressionMatch match = time.match(text);
    if (!match.hasMatch()) {
        return std::nullopt;
    }
    const double value = match.captured(1).toDouble();
    const std::chrono::duration<double, std::milli> milliseconds(match.captured(2) == u"s" ? value * 1000 : value);
    // Leaves room to add a delay to a duration.
    constexpr int room = 4;
    const std::chrono::duration<double, std::milli> longest = std::chrono::milliseconds::max() / room;
    if (std::chrono::abs(milliseconds) > longest) {
        return std::nullopt;
    }
    return std::chrono::round<std::chrono::milliseconds>(milliseconds);
}

double Timing::at(double progress) const
{
    if (!points.isEmpty()) {
        // Before the first point and after the last one, the line there goes on.
        const auto above = std::ranges::upper_bound(points, progress, {}, &QPointF::x);
        const auto index = std::clamp<qsizetype>(above - points.begin(), 1, points.size() - 1);
        const QPointF from = points.at(index - 1);
        const QPointF to = points.at(index);
        if (to.x() == from.x()) {
            return progress < to.x() ? from.y() : to.y();
        }
        return from.y() + ((progress - from.x()) / (to.x() - from.x()) * (to.y() - from.y()));
    }
    if (stepCount == 0) {
        return curve.valueForProgress(progress);
    }
    const double step = std::floor(progress * stepCount) + (jumpsAtStart ? 1 : 0);
    return std::min(step / stepCount, 1.0);
}

namespace {

// The stops of linear(): a value, which percentages may follow to say where it stands.
std::optional<Timing> readPoints(const QStringList &stops)
{
    // A value and two places.
    constexpr qsizetype mostWords = 3;
    Timing timing;
    // Stops that do not say where they stand are spread out between those that do.
    QList<bool> isPlaced;
    for (const QString &stop : stops) {
        const QStringList words = splitValue(stop, u' ');
        const auto value = words.isEmpty() ? std::nullopt : readNumber(words.first());
        if (!value || words.size() > mostWords) {
            return std::nullopt;
        }
        for (qsizetype i = 1; i < std::max<qsizetype>(words.size(), 2); ++i) {
            double place = 0;
            if (i < words.size()) {
                const auto percent = words.at(i).endsWith(u'%') ? readNumber(words.at(i).chopped(1)) : std::nullopt;
                if (!percent) {
                    return std::nullopt;
                }
                place = *percent / wholePercent;
            }
            timing.points.append({place, *value});
            isPlaced.append(i < words.size());
        }
    }
    if (stops.size() < 2) {
        return std::nullopt;
    }

    if (!isPlaced.first()) {
        timing.points.first().setX(0);
        isPlaced.first() = true;
    }
    if (!isPlaced.last()) {
        timing.points.last().setX(1);
        isPlaced.last() = true;
    }
    qsizetype placed = 0;
    for (qsizetype i = 1; i < timing.points.size(); ++i) {
        if (!isPlaced.at(i)) {
            continue;
        }
        // No stop stands before the one ahead of it.
        const double start = timing.points.at(placed).x();
        const double end = std::max(start, timing.points.at(i).x());
        for (qsizetype n = placed + 1; n <= i; ++n) {
            timing.points[n].setX(
                start + ((end - start) * static_cast<double>(n - placed) / static_cast<double>(i - placed)));
        }
        placed = i;
    }
    return timing;
}

} // namespace

std::optional<Timing> readTiming(const QString &text)
{
    struct NamedCurve
    {
        QStringView name;
        QPointF first;
        QPointF second;
    };
    static constexpr std::array<NamedCurve, 4> namedCurves{{
        {.name = u"ease", .first = {0.25, 0.1}, .second = {0.25, 1}},
        {.name = u"ease-in", .first = {0.42, 0}, .second = {1, 1}},
        {.name = u"ease-out", .first = {0, 0}, .second = {0.58, 1}},
        {.name = u"ease-in-out", .first = {0.42, 0}, .second = {0.58, 1}},
    }};
    const auto bezier = [](QPointF first, QPointF second) {
        Timing timing{.curve = QEasingCurve(QEasingCurve::BezierSpline)};
        timing.curve.addCubicBezierSegment(first, second, {1, 1});
        return timing;
    };
    if (text == u"linear") {
        return Timing{};
    }
    if (const auto *curve = std::ranges::find(namedCurves, QStringView(text), &NamedCurve::name);
        curve != namedCurves.end()) {
        return bezier(curve->first, curve->second);
    }

    const auto call = readFunction(text);
    if (!call) {
        return std::nullopt;
    }
    if (call->name == u"steps") {
        static const QStringList startJumps{u"start"_s, u"jump-start"_s};
        static const QStringList endJumps{u"end"_s, u"jump-end"_s};
        const int count = call->arguments.first().toInt();
        const QString jump = call->arguments.value(1, u"end"_s);
        const bool atStart = startJumps.contains(jump);
        const bool isRead = count > 0 && call->arguments.size() <= 2 && (atStart || endJumps.contains(jump));
        return isRead ? std::optional(Timing{.stepCount = count, .jumpsAtStart = atStart}) : std::nullopt;
    }
    if (call->name == u"linear") {
        return readPoints(call->arguments);
    }
    const auto numbers = readNumbers(call->arguments);
    constexpr qsizetype bezierNumbers = 4;
    if (call->name == u"cubic-bezier" && numbers && numbers->size() == bezierNumbers) {
        return bezier({numbers->at(0), numbers->at(1)}, {numbers->at(2), numbers->last()});
    }
    return std::nullopt;
}

// A point such as "center", "top left" or "25% 10px".
std::optional<std::array<Length, 2>> readPoint(const QString &text, const Units &units)
{
    const Length middle{.isAuto = false, .percent = wholePercent / 2};
    std::array<Length, 2> point{middle, middle};
    const QStringList words = splitValue(text, u' ');
    for (qsizetype i = 0; i < words.size(); ++i) {
        const QString &word = words.at(i);
        const bool isEnd = word == u"right" || word == u"bottom";
        const Length edge{.isAuto = false, .percent = isEnd ? wholePercent : 0};
        if (word == u"left" || word == u"right") {
            point.front() = edge;
        } else if (word == u"top" || word == u"bottom") {
            point.back() = edge;
        } else if (word != u"center") {
            const auto length = readLength(word, units);
            if (!length || i > 1) {
                return std::nullopt;
            }
            (i == 0 ? point.front() : point.back()) = *length;
        }
    }
    return point;
}

std::optional<QList<Shadow>> readShadows(const QString &text, const Units &units)
{
    QList<Shadow> shadows;
    if (text == u"none") {
        return shadows;
    }
    const auto parts = splitValue(text, u',');
    for (const QString &part : parts) {
        QList<double> lengths;
        Shadow shadow{.offset = {}, .color = Qt::black};
        bool hasColor = false;
        const auto words = splitValue(part, u' ');
        for (const QString &word : words) {
            if (word == u"inset" && !shadow.isInset) {
                shadow.isInset = true;
            } else if (const auto length = readPixels(word, units)) {
                lengths.append(*length);
            } else if (const auto color = readColor(word); color && !hasColor) {
                shadow.color = *color;
                hasColor = true;
            } else {
                return std::nullopt;
            }
        }
        constexpr qsizetype spreadIndex = 3;
        if (lengths.size() < 2 || lengths.size() > spreadIndex + 1 || lengths.value(2) < 0) {
            return std::nullopt;
        }
        shadow.offset = {lengths.at(0), lengths.at(1)};
        shadow.blur = lengths.value(2);
        shadow.spread = lengths.value(spreadIndex);
        shadows.append(shadow);
    }
    return shadows;
}

std::optional<Gradient> readGradient(const QString &text, const Units &units)
{
    static const QHash<QString, Gradient::Kind> kinds{
        {u"linear-gradient"_s, Gradient::Kind::Linear},
        {u"radial-gradient"_s, Gradient::Kind::Radial},
        {u"conic-gradient"_s, Gradient::Kind::Conic},
    };
    constexpr QStringView repeating = u"repeating-";
    const auto call = readFunction(text);
    if (!call) {
        return std::nullopt;
    }
    Gradient gradient;
    gradient.repeats = call->name.startsWith(repeating);
    const QString name = gradient.repeats ? call->name.sliced(repeating.size()) : call->name;
    if (!kinds.contains(name)) {
        return std::nullopt;
    }
    gradient.kind = kinds.value(name);
    gradient.angle = gradient.kind == Gradient::Kind::Conic ? 0 : Gradient::straightDown;

    QStringList stops = call->arguments;
    const QStringList firstWords = splitValue(stops.first(), u' ');
    const bool startsWithStop = readColor(firstWords.first()).has_value();
    if (!startsWithStop && !readGradientShape(stops.takeFirst(), units, gradient)) {
        return std::nullopt;
    }
    return readStops(stops, units, gradient) ? std::optional(gradient) : std::nullopt;
}

std::optional<Filter> readFilter(const QString &text, const Units &units)
{
    static const QHash<QString, FilterStep::Kind> kinds{
        {u"blur"_s, FilterStep::Kind::Blur},
        {u"brightness"_s, FilterStep::Kind::Brightness},
        {u"contrast"_s, FilterStep::Kind::Contrast},
        {u"grayscale"_s, FilterStep::Kind::Grayscale},
        {u"hue-rotate"_s, FilterStep::Kind::HueRotate},
        {u"invert"_s, FilterStep::Kind::Invert},
        {u"opacity"_s, FilterStep::Kind::Opacity},
        {u"saturate"_s, FilterStep::Kind::Saturate},
        {u"sepia"_s, FilterStep::Kind::Sepia},
        {u"drop-shadow"_s, FilterStep::Kind::DropShadow},
    };
    Filter filter;
    const QStringList parts = text == u"none" ? QStringList() : splitValue(text, u' ');
    for (const QString &part : parts) {
        const auto call = readFunction(part);
        const bool isShadow = call && call->name == u"drop-shadow";
        if (!call || !kinds.contains(call->name) || (!isShadow && call->arguments.size() != 1)) {
            return std::nullopt;
        }
        FilterStep step;
        step.kind = kinds.value(call->name);
        if (step.kind == FilterStep::Kind::DropShadow) {
            const auto shadows = readShadows(call->arguments.join(u','), units);
            if (!shadows || shadows->size() != 1 || shadows->constFirst().isInset) {
                return std::nullopt;
            }
            step.shadow = shadows->constFirst();
        } else {
            const auto amount = readAmount(step.kind, call->arguments.first(), units);
            if (!amount) {
                return std::nullopt;
            }
            step.amount = *amount;
        }
        filter.append(step);
    }
    return filter;
}

std::optional<ClipShape> readClipShape(const QString &text, const Units &units)
{
    ClipShape shape;
    if (text == u"none") {
        return shape;
    }
    const FunctionCall call = readFunction(text).value_or(FunctionCall{});
    bool isRead = false;
    if (call.name == u"polygon") {
        isRead = readPolygon(call.arguments, units, shape);
    } else if (call.arguments.size() != 1) {
        isRead = false;
    } else if (call.name == u"circle" || call.name == u"ellipse") {
        shape.isCircle = call.name == u"circle";
        isRead = readEllipse(call.arguments.first(), units, shape);
    } else if (call.name == u"inset") {
        isRead = readInset(call.arguments.first(), units, shape);
    }
    return isRead ? std::optional(shape) : std::nullopt;
}

std::optional<Transform> readTransform(const QString &text, const Units &units)
{
    Transform transform;
    if (text == u"none") {
        return transform;
    }
    const auto parts = splitValue(text, u' ');
    for (const QString &part : parts) {
        const auto call = readFunction(part);
        const auto step = call ? readTransformStep(*call, units) : std::nullopt;
        if (!step) {
            return std::nullopt;
        }
        transform.append(*step);
    }
    return transform;
}

std::optional<FunctionCall> readFunction(const QString &text)
{
    const auto open = text.indexOf(u'(');
    if (open <= 0 || !text.endsWith(u')')) {
        return std::nullopt;
    }
    const QString arguments = text.sliced(open + 1, text.size() - open - 2);
    return FunctionCall{.name = text.first(open), .arguments = splitValue(arguments, u',')};
}

QStringList splitValue(const QString &value, QChar separator)
{
    QStringList parts;
    QString part;
    int depth = 0;
    const auto finishPart = [&parts, &part] {
        if (const QString text = part.trimmed(); !text.isEmpty()) {
            parts.append(text);
        }
        part.clear();
    };
    QChar quote;
    for (const QChar c : value) {
        if (!quote.isNull()) {
            quote = c == quote ? QChar() : quote;
            part.append(c);
            continue;
        }
        if (c == u'"' || c == u'\'') {
            quote = c;
        } else if (c == u'(') {
            ++depth;
        } else if (c == u')') {
            --depth;
        }
        if (c == separator && depth == 0) {
            finishPart();
        } else {
            part.append(c);
        }
    }
    finishPart();
    if (parts.isEmpty()) {
        parts.append(QString());
    }
    return parts;
}

double between(double from, double to, double progress)
{
    return from + ((to - from) * progress);
}

QPointF between(QPointF from, QPointF to, double progress)
{
    return {between(from.x(), to.x(), progress), between(from.y(), to.y(), progress)};
}

QColor between(const QColor &from, const QColor &to, double progress)
{
    const auto alpha = static_cast<float>(std::clamp(between(from.alphaF(), to.alphaF(), progress), 0.0, 1.0));
    if (alpha == 0) {
        return Qt::transparent;
    }
    // CSS mixes colours by how visible each is, so fading from transparent does not pass through black.
    const auto channel = [&from, &to, progress, alpha](float a, float b) {
        const double mixed = between(a * from.alphaF(), b * to.alphaF(), progress) / alpha;
        return static_cast<float>(std::clamp(mixed, 0.0, 1.0));
    };
    return QColor::fromRgbF(channel(from.redF(), to.redF()), channel(from.greenF(), to.greenF()),
                            channel(from.blueF(), to.blueF()), alpha);
}

Length between(const Length &from, const Length &to, double progress)
{
    if (from.isAuto || to.isAuto || from.choices || to.choices) {
        return progress < 0.5 ? from : to;
    }
    return {.isAuto = false,
            .pixels = between(from.pixels, to.pixels, progress),
            .percent = between(from.percent, to.percent, progress)};
}

CornerRadius between(const CornerRadius &from, const CornerRadius &to, double progress)
{
    return {.across = between(from.across, to.across, progress), .down = between(from.down, to.down, progress)};
}

QList<Shadow> between(const QList<Shadow> &from, const QList<Shadow> &to, double progress)
{
    QList<Shadow> result;
    for (qsizetype i = 0; i < std::max(from.size(), to.size()); ++i) {
        const Shadow nothing{.offset = {}, .color = Qt::transparent};
        const Shadow a = from.value(i, nothing);
        const Shadow b = to.value(i, nothing);
        result.append(Shadow{.offset = between(a.offset, b.offset, progress),
                             .blur = between(a.blur, b.blur, progress),
                             .spread = between(a.spread, b.spread, progress),
                             .color = between(a.color, b.color, progress),
                             .isInset = i < to.size() ? b.isInset : a.isInset});
    }
    return result;
}

Transform between(const Transform &from, const Transform &to, double progress)
{
    const auto isMix = [](const TransformStep &step) { return step.kind == TransformStep::Kind::Mix; };
    if (progress <= 0 || progress >= 1) {
        const bool hasMix = std::ranges::any_of(from, isMix) || std::ranges::any_of(to, isMix);
        if (hasMix) {
            return progress <= 0 ? from : to;
        }
    } else if (std::ranges::any_of(from, isMix) || std::ranges::any_of(to, isMix)) {
        return mixOf(from, to, progress);
    }
    Transform result;
    for (qsizetype i = 0; i < std::max(from.size(), to.size()); ++i) {
        const TransformStep a = i < from.size() ? from.at(i) : neutral(to.at(i));
        const TransformStep b = i < to.size() ? to.at(i) : neutral(from.at(i));
        const bool canMix = a.kind == b.kind && a.numbers.size() == b.numbers.size();
        if (!canMix) {
            return mixOf(from, to, progress);
        }
        TransformStep step{
            .kind = a.kind, .x = between(a.x, b.x, progress), .y = between(a.y, b.y, progress), .numbers = {}};
        for (qsizetype n = 0; n < a.numbers.size(); ++n) {
            step.numbers.append(between(a.numbers.at(n), b.numbers.at(n), progress));
        }
        result.append(step);
    }
    return result;
}

Filter between(const Filter &from, const Filter &to, double progress)
{
    Filter result;
    for (qsizetype i = 0; i < std::max(from.size(), to.size()); ++i) {
        FilterStep neutral;
        neutral.kind = i < to.size() ? to.at(i).kind : from.at(i).kind;
        neutral.amount = neutralAmount(neutral.kind);
        neutral.shadow.color = Qt::transparent;
        const FilterStep a = from.value(i, neutral);
        const FilterStep b = to.value(i, neutral);
        if (a.kind != b.kind) {
            return progress < 0.5 ? from : to;
        }
        FilterStep step;
        step.kind = a.kind;
        step.amount = between(a.amount, b.amount, progress);
        step.shadow = between(QList<Shadow>{a.shadow}, QList<Shadow>{b.shadow}, progress).constFirst();
        result.append(step);
    }
    return result;
}

ClipShape between(const ClipShape &from, const ClipShape &to, double progress)
{
    if (from.kind != to.kind || from.isCircle != to.isCircle || from.lengths.size() != to.lengths.size()) {
        return progress < 0.5 ? from : to;
    }
    ClipShape result = to;
    for (qsizetype i = 0; i < to.lengths.size(); ++i) {
        result.lengths[i] = between(from.lengths.at(i), to.lengths.at(i), progress);
    }
    result.radius = between(from.radius, to.radius, progress);
    return result;
}

} // namespace ao::ui
