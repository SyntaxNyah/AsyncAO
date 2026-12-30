// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QColor>
#include <QEasingCurve>
#include <QFont>
#include <QList>
#include <QMatrix4x4>
#include <QPointF>
#include <QSizeF>
#include <QString>
#include <QStringList>

#include <chrono>
#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// "auto", a sum of pixels and a percentage, or the smallest or largest of several such, as min() and max() give when
// only the size that the percentages are of can tell which one that is.
struct Length
{
    bool isAuto = true;
    double pixels = 0;
    double percent = 0;
    bool takesLargest = false;
    // Where there are any, pixels and percent say nothing. Shared, so that the many lengths of a style stay small.
    // Named initialisers must be able to leave it out.
    std::shared_ptr<const std::vector<Length>> choices = {}; // NOLINT(readability-redundant-member-init)

    // Whether it is a number of pixels, whatever it is measured in.
    [[nodiscard]] bool isFixed() const { return !isAuto && percent == 0 && !choices; }
    // No value for auto, or for a percentage of a size that is not known yet.
    [[nodiscard]] std::optional<double> resolve(std::optional<double> whole) const;
    [[nodiscard]] double resolveOrZero(double whole) const { return resolve(whole).value_or(0); }
    bool operator==(const Length &other) const
    {
        const bool haveSameChoices
            = choices == other.choices || (choices && other.choices && *choices == *other.choices);
        return isAuto == other.isAuto && pixels == other.pixels && percent == other.percent
            && takesLargest == other.takesLargest && haveSameChoices;
    }
};

template<typename T> struct Sides
{
    T top;
    T right;
    T bottom;
    T left;
    bool operator==(const Sides &) const = default;
};

template<typename T> struct Corners
{
    T topLeft;
    T topRight;
    T bottomRight;
    T bottomLeft;
    bool operator==(const Corners &) const = default;
};

// How far a corner is rounded across and down. Shares are of the width and of the height.
struct CornerRadius
{
    Length across{.isAuto = false};
    Length down{.isAuto = false};
    bool operator==(const CornerRadius &) const = default;
};

// The same in pixels.
struct Radius
{
    double across = 0;
    double down = 0;
    bool operator==(const Radius &) const = default;
};

struct Shadow
{
    QPointF offset;
    double blur = 0;
    double spread = 0;
    QColor color;
    // Cast inwards, from the edges onto the background.
    bool isInset = false;
    bool operator==(const Shadow &) const = default;
};

struct Gradient
{
    // The numbers are used in gradient.frag.
    enum class Kind {
        Linear = 0,
        Radial = 1,
        Conic = 2,
    };

    struct Stop
    {
        QColor color;
        // Along the line that the gradient follows; auto spreads the stops evenly.
        Length position;
        bool operator==(const Stop &) const = default;
    };

    static constexpr double straightDown = 180;
    static constexpr qsizetype maximumStops = 16;

    Kind kind = Kind::Linear;
    bool repeats = false;
    // Linear: the direction in degrees, clockwise from straight up, or towards a corner. Conic: where it starts.
    double angle = straightDown;
    std::optional<QPointF> corner;
    // Radial and conic: the centre. Radial: whether it is as wide as it is high.
    static inline const Length middle{.isAuto = false, .percent = 50};
    Length centerX = middle;
    Length centerY = middle;
    bool isCircle = false;
    QList<Stop> stops;

    bool operator==(const Gradient &) const = default;
};

// One function of a filter, such as "blur(4px)".
struct FilterStep
{
    enum class Kind {
        Blur,
        Brightness,
        Contrast,
        Grayscale,
        HueRotate,
        Invert,
        Opacity,
        Saturate,
        Sepia,
        DropShadow,
    };

    Kind kind = Kind::Blur;
    // Pixels for a blur, degrees for a hue, and a share for all others.
    double amount = 0;
    Shadow shadow;
    bool operator==(const FilterStep &) const = default;
};

using Filter = QList<FilterStep>;

// The part of an element that clip-path leaves visible.
struct ClipShape
{
    // The numbers are used in composite.frag.
    enum class Kind {
        None = 0,
        Ellipse = 1,
        Inset = 2,
        Polygon = 3,
    };

    static constexpr qsizetype maximumPoints = 32;

    Kind kind = Kind::None;
    // Ellipse: both radii and the centre. Inset: top, right, bottom, left. Polygon: x and y of each point.
    QList<Length> lengths;
    bool isCircle = false;
    Length radius{.isAuto = false};
    bool operator==(const ClipShape &) const = default;
};

// How an element's colours mix with what lies under it. The numbers are used in composite.frag.
enum class BlendMode {
    Normal = 0,
    Multiply = 1,
    Screen = 2,
    Overlay = 3,
    Darken = 4,
    Lighten = 5,
    ColorDodge = 6,
    ColorBurn = 7,
    HardLight = 8,
    SoftLight = 9,
    Difference = 10,
    Exclusion = 11,
    Hue = 12,
    Saturation = 13,
    Color = 14,
    Luminosity = 15,
    PlusLighter = 16,
};

// One step of a transform, such as "translate(10px, 50%)".
struct TransformStep
{
    enum class Kind {
        Translate,
        Scale,
        Rotate,
        Skew,
        Perspective,
        Matrix,
        // Partway between two transforms whose functions differ.
        Mix,
    };

    Kind kind = Kind::Translate;
    Length x{.isAuto = false};
    Length y{.isAuto = false};
    // Translate: z. Scale: x, y, z. Rotate: axis x, y, z and the angle. Skew: x and y. Matrix: all of it.
    QList<double> numbers;
    bool operator==(const TransformStep &) const = default;
    // Mix: the two transforms; numbers holds how far it is from the first to the second.
    std::shared_ptr<const std::array<QList<TransformStep>, 2>> ends = nullptr;
};

using Transform = QList<TransformStep>;

[[nodiscard]] QMatrix4x4 toMatrix(const Transform &transform, QSizeF size);

// How an animation's speed changes: a curve, or jumps when there is a step count.
struct Timing
{
    QEasingCurve curve = QEasingCurve::Linear;
    int stepCount = 0;
    bool jumpsAtStart = false;
    // The points of linear(), with rising x; none for the other functions.
    QList<QPointF> points{}; // NOLINT(readability-redundant-member-init)

    [[nodiscard]] double at(double progress) const;
};

// What browsers write in as long as no style sheet says anything else, in pixels.
inline constexpr int usualFontSize = 16;

// What relative units are measured against.
struct Units
{
    double fontSize = 0;
    double rootFontSize = 0;
    QSizeF viewport;
    // How large a pixel of the style sheet is; the font sizes above have it already.
    double zoom = 1;
    // What "ch" and "ex" are measured with; without one, both are half of the font size.
    const QFont *font = nullptr;
    // Whether light-dark() gives its second color.
    bool isDark = false;
};

// Readers return nothing when the text is not valid.
[[nodiscard]] std::optional<Length> readLength(const QString &text, const Units &units);
// A plain number, which calc() and its relatives can work out.
[[nodiscard]] std::optional<double> readNumber(const QString &text);
[[nodiscard]] std::optional<QColor> readColor(const QString &text);
[[nodiscard]] std::optional<double> readAngle(const QString &text);
[[nodiscard]] std::optional<std::chrono::milliseconds> readTime(const QString &text);
[[nodiscard]] std::optional<Timing> readTiming(const QString &text);
// The length times the scale, plus pixels and percent.
[[nodiscard]] Length adjusted(Length length, double scale, double pixels, double percent);
// A point such as "center", "top left" or "25% 10px".
[[nodiscard]] std::optional<std::array<Length, 2>> readPoint(const QString &text, const Units &units);
[[nodiscard]] std::optional<QList<Shadow>> readShadows(const QString &text, const Units &units);
[[nodiscard]] std::optional<Gradient> readGradient(const QString &text, const Units &units);
[[nodiscard]] std::optional<Filter> readFilter(const QString &text, const Units &units);
[[nodiscard]] std::optional<ClipShape> readClipShape(const QString &text, const Units &units);
[[nodiscard]] std::optional<Transform> readTransform(const QString &text, const Units &units);

// "name(a, b)" as its name and arguments.
struct FunctionCall
{
    QString name;
    QStringList arguments;
};
[[nodiscard]] std::optional<FunctionCall> readFunction(const QString &text);

// The place of the bracket that closes the one before the start, skipping quotes and what is in them; -1 without one.
[[nodiscard]] qsizetype closingBracket(QStringView text, qsizetype start, QChar open = u'(', QChar close = u')');

// Splits a value at a separator, leaving anything inside brackets or quotes together.
[[nodiscard]] QStringList splitValue(const QString &value, QChar separator);

// The value a share of the way from one to the other.
[[nodiscard]] double between(double from, double to, double progress);
[[nodiscard]] QPointF between(QPointF from, QPointF to, double progress);
[[nodiscard]] QColor between(const QColor &from, const QColor &to, double progress);
[[nodiscard]] Length between(const Length &from, const Length &to, double progress);
[[nodiscard]] CornerRadius between(const CornerRadius &from, const CornerRadius &to, double progress);
[[nodiscard]] QList<Shadow> between(const QList<Shadow> &from, const QList<Shadow> &to, double progress);
[[nodiscard]] Transform between(const Transform &from, const Transform &to, double progress);
[[nodiscard]] Filter between(const Filter &from, const Filter &to, double progress);
[[nodiscard]] ClipShape between(const ClipShape &from, const ClipShape &to, double progress);

} // namespace ao::ui
