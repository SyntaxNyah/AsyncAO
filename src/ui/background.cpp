// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/background.h"

#include <QRegularExpression>

#include <algorithm>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr double wholePercent = 100;
constexpr qsizetype mostPositionWords = 4;

const QHash<QString, Repeat> &repeatNames()
{
    static const QHash<QString, Repeat> names{
        {u"repeat"_s, Repeat::Repeat},
        {u"no-repeat"_s, Repeat::NoRepeat},
        {u"space"_s, Repeat::Space},
        {u"round"_s, Repeat::Round},
    };
    return names;
}

const QHash<QString, BackgroundBox> &boxNames()
{
    static const QHash<QString, BackgroundBox> names{
        {u"border-box"_s, BackgroundBox::BorderBox},
        {u"padding-box"_s, BackgroundBox::PaddingBox},
        {u"content-box"_s, BackgroundBox::ContentBox},
        {u"text"_s, BackgroundBox::Text},
    };
    return names;
}

// Every comma-separated value, as long as there are not more than layers can have.
std::optional<QStringList> readList(const QString &text)
{
    QStringList parts = splitValue(text, u',');
    if (parts.size() > maximumBackgroundLayers) {
        return std::nullopt;
    }
    return parts;
}

template<typename Value, typename Read> std::optional<QList<Value>> readEach(const QString &text, Read read)
{
    const auto parts = readList(text);
    if (!parts) {
        return std::nullopt;
    }
    QList<Value> values;
    for (const QString &part : *parts) {
        const std::optional<Value> value = read(part);
        if (!value) {
            return std::nullopt;
        }
        values.append(*value);
    }
    return values;
}

std::optional<BackgroundImage> readImage(const QString &text, const Units &units)
{
    if (text == u"none") {
        return BackgroundImage{};
    }
    if (const auto name = readPictureUrl(text)) {
        return BackgroundImage{.gradient = {}, .picture = *name};
    }
    auto gradient = readGradient(text, units);
    return gradient ? std::optional(BackgroundImage{.gradient = std::move(gradient), .picture = {}}) : std::nullopt;
}

// Sizes cannot be negative.
std::optional<Length> readSizeLength(const QString &text, const Units &units)
{
    auto length = readLength(text, units);
    if (!length || length->pixels < 0 || length->percent < 0) {
        return std::nullopt;
    }
    return length;
}

std::optional<BackgroundSize> readSize(const QString &text, const Units &units)
{
    if (text == u"cover" || text == u"contain") {
        return BackgroundSize{.kind = text == u"cover" ? BackgroundSize::Kind::Cover : BackgroundSize::Kind::Contain,
                              .width = {},
                              .height = {}};
    }
    const QStringList words = splitValue(text, u' ');
    if (words.size() > 2) {
        return std::nullopt;
    }
    const auto width = readSizeLength(words.constFirst(), units);
    const auto height = words.size() == 2 ? readSizeLength(words.constLast(), units) : std::optional(Length{});
    if (!width || !height) {
        return std::nullopt;
    }
    return BackgroundSize{.kind = BackgroundSize::Kind::Lengths, .width = *width, .height = *height};
}

enum class Edge {
    Left,
    Right,
    Top,
    Bottom,
    Center,
};

std::optional<Edge> edgeOf(const QString &word)
{
    static const QHash<QString, Edge> edges{
        {u"left"_s, Edge::Left},     {u"right"_s, Edge::Right},   {u"top"_s, Edge::Top},
        {u"bottom"_s, Edge::Bottom}, {u"center"_s, Edge::Center},
    };
    const auto found = edges.constFind(word);
    return found != edges.cend() ? std::optional(*found) : std::nullopt;
}

constexpr bool isHorizontal(Edge edge)
{
    return edge == Edge::Left || edge == Edge::Right;
}

constexpr bool isVertical(Edge edge)
{
    return edge == Edge::Top || edge == Edge::Bottom;
}

// How far from its own side an edge keyword with an offset puts the tile, counted from the start of the area.
Length fromEdge(Edge edge, const Length &offset)
{
    constexpr double farSide = wholePercent;
    switch (edge) {
    case Edge::Left:
    case Edge::Top:
        return offset;
    case Edge::Right:
    case Edge::Bottom:
        return adjusted(offset, -1, 0, farSide);
    case Edge::Center:
        break;
    }
    return {.isAuto = false, .pixels = 0, .percent = wholePercent / 2};
}

// A keyword with the offset that follows it, if there is one.
struct Placed
{
    Edge edge = Edge::Center;
    Length offset{.isAuto = false};
    bool hasOffset = false;
};

std::optional<QList<Placed>> readPlaced(const QStringList &words, const Units &units)
{
    QList<Placed> placed;
    for (qsizetype i = 0; i < words.size(); ++i) {
        const auto edge = edgeOf(words.at(i));
        if (!edge) {
            return std::nullopt;
        }
        Placed item{.edge = *edge, .offset = {.isAuto = false}, .hasOffset = false};
        if (i + 1 < words.size() && !edgeOf(words.at(i + 1))) {
            const auto offset = readLength(words.at(i + 1), units);
            if (!offset || offset->isAuto || *edge == Edge::Center) {
                return std::nullopt;
            }
            item.offset = *offset;
            item.hasOffset = true;
            ++i;
        }
        placed.append(item);
    }
    return placed;
}

std::optional<BackgroundPosition> readEdges(const QStringList &words, const Units &units)
{
    const auto placed = readPlaced(words, units);
    if (!placed || placed->size() != 2) {
        return std::nullopt;
    }
    Placed first = placed->constFirst();
    Placed second = placed->constLast();
    // Either order is allowed when both are keywords for different directions.
    if (isVertical(first.edge) || isHorizontal(second.edge)) {
        std::swap(first, second);
    }
    if (isVertical(first.edge) || isHorizontal(second.edge)) {
        return std::nullopt;
    }
    return BackgroundPosition{.x = fromEdge(first.edge, first.offset), .y = fromEdge(second.edge, second.offset)};
}

// One or two keywords or lengths.
std::optional<BackgroundPosition> readShortPosition(const QStringList &words, const Units &units)
{
    BackgroundPosition position;
    position.y = fromEdge(Edge::Center, {});
    const auto lengthOrEdge = [&units](const QString &word, bool isHorizontalPlace) -> std::optional<Length> {
        if (const auto edge = edgeOf(word)) {
            const bool fits = isHorizontalPlace ? !isVertical(*edge) : !isHorizontal(*edge);
            return fits ? std::optional(fromEdge(*edge, {.isAuto = false})) : std::nullopt;
        }
        const auto length = readLength(word, units);
        return length && !length->isAuto ? length : std::nullopt;
    };
    if (words.size() == 1) {
        const auto edge = edgeOf(words.constFirst());
        if (edge && isVertical(*edge)) {
            position.x = fromEdge(Edge::Center, {});
            position.y = fromEdge(*edge, {.isAuto = false});
            return position;
        }
        const auto x = lengthOrEdge(words.constFirst(), true);
        if (!x) {
            return std::nullopt;
        }
        position.x = *x;
        return position;
    }
    // "top left" and "left top" both work, but not "left right".
    const auto firstEdge = edgeOf(words.constFirst());
    const auto secondEdge = edgeOf(words.constLast());
    if (firstEdge && secondEdge && (isVertical(*firstEdge) || isHorizontal(*secondEdge))) {
        return readEdges(words, units);
    }
    const auto x = lengthOrEdge(words.constFirst(), true);
    const auto y = lengthOrEdge(words.constLast(), false);
    if (!x || !y) {
        return std::nullopt;
    }
    return BackgroundPosition{.x = *x, .y = *y};
}

std::optional<BackgroundPosition> readPosition(const QString &text, const Units &units)
{
    const QStringList words = splitValue(text, u' ');
    if (words.size() > mostPositionWords) {
        return std::nullopt;
    }
    return words.size() <= 2 ? readShortPosition(words, units) : readEdges(words, units);
}

std::optional<BackgroundRepeat> readRepeat(const QString &text)
{
    const QStringList words = splitValue(text, u' ');
    if (words.size() == 1 && (words.constFirst() == u"repeat-x" || words.constFirst() == u"repeat-y")) {
        const bool isX = words.constFirst() == u"repeat-x";
        return BackgroundRepeat{.x = isX ? Repeat::Repeat : Repeat::NoRepeat,
                                .y = isX ? Repeat::NoRepeat : Repeat::Repeat};
    }
    if (words.size() > 2
        || !std::ranges::all_of(words, [](const QString &word) { return repeatNames().contains(word); })) {
        return std::nullopt;
    }
    const Repeat x = repeatNames().value(words.constFirst());
    return BackgroundRepeat{.x = x, .y = words.size() == 2 ? repeatNames().value(words.constLast()) : x};
}

std::optional<BackgroundBox> readBox(const QString &text)
{
    const auto found = boxNames().constFind(text);
    return found != boxNames().cend() ? std::optional(*found) : std::nullopt;
}

bool isSizeWord(const QString &word)
{
    constexpr double someSize = 100;
    Units units;
    units.fontSize = 1;
    units.rootFontSize = 1;
    units.viewport = {someSize, someSize};
    return word == u"auto" || readLength(word, units).has_value();
}

// The words of one layer of the "background" shorthand, sorted by the longhand they belong to.
struct LayerWords
{
    QString image = u"none"_s;
    QStringList position;
    QString size = u"auto"_s;
    QStringList repeat;
    QStringList boxes;
    std::optional<QString> color;
};

void readSizeWords(const QStringList &words, qsizetype &i, LayerWords &layer)
{
    // After the slash comes the size, which is one word for cover and contain and up to two lengths otherwise.
    ++i;
    if (i >= words.size()) {
        layer.size = u"/"_s;
        return;
    }
    layer.size = words.at(i);
    if (layer.size != u"cover" && layer.size != u"contain" && i + 1 < words.size() && isSizeWord(words.at(i + 1))
        && isSizeWord(layer.size)) {
        layer.size += u' ' + words.at(++i);
    }
}

LayerWords sortWords(const QString &layerText)
{
    LayerWords layer;
    const QStringList words = splitValue(withSeparateSlashes(layerText), u' ');
    for (qsizetype i = 0; i < words.size(); ++i) {
        const QString &word = words.at(i);
        if (word == u"/") {
            readSizeWords(words, i, layer);
        } else if (word == u"none" || word.startsWith(u"url(") || word.contains(u"-gradient(")) {
            layer.image = word;
        } else if (repeatNames().contains(word) || word == u"repeat-x" || word == u"repeat-y") {
            layer.repeat.append(word);
        } else if (boxNames().contains(word)) {
            layer.boxes.append(word);
        } else if (word == u"currentcolor" || word.startsWith(u"var(") || (!edgeOf(word) && readColor(word))) {
            layer.color = word;
        } else {
            layer.position.append(word);
        }
    }
    return layer;
}

QString joined(const QStringList &words, const QString &initial)
{
    return words.isEmpty() ? initial : words.join(u' ');
}

} // namespace

QList<PictureName> pictureNamesIn(const QString &text)
{
    static const QRegularExpression call(u"url\\(\\s*(?:\"([^\"]*)\"|'([^']*)'|([^)\"'\\s][^)]*?))\\s*\\)"_s);
    // Fonts are not pictures, so their url() is left alone like one in a comment.
    static const QRegularExpression comment(u"/\\*.*?\\*/|@font-face\\s*\\{[^}]*\\}"_s,
                                            QRegularExpression::DotMatchesEverythingOption);
    constexpr int doubleQuoted = 1;
    constexpr int singleQuoted = 2;
    constexpr int plain = 3;
    QList<std::pair<qsizetype, qsizetype>> comments;
    const auto commentMatches = comment.globalMatch(text);
    for (const QRegularExpressionMatch &match : commentMatches) {
        comments.append({match.capturedStart(), match.capturedEnd()});
    }
    const auto isInComment = [&comments](qsizetype position) {
        return std::ranges::any_of(
            comments, [position](const auto &range) { return position >= range.first && position < range.second; });
    };
    QList<PictureName> names;
    const auto matches = call.globalMatch(text);
    for (const QRegularExpressionMatch &match : matches) {
        if (isInComment(match.capturedStart())) {
            continue;
        }
        const QString name = match.hasCaptured(doubleQuoted) ? match.captured(doubleQuoted)
            : match.hasCaptured(singleQuoted)                ? match.captured(singleQuoted)
                                                             : match.captured(plain);
        names.append({.start = match.capturedStart(), .length = match.capturedLength(), .name = name});
    }
    return names;
}

std::optional<QString> readPictureUrl(const QString &text)
{
    const QList<PictureName> names = pictureNamesIn(text);
    const bool isWhole = !names.isEmpty() && names.constFirst().start == 0 && names.constFirst().length == text.size();
    return isWhole && !names.constFirst().name.isEmpty() ? std::optional(names.constFirst().name) : std::nullopt;
}

QString withSeparateSlashes(const QString &text)
{
    QString result;
    int depth = 0;
    for (const QChar c : text) {
        depth += c == u'(' ? 1 : c == u')' ? -1 : 0;
        if (c == u'/' && depth == 0) {
            result += u" / "_s;
        } else {
            result += c;
        }
    }
    return result;
}

std::optional<QList<BackgroundImage>> readBackgroundImages(const QString &text, const Units &units)
{
    return readEach<BackgroundImage>(text, [&units](const QString &part) { return readImage(part, units); });
}

std::optional<QList<BackgroundSize>> readBackgroundSizes(const QString &text, const Units &units)
{
    return readEach<BackgroundSize>(text, [&units](const QString &part) { return readSize(part, units); });
}

std::optional<QList<BackgroundPosition>> readBackgroundPositions(const QString &text, const Units &units)
{
    return readEach<BackgroundPosition>(text, [&units](const QString &part) { return readPosition(part, units); });
}

std::optional<QList<BackgroundRepeat>> readBackgroundRepeats(const QString &text)
{
    return readEach<BackgroundRepeat>(text, readRepeat);
}

std::optional<QList<BackgroundBox>> readBackgroundBoxes(const QString &text)
{
    return readEach<BackgroundBox>(text, readBox);
}

QHash<QString, QString> backgroundDeclarations(const QString &value)
{
    QStringList images;
    QStringList positions;
    QStringList sizes;
    QStringList repeats;
    QStringList origins;
    QStringList clips;
    QString color = u"transparent"_s;
    const QStringList layers = splitValue(value, u',');
    for (const QString &text : layers) {
        const LayerWords layer = sortWords(text);
        images.append(layer.image);
        positions.append(joined(layer.position, u"0% 0%"_s));
        sizes.append(layer.size);
        repeats.append(joined(layer.repeat, u"repeat"_s));
        // One box is both where the picture starts and where it stops.
        const QString first = layer.boxes.value(0);
        const bool isOrigin = !first.isEmpty() && first != u"text";
        origins.append(isOrigin ? first : u"padding-box"_s);
        clips.append(layer.boxes.value(1, first.isEmpty() ? u"border-box"_s : first));
        color = layer.color.value_or(color);
    }
    const auto commas = [](const QStringList &values) { return values.join(u", "_s); };
    return {
        {u"background-image"_s, commas(images)},
        {u"background-position"_s, commas(positions)},
        {u"background-size"_s, commas(sizes)},
        {u"background-repeat"_s, commas(repeats)},
        {u"background-origin"_s, commas(origins)},
        {u"background-clip"_s, commas(clips)},
        {u"background-color"_s, color},
    };
}

namespace {

// The shorter list starts over until it is as long as the other one.
template<typename Value, typename Mix>
QList<Value> mixed(const QList<Value> &from, const QList<Value> &to, double progress, const Mix &mix)
{
    if (from.isEmpty() || to.isEmpty()) {
        return progress < 0.5 ? from : to;
    }
    QList<Value> result;
    for (qsizetype i = 0; i < std::max(from.size(), to.size()); ++i) {
        result.append(mix(from.at(i % from.size()), to.at(i % to.size())));
    }
    return result;
}

} // namespace

QList<BackgroundPosition> between(const QList<BackgroundPosition> &from, const QList<BackgroundPosition> &to,
                                  double progress)
{
    return mixed(from, to, progress, [progress](const BackgroundPosition &a, const BackgroundPosition &b) {
        return BackgroundPosition{.x = between(a.x, b.x, progress), .y = between(a.y, b.y, progress)};
    });
}

QList<BackgroundSize> between(const QList<BackgroundSize> &from, const QList<BackgroundSize> &to, double progress)
{
    return mixed(from, to, progress, [progress](const BackgroundSize &a, const BackgroundSize &b) {
        if (a.kind != b.kind) {
            return progress < 0.5 ? a : b;
        }
        return BackgroundSize{.kind = a.kind,
                              .width = between(a.width, b.width, progress),
                              .height = between(a.height, b.height, progress)};
    });
}

} // namespace ao::ui
