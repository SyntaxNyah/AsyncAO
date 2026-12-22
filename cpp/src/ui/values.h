#pragma once

#include <QColor>
#include <QEasingCurve>
#include <QList>
#include <QMatrix4x4>
#include <QPointF>
#include <QSizeF>
#include <QString>
#include <QStringList>

#include <chrono>
#include <optional>

namespace ao::ui {

// "auto", or a sum of pixels and a percentage, which is what calc() can produce.
struct Length
{
    bool isAuto = true;
    double pixels = 0;
    double percent = 0;

    // No value for auto, or for a percentage of a size that is not known yet.
    [[nodiscard]] std::optional<double> resolve(std::optional<double> whole) const;
    [[nodiscard]] double resolveOrZero(double whole) const { return resolve(whole).value_or(0); }
    bool operator==(const Length &) const = default;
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

struct Shadow
{
    QPointF offset;
    double blur = 0;
    double spread = 0;
    QColor color;
    bool operator==(const Shadow &) const = default;
};

struct Gradient
{
    struct Stop
    {
        QColor color;
        double position = 0;
        bool operator==(const Stop &) const = default;
    };

    static constexpr double straightDown = 180;

    bool isRadial = false;
    // Linear: the direction in degrees, clockwise from straight up, or towards a corner of the box.
    double angle = straightDown;
    std::optional<QPointF> corner;
    // Radial: the centre as a share of the box.
    QPointF center{0.5, 0.5};
    QList<Stop> stops;

    // How far along the gradient a point is: 0 where it starts and 1 where it ends.
    [[nodiscard]] double positionAt(QPointF point, QSizeF size) const;
    [[nodiscard]] QColor colorAt(double position) const;
    bool operator==(const Gradient &) const = default;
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
    };

    Kind kind = Kind::Translate;
    Length x{.isAuto = false};
    Length y{.isAuto = false};
    // Translate: z. Scale: x, y, z. Rotate: axis x, y, z and the angle. Skew: x and y. Matrix: all of it.
    QList<double> numbers;
    bool operator==(const TransformStep &) const = default;
};

using Transform = QList<TransformStep>;

[[nodiscard]] QMatrix4x4 toMatrix(const Transform &transform, QSizeF size);

// How an animation's speed changes: a curve, or jumps when there is a step count.
struct Timing
{
    QEasingCurve curve = QEasingCurve::Linear;
    int stepCount = 0;
    bool jumpsAtStart = false;

    [[nodiscard]] double at(double progress) const;
};

// What relative units are measured against.
struct Units
{
    double fontSize = 0;
    double rootFontSize = 0;
    QSizeF viewport;
};

// Readers return nothing when the text is not valid.
[[nodiscard]] std::optional<Length> readLength(const QString &text, const Units &units);
[[nodiscard]] std::optional<QColor> readColor(const QString &text);
[[nodiscard]] std::optional<double> readAngle(const QString &text);
[[nodiscard]] std::optional<std::chrono::milliseconds> readTime(const QString &text);
[[nodiscard]] std::optional<Timing> readTiming(const QString &text);
[[nodiscard]] std::optional<QList<Shadow>> readShadows(const QString &text, const Units &units);
[[nodiscard]] std::optional<Gradient> readGradient(const QString &text);
[[nodiscard]] std::optional<Transform> readTransform(const QString &text, const Units &units);

// "name(a, b)" as its name and arguments.
struct FunctionCall
{
    QString name;
    QStringList arguments;
};
[[nodiscard]] std::optional<FunctionCall> readFunction(const QString &text);

// Splits a value at a separator, leaving anything inside brackets together.
[[nodiscard]] QStringList splitValue(const QString &value, QChar separator);

// The value a share of the way from one to the other.
[[nodiscard]] double between(double from, double to, double progress);
[[nodiscard]] QPointF between(QPointF from, QPointF to, double progress);
[[nodiscard]] QColor between(const QColor &from, const QColor &to, double progress);
[[nodiscard]] Length between(const Length &from, const Length &to, double progress);
[[nodiscard]] QList<Shadow> between(const QList<Shadow> &from, const QList<Shadow> &to, double progress);
[[nodiscard]] Transform between(const Transform &from, const Transform &to, double progress);

} // namespace ao::ui
