#include "ui/borderimage.h"

#include "ui/background.h"

#include <algorithm>
#include <array>
#include <cmath>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

const QHash<QString, BorderImageRepeat> &repeatNames()
{
    static const QHash<QString, BorderImageRepeat> names{
        {u"stretch"_s, BorderImageRepeat::Stretch},
        {u"repeat"_s, BorderImageRepeat::Repeat},
        {u"round"_s, BorderImageRepeat::Round},
        {u"space"_s, BorderImageRepeat::Space},
    };
    return names;
}

// One to four values, spread over the sides as for margins.
template<typename Value, typename Read> std::optional<Sides<Value>> readSides(const QStringList &words, Read read)
{
    constexpr qsizetype most = 4;
    constexpr qsizetype leftWord = 3;
    if (words.isEmpty() || words.size() > most) {
        return std::nullopt;
    }
    QList<Value> values;
    for (const QString &word : words) {
        const std::optional<Value> value = read(word);
        if (!value) {
            return std::nullopt;
        }
        values.append(*value);
    }
    const Value &top = values.constFirst();
    const Value right = values.value(1, top);
    return Sides<Value>{
        .top = top, .right = right, .bottom = values.value(2, top), .left = values.value(leftWord, right)};
}

std::optional<double> readNumber(const QString &text)
{
    bool isNumber = false;
    const double number = text.toDouble(&isNumber);
    return isNumber && number >= 0 && std::isfinite(number) ? std::optional(number) : std::nullopt;
}

// A number counts pixels of the picture.
std::optional<Length> readSlicePart(const QString &text)
{
    if (const auto number = readNumber(text)) {
        return Length{.isAuto = false, .pixels = *number, .percent = 0};
    }
    if (!text.endsWith(u'%')) {
        return std::nullopt;
    }
    const auto share = readNumber(text.chopped(1));
    return share ? std::optional(Length{.isAuto = false, .pixels = 0, .percent = *share}) : std::nullopt;
}

std::optional<BorderImageSize> readFrameSize(const QString &text, const Units &units)
{
    if (auto number = readNumber(text)) {
        return BorderImageSize{.borderWidths = number};
    }
    const auto length = readLength(text, units);
    if (!length || length->pixels < 0 || length->percent < 0) {
        return std::nullopt;
    }
    return BorderImageSize{.borderWidths = std::nullopt, .length = *length};
}

bool isNumberOrLength(const QString &word)
{
    Units units;
    units.fontSize = 1;
    units.rootFontSize = 1;
    units.viewport = {1, 1};
    return word == u"auto" || readNumber(word) || readLength(word, units);
}

} // namespace

bool readBorderImageSource(const QString &text, BorderImage &frame)
{
    if (text == u"none") {
        frame.picture.clear();
        return true;
    }
    const auto name = readPictureUrl(text);
    if (name) {
        frame.picture = *name;
    }
    return name.has_value();
}

bool readBorderImageSlice(const QString &text, BorderImage &frame)
{
    QStringList words = splitValue(text, u' ');
    const bool fills = words.removeOne(u"fill"_s);
    const auto slice = readSides<Length>(words, readSlicePart);
    if (slice) {
        frame.slice = *slice;
        frame.fillsMiddle = fills;
    }
    return slice.has_value();
}

bool readBorderImageWidth(const QString &text, const Units &units, BorderImage &frame)
{
    const auto width = readSides<BorderImageSize>(splitValue(text, u' '),
                                                  [&units](const QString &word) { return readFrameSize(word, units); });
    if (width) {
        frame.width = *width;
    }
    return width.has_value();
}

bool readBorderImageOutset(const QString &text, const Units &units, BorderImage &frame)
{
    // Neither auto nor a share of anything.
    const auto read = [&units](const QString &word) {
        auto size = readFrameSize(word, units);
        return size && !size->length.isAuto && size->length.percent == 0 ? size : std::nullopt;
    };
    const auto outset = readSides<BorderImageSize>(splitValue(text, u' '), read);
    if (outset) {
        frame.outset = *outset;
    }
    return outset.has_value();
}

bool readBorderImageRepeat(const QString &text, BorderImage &frame)
{
    const QStringList words = splitValue(text, u' ');
    if (words.size() > 2
        || !std::ranges::all_of(words, [](const QString &word) { return repeatNames().contains(word); })) {
        return false;
    }
    frame.repeatX = repeatNames().value(words.constFirst());
    frame.repeatY = repeatNames().value(words.constLast());
    return true;
}

QHash<QString, QString> borderImageDeclarations(const QString &value)
{
    QString source = u"none"_s;
    // Slice, width and outset, which slashes separate.
    constexpr std::size_t sizeLists = 3;
    std::array<QStringList, sizeLists> sizes;
    QStringList repeats;
    std::size_t part = 0;
    bool isValid = true;
    const QStringList words = splitValue(withSeparateSlashes(value), u' ');
    for (const QString &word : words) {
        if (word == u"/") {
            isValid = isValid && ++part < sizes.size();
            part = std::min(part, sizes.size() - 1);
        } else if (word == u"none" || word.startsWith(u"url(")) {
            source = word;
        } else if (repeatNames().contains(word)) {
            repeats.append(word);
        } else if (word == u"fill" || word.endsWith(u'%') || isNumberOrLength(word)) {
            sizes.at(part).append(word);
        } else {
            isValid = false;
        }
    }
    const auto joined
        = [](const QStringList &list, const QString &initial) { return list.isEmpty() ? initial : list.join(u' '); };
    return {
        // A word that means nothing spoils the source, so that the whole line is warned about and draws nothing.
        {u"border-image-source"_s, isValid ? source : value},
        {u"border-image-slice"_s, joined(std::get<0>(sizes), u"100%"_s)},
        {u"border-image-width"_s, joined(std::get<1>(sizes), u"1"_s)},
        {u"border-image-outset"_s, joined(std::get<2>(sizes), u"0"_s)},
        {u"border-image-repeat"_s, joined(repeats, u"stretch"_s)},
    };
}

} // namespace ao::ui
