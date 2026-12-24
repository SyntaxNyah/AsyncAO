#include "look/look.h"

#include <QLatin1StringView>
#include <QStringList>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::look {

using namespace Qt::StringLiterals;

namespace {

// In the order of their enumerations.
constexpr std::array filters{""_L1,      "grayscale"_L1, "invert"_L1,   "sepia"_L1,     "posterize"_L1, "red"_L1,
                             "green"_L1, "blue"_L1,      "solarize"_L1, "threshold"_L1, "duotone"_L1,   "warm"_L1,
                             "cool"_L1,  "neon"_L1,      "infrared"_L1, "pixelart"_L1};
constexpr std::array motions{""_L1,      "orbit"_L1, "bounce"_L1, "sway"_L1,
                             "drift"_L1, "shake"_L1, "spiral"_L1, "pendulum"_L1};
constexpr std::array glitches{""_L1, "classic"_L1, "heavy"_L1, "torn"_L1, "static"_L1, "echo"_L1};

// The numbers of the format, with what they may be.
struct Number
{
    QLatin1StringView name;
    int Look::*member = nullptr;
    int least = 0;
    int most = 0;
};
constexpr std::array numbers{
    Number{.name = "opacity"_L1, .member = &Look::opacity, .least = 25, .most = 100},
    Number{.name = "brightness"_L1, .member = &Look::brightness, .least = 20, .most = 200},
    Number{.name = "scale"_L1, .member = &Look::scale, .least = 50, .most = 150},
    Number{.name = "rotate"_L1, .member = &Look::rotation, .least = 0, .most = 359},
};

constexpr std::array switches{
    std::pair{"rainbow"_L1, &Look::isRainbow}, std::pair{"mirror"_L1, &Look::isMirrored},
    std::pair{"glow"_L1, &Look::glows},        std::pair{"wobble"_L1, &Look::wobbles},
    std::pair{"spin"_L1, &Look::spins},        std::pair{"shadow"_L1, &Look::hasShadow},
};

constexpr int hexadecimal = 16;
constexpr int leastSplit = 1;
constexpr int mostSplit = 99;

template<typename Kind, typename Names> Kind kindNamed(const Names &names, const QString &name)
{
    const auto found = std::ranges::find(names, name);
    return found != names.end() ? static_cast<Kind>(std::distance(names.begin(), found)) : Kind::None;
}

QString digitsOf(const QColor &color)
{
    return color.name().sliced(1);
}

std::optional<int> numberIn(const QString &text, int least, int most)
{
    bool isNumber = false;
    const int number = text.toInt(&isNumber);
    return isNumber ? std::optional(std::clamp(number, least, most)) : std::nullopt;
}

// Two hexadecimal digits for each point, with 8 in the middle.
constexpr qsizetype pointSize = 2;
constexpr qsizetype fewestPoints = 2;
constexpr qsizetype mostPoints = 16;
constexpr int middle = 8;

QList<QPoint> readPath(const QString &text)
{
    const qsizetype count = text.size() / pointSize;
    if (text.size() % pointSize != 0 || count < fewestPoints || count > mostPoints) {
        return {};
    }
    QList<QPoint> path;
    for (qsizetype i = 0; i < text.size(); i += pointSize) {
        bool isRight = false;
        bool isDown = false;
        const QPoint point(text.sliced(i, 1).toInt(&isRight, hexadecimal) - middle,
                           text.sliced(i + 1, 1).toInt(&isDown, hexadecimal) - middle);
        if (!isRight || !isDown) {
            return {};
        }
        path.append(point);
    }
    return path;
}

QString writePath(const QList<QPoint> &path)
{
    QString text;
    for (const QPoint &point : path) {
        text += QString::number(std::clamp(point.x() + middle, 0, hexadecimal - 1), hexadecimal)
            + QString::number(std::clamp(point.y() + middle, 0, hexadecimal - 1), hexadecimal);
    }
    return text;
}

void readOption(Look &look, const QString &name, const QString &value)
{
    if (const auto *known = std::ranges::find(switches, name, &decltype(switches)::value_type::first);
        known != switches.end()) {
        look.*known->second = true;
        return;
    }
    if (const auto *known = std::ranges::find(numbers, name, &Number::name); known != numbers.end()) {
        look.*known->member = numberIn(value, known->least, known->most).value_or(Look().*known->member);
        return;
    }
    if (name == u"tint") {
        look.tint = colorNamed(value);
    } else if (name == u"filter") {
        look.filter = filterNamed(value);
    } else if (name == u"split") {
        const auto from = numberIn(value.section(u'.', 0, 0), leastSplit, mostSplit);
        const auto color = colorNamed(value.section(u'.', 1));
        look.split = from && color ? std::optional(Split{.from = *from, .color = *color}) : std::nullopt;
    } else if (name == u"outline") {
        look.outline = colorNamed(value).value_or(Qt::white);
    } else if (name == u"motion") {
        look.motion = motionNamed(value);
    } else if (name == u"path") {
        look.path = readPath(value);
    } else if (name == u"glitch") {
        const Glitch glitch = glitchNamed(value.section(u'.', 0, 0));
        look.glitch = glitch == Glitch::None ? Glitch::Classic : glitch;
        const auto left = colorNamed(value.section(u'.', 1, 1));
        const auto right = colorNamed(value.section(u'.', 2));
        look.glitchColors = left && right ? std::optional(GlitchColors{.left = *left, .right = *right}) : std::nullopt;
    }
}

} // namespace

Look readLook(const QString &text)
{
    Look look;
    const QStringList options = text.split(u';', Qt::SkipEmptyParts);
    for (const QString &option : options) {
        readOption(look, option.section(u'=', 0, 0), option.section(u'=', 1));
    }
    return look;
}

QString writeLook(const Look &look)
{
    QStringList options;
    if (look.tint) {
        options.append(u"tint="_s + digitsOf(*look.tint));
    }
    if (look.filter != Filter::None) {
        options.append(u"filter="_s + nameOf(look.filter));
    }
    if (look.split) {
        options.append(u"split=%1.%2"_s.arg(look.split->from).arg(digitsOf(look.split->color)));
    }
    for (const auto &[name, member] : switches) {
        if (look.*member) {
            options.append(name);
        }
    }
    for (const Number &number : numbers) {
        if (look.*number.member != Look().*number.member) {
            options.append(u"%1=%2"_s.arg(number.name).arg(look.*number.member));
        }
    }
    if (look.outline) {
        options.append(u"outline="_s + digitsOf(*look.outline));
    }
    if (!look.path.isEmpty()) {
        options.append(u"path="_s + writePath(look.path));
    } else if (look.motion != Motion::None) {
        options.append(u"motion="_s + nameOf(look.motion));
    }
    if (look.glitch != Glitch::None) {
        QString option = u"glitch="_s + nameOf(look.glitch);
        if (look.glitchColors) {
            option += u'.' + digitsOf(look.glitchColors->left) + u'.' + digitsOf(look.glitchColors->right);
        }
        options.append(option);
    }
    return options.join(u';');
}

Look withOption(const Look &look, const QString &name, const QString &value)
{
    QStringList options = writeLook(look).split(u';', Qt::SkipEmptyParts);
    options.removeIf([&name](const QString &option) { return option.section(u'=', 0, 0) == name; });
    Look changed = readLook(options.join(u';'));
    if (!value.isEmpty() && value != u"false") {
        readOption(changed, name, value);
    }
    return changed;
}

QString optionOf(const Look &look, const QString &name)
{
    if (const auto *known = std::ranges::find(numbers, name, &Number::name); known != numbers.end()) {
        return QString::number(look.*known->member);
    }
    const QStringList options = writeLook(look).split(u';');
    for (const QString &option : options) {
        if (option.section(u'=', 0, 0) == name) {
            return option.contains(u'=') ? option.section(u'=', 1) : u"true"_s;
        }
    }
    return {};
}

Look atRest(Look look)
{
    look.isRainbow = false;
    look.wobbles = false;
    look.spins = false;
    look.motion = Motion::None;
    look.path.clear();
    look.glitch = Glitch::None;
    return look;
}

Filter filterNamed(const QString &name)
{
    return kindNamed<Filter>(filters, name);
}

Motion motionNamed(const QString &name)
{
    return kindNamed<Motion>(motions, name);
}

Glitch glitchNamed(const QString &name)
{
    return kindNamed<Glitch>(glitches, name);
}

QString nameOf(Filter filter)
{
    return filters.at(static_cast<std::size_t>(filter));
}

QString nameOf(Motion motion)
{
    return motions.at(static_cast<std::size_t>(motion));
}

QString nameOf(Glitch glitch)
{
    return glitches.at(static_cast<std::size_t>(glitch));
}

std::optional<QColor> colorNamed(const QString &digits)
{
    constexpr qsizetype size = 6;
    const bool isColor
        = digits.size() == size && std::ranges::all_of(digits, [](QChar digit) {
              return (digit >= u'0' && digit <= u'9') || (digit.toLower() >= u'a' && digit.toLower() <= u'f');
          });
    return isColor ? std::optional(QColor::fromString(u'#' + digits)) : std::nullopt;
}

} // namespace ao::look
