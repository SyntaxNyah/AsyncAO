// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/shorthands.h"

#include <QRegularExpression>

#include <optional>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr qsizetype fourthValue = 3;

const QStringList &sides()
{
    static const QStringList names{u"top"_s, u"right"_s, u"bottom"_s, u"left"_s};
    return names;
}

// One to four values: all sides; top/bottom and sides; top, sides, bottom; or clockwise from the top.
QStringList forFourSides(const QString &value)
{
    const QStringList values = splitValue(value, u' ');
    const QString &top = values.first();
    const QString right = values.value(1, top);
    return {top, right, values.value(2, top), values.value(fourthValue, right)};
}

// The pattern has %1 where the side's name goes.
void addForEachSide(Declarations &declarations, const QString &pattern, const QString &value)
{
    const QStringList values = forFourSides(value);
    for (qsizetype i = 0; i < sides().size(); ++i) {
        declarations.insert(pattern.arg(sides().at(i)), values.at(i));
    }
}

void addRadius(Declarations &declarations, const QString &value)
{
    // "across / down", or the same for both.
    const QStringList directions = splitValue(value, u'/');
    if (directions.size() > 2) {
        declarations.insert(u"border-top-left-radius"_s, value);
        return;
    }
    QStringList values = forFourSides(directions.first());
    if (directions.size() == 2) {
        const QStringList down = forFourSides(directions.last());
        for (qsizetype i = 0; i < values.size(); ++i) {
            values[i] += u' ' + down.at(i);
        }
    }
    declarations.insert(u"border-top-left-radius"_s, values.at(0));
    declarations.insert(u"border-top-right-radius"_s, values.at(1));
    declarations.insert(u"border-bottom-right-radius"_s, values.at(2));
    declarations.insert(u"border-bottom-left-radius"_s, values.at(fourthValue));
}

// The three parts of a border or an outline, which may come in any order.
struct Line
{
    // What "medium" stands for.
    QString width = u"3px"_s;
    QString style;
    QString color = u"currentcolor"_s;
};

Line readLine(const QString &value)
{
    static const QStringList styles{u"none"_s,   u"hidden"_s, u"solid"_s, u"dashed"_s, u"dotted"_s, u"double"_s,
                                    u"groove"_s, u"ridge"_s,  u"inset"_s, u"outset"_s, u"auto"_s};
    Line line;
    bool hasWidth = false;
    const QStringList words = splitValue(value, u' ');
    for (const QString &word : words) {
        if (styles.contains(word)) {
            line.style = word;
        } else if (readLength(word, {}) || (word.startsWith(u"var(") && line.style.isEmpty() && !hasWidth)) {
            // A variable that stands before the style is the width; one after it is the colour.
            line.width = word;
            hasWidth = true;
        } else if (!word.isEmpty()) {
            line.color = word;
        }
    }
    return line;
}

void addBorderSide(Declarations &declarations, const QString &side, const QString &value)
{
    Line line = readLine(value);
    if (value == u"0" || line.style == u"none" || line.style == u"hidden") {
        line = {.width = u"0"_s, .style = u"none"_s};
    }
    declarations.insert(u"border-%1-width"_s.arg(side), line.width);
    // Unlike in a browser, a border without a style is a solid one.
    declarations.insert(u"border-%1-style"_s.arg(side), line.style.isEmpty() ? u"solid"_s : line.style);
    declarations.insert(u"border-%1-color"_s.arg(side), line.color);
}

void addOutline(Declarations &declarations, const QString &value)
{
    const Line line = readLine(value);
    declarations.insert(u"outline-width"_s, line.width);
    declarations.insert(u"outline-style"_s, line.style.isEmpty() ? u"none"_s : line.style);
    declarations.insert(u"outline-color"_s, line.color);
}

void addFlex(Declarations &declarations, const QString &value)
{
    QStringList parts = splitValue(value, u' ');
    if (value == u"none") {
        parts = {u"0"_s, u"0"_s, u"auto"_s};
    } else if (value == u"auto") {
        parts = {u"1"_s, u"1"_s, u"auto"_s};
    }
    declarations.insert(u"flex-grow"_s, parts.first());
    declarations.insert(u"flex-shrink"_s, parts.value(1, u"1"_s));
    declarations.insert(u"flex-basis"_s, parts.value(2, u"0px"_s));
}

// What a line that is not written stands for: the same name, or whatever the grid chooses.
QString sameName(const QString &line)
{
    static const QRegularExpression name(u"^-?[A-Za-z_][A-Za-z0-9_-]*$"_s);
    return line != u"auto" && name.match(line).hasMatch() ? line : u"auto"_s;
}

void addGridArea(Declarations &declarations, const QString &value)
{
    // Row start, column start, row end, column end.
    QStringList lines = splitValue(value, u'/');
    for (QString &line : lines) {
        line = line.trimmed();
    }
    const QString columnStart = lines.value(1, sameName(lines.first()));
    declarations.insert(u"grid-row-start"_s, lines.first());
    declarations.insert(u"grid-column-start"_s, columnStart);
    declarations.insert(u"grid-row-end"_s, lines.value(2, sameName(lines.first())));
    declarations.insert(u"grid-column-end"_s, lines.value(fourthValue, sameName(columnStart)));
}

// "place-items: center start" says what is meant across first, then along the lines; one value says both.
void addPlace(Declarations &declarations, const QString &what, const QString &value)
{
    const QStringList words = splitValue(value, u' ');
    declarations.insert(u"align-"_s + what, words.first());
    declarations.insert(u"justify-"_s + what, words.value(1, words.first()));
}

void addGridLines(Declarations &declarations, const QString &property, const QString &value)
{
    const QStringList lines = splitValue(value, u'/');
    declarations.insert(property + u"-start", lines.first().trimmed());
    declarations.insert(property + u"-end", lines.value(1, sameName(lines.first().trimmed())).trimmed());
}

void addBackground(Declarations &declarations, const QString &value)
{
    declarations.insert(backgroundDeclarations(value));
}

// The longhand of an animation or transition that one word of the shorthand belongs to.
QString motionLonghand(const QString &word, bool hasDuration)
{
    static const QHash<QString, QString> longhands{
        {u"infinite"_s, u"iteration-count"_s},
        {u"normal"_s, u"direction"_s},
        {u"reverse"_s, u"direction"_s},
        {u"alternate"_s, u"direction"_s},
        {u"alternate-reverse"_s, u"direction"_s},
        {u"none"_s, u"fill-mode"_s},
        {u"forwards"_s, u"fill-mode"_s},
        {u"backwards"_s, u"fill-mode"_s},
        {u"both"_s, u"fill-mode"_s},
        {u"running"_s, u"play-state"_s},
        {u"paused"_s, u"play-state"_s},
    };
    if (readTime(word)) {
        return hasDuration ? u"delay"_s : u"duration"_s;
    }
    if (readTiming(word)) {
        return u"timing-function"_s;
    }
    bool isNumber = false;
    word.toDouble(&isNumber);
    return isNumber ? u"iteration-count"_s : longhands.value(word, u"name"_s);
}

void addMotion(Declarations &declarations, const QString &property, const QString &value)
{
    const bool isTransition = property == u"transition";
    if (value == u"none") {
        declarations.insert(isTransition ? u"transition-property"_s : u"animation-name"_s, value);
        return;
    }
    QHash<QString, QString> defaults{
        {u"name"_s, isTransition ? u"all"_s : u"none"_s},
        {u"duration"_s, u"0s"_s},
        {u"delay"_s, u"0s"_s},
        {u"timing-function"_s, u"ease"_s},
    };
    if (!isTransition) {
        defaults.insert({{u"iteration-count"_s, u"1"_s},
                         {u"direction"_s, u"normal"_s},
                         {u"fill-mode"_s, u"none"_s},
                         {u"play-state"_s, u"running"_s}});
    }

    QHash<QString, QStringList> lists;
    const auto entries = splitValue(value, u',');
    for (const QString &entry : entries) {
        QHash<QString, QString> longhands = defaults;
        bool hasDuration = false;
        const auto words = splitValue(entry, u' ');
        for (const QString &word : words) {
            const QString longhand = motionLonghand(word, hasDuration);
            hasDuration = hasDuration || longhand == u"duration";
            longhands.insert(longhand, word);
        }
        for (const auto &[longhand, text] : std::as_const(longhands).asKeyValueRange()) {
            lists[longhand].append(text);
        }
    }
    for (const auto &[longhand, texts] : std::as_const(lists).asKeyValueRange()) {
        const bool isProperty = isTransition && longhand == u"name";
        declarations.insert(u"%1-%2"_s.arg(property, isProperty ? u"property"_s : longhand), texts.join(u", "_s));
    }
}

// "margin-inline: 1px 2px" and its relatives name the sides by the direction of the text, which is always from left to
// right here. Nothing for a property that does not do so.
struct LogicalSides
{
    // With %1 where the side's name goes.
    QString pattern;
    QString first;
    QString second;
};

std::optional<LogicalSides> logicalSidesOf(const QString &property)
{
    static const QRegularExpression name(
        u"^(margin|padding|inset|border)-(inline|block)(?:-(start|end))?(?:-(width|style|color))?$"_s);
    enum Group { What = 1, Axis, End, Part };
    const QRegularExpressionMatch match = name.match(property);
    const QString what = match.captured(What);
    if (!match.hasMatch() || (match.hasCaptured(Part) && what != u"border")) {
        return std::nullopt;
    }
    const bool isInline = match.captured(Axis) == u"inline";
    LogicalSides sides{.pattern = what == u"inset" ? u"%1"_s : what + u"-%1",
                       .first = isInline ? u"left"_s : u"top"_s,
                       .second = isInline ? u"right"_s : u"bottom"_s};
    if (match.hasCaptured(Part)) {
        sides.pattern += u'-' + match.captured(Part);
    }
    if (match.captured(End) == u"start") {
        sides.second = sides.first;
    } else if (match.captured(End) == u"end") {
        sides.first = sides.second;
    }
    return sides;
}

// Other names for properties that have one here.
QString commonName(const QString &property)
{
    static const QHash<QString, QString> names{
        {u"inline-size"_s, u"width"_s},
        {u"block-size"_s, u"height"_s},
        {u"min-inline-size"_s, u"min-width"_s},
        {u"min-block-size"_s, u"min-height"_s},
        {u"max-inline-size"_s, u"max-width"_s},
        {u"max-block-size"_s, u"max-height"_s},
        {u"border-start-start-radius"_s, u"border-top-left-radius"_s},
        {u"border-start-end-radius"_s, u"border-top-right-radius"_s},
        {u"border-end-end-radius"_s, u"border-bottom-right-radius"_s},
        {u"border-end-start-radius"_s, u"border-bottom-left-radius"_s},
        {u"grid-gap"_s, u"gap"_s},
        {u"word-wrap"_s, u"overflow-wrap"_s},
        {u"-webkit-line-clamp"_s, u"line-clamp"_s},
        {u"-webkit-background-clip"_s, u"background-clip"_s},
        {u"-webkit-backdrop-filter"_s, u"backdrop-filter"_s},
        {u"-webkit-mask"_s, u"mask"_s},
        {u"-webkit-mask-image"_s, u"mask-image"_s},
        {u"-webkit-mask-size"_s, u"mask-size"_s},
        {u"-webkit-mask-position"_s, u"mask-position"_s},
        {u"-webkit-mask-repeat"_s, u"mask-repeat"_s},
        {u"-webkit-mask-origin"_s, u"mask-origin"_s},
        {u"-webkit-mask-clip"_s, u"mask-clip"_s},
        {u"-webkit-user-select"_s, u"user-select"_s},
    };
    return names.value(property, property);
}

// "italic bold 12px/1.5 Arial, sans-serif". What it leaves out goes back to normal.
void addFont(Declarations &declarations, QString value)
{
    static const QRegularExpression slash(u"\\s*/\\s*"_s);
    value.replace(slash, u"/"_s);
    const QStringList words = splitValue(value, u' ');
    QString style = u"normal"_s;
    QString weight = u"normal"_s;
    qsizetype size = 0;
    for (; size + 1 < words.size(); ++size) {
        const QString &word = words.at(size);
        if (word == u"italic" || word == u"oblique") {
            style = word;
        } else if (isReadable(u"font-weight"_s, word) && !word.contains(u"var(")) {
            weight = word == u"normal" ? weight : word;
        } else {
            break;
        }
    }
    const QStringList sizes = splitValue(words.at(size), u'/');
    declarations.insert(u"font-style"_s, style);
    declarations.insert(u"font-weight"_s, weight);
    declarations.insert(u"font-size"_s, sizes.first());
    declarations.insert(u"line-height"_s, sizes.value(1, u"normal"_s));
    if (size + 1 < words.size()) {
        declarations.insert(u"font-family"_s, words.sliced(size + 1).join(u' '));
    } else if (!value.startsWith(u"var(")) {
        // It needs a family. Under its own name it is refused, with a message that names it.
        declarations.insert(u"font"_s, value);
    }
}

// "rows / columns", where each row can also be the names of its areas, with its height after them.
void addGridTemplate(Declarations &declarations, const QString &value)
{
    const QStringList sides = splitValue(value, u'/');
    QStringList areas;
    QStringList rows;
    bool lacksHeight = false;
    const QStringList words = splitValue(sides.first(), u' ');
    for (const QString &word : words) {
        const bool isRow = word.startsWith(u'"') || word.startsWith(u'\'');
        if (lacksHeight && (isRow || word.startsWith(u'['))) {
            rows.append(u"auto"_s);
        }
        lacksHeight = isRow || (lacksHeight && word.startsWith(u'['));
        (isRow ? areas : rows).append(word);
    }
    if (lacksHeight) {
        rows.append(u"auto"_s);
    }
    declarations.insert(u"grid-template-areas"_s, areas.isEmpty() ? u"none"_s : areas.join(u' '));
    declarations.insert(u"grid-template-rows"_s, rows.join(u' '));
    declarations.insert(u"grid-template-columns"_s, sides.value(1, u"none"_s));
}

void addFlexFlow(Declarations &declarations, const QString &value)
{
    declarations.insert(u"flex-direction"_s, u"row"_s);
    declarations.insert(u"flex-wrap"_s, u"nowrap"_s);
    const QStringList words = splitValue(value, u' ');
    for (const QString &word : words) {
        declarations.insert(word.contains(u"wrap") ? u"flex-wrap"_s : u"flex-direction"_s, word);
    }
}

// "underline wavy red 2px" in any order.
void addTextDecoration(Declarations &declarations, const QString &value)
{
    QStringList lines;
    declarations.insert({{u"text-decoration-style"_s, u"solid"_s},
                         {u"text-decoration-color"_s, u"currentcolor"_s},
                         {u"text-decoration-thickness"_s, u"auto"_s}});
    const QStringList words = splitValue(value, u' ');
    for (const QString &word : words) {
        QString property = u"text-decoration-color"_s;
        if (word.startsWith(u"var(")) {
            // It says nothing about what it is, and a colour is by far the most common.
        } else if (word != u"none" && isReadable(u"text-decoration-style"_s, word)) {
            property = u"text-decoration-style"_s;
        } else if (word != u"none" && isReadable(u"text-decoration-thickness"_s, word)) {
            property = u"text-decoration-thickness"_s;
        } else if (isReadable(u"text-decoration-line"_s, word)) {
            lines.append(word);
            continue;
        }
        declarations.insert(property, word);
    }
    declarations.insert(u"text-decoration-line"_s, lines.isEmpty() ? u"none"_s : lines.join(u' '));
}

void addTextStroke(Declarations &declarations, const QString &value)
{
    const Line line = readLine(value);
    declarations.insert(u"-webkit-text-stroke-width"_s, line.width);
    declarations.insert(u"-webkit-text-stroke-color"_s, line.color);
}

} // namespace

void addDeclaration(Declarations &declarations, const QString &written, const QString &value)
{
    const QString property = commonName(written);
    if (isWideKeyword(value)) {
        // Any value shows which longhands a shorthand stands for; each of them then gets the keyword.
        Declarations longhands;
        addDeclaration(longhands, property, u"0s"_s);
        for (auto longhand = longhands.keyBegin(); longhand != longhands.keyEnd(); ++longhand) {
            declarations.insert(*longhand, value);
        }
    } else if (const auto logical = logicalSidesOf(property)) {
        // A border has several words for one side, everything else one word for each.
        const bool isBorder = property.startsWith(u"border") && logical->pattern == u"border-%1";
        const QStringList values = isBorder ? QStringList{value} : splitValue(value, u' ');
        addDeclaration(declarations, logical->pattern.arg(logical->first), values.first());
        addDeclaration(declarations, logical->pattern.arg(logical->second), values.last());
    } else if (property == u"font") {
        addFont(declarations, value);
    } else if (property == u"overflow") {
        const QStringList values = splitValue(value, u' ');
        declarations.insert(u"overflow-x"_s, values.value(0));
        declarations.insert(u"overflow-y"_s, values.value(1, values.value(0)));
    } else if (property == u"container") {
        const QStringList values = splitValue(value, u'/');
        declarations.insert(u"container-name"_s, values.value(0).trimmed());
        declarations.insert(u"container-type"_s, values.value(1, u"normal"_s).trimmed());
    } else if (property == u"flex-flow") {
        addFlexFlow(declarations, value);
    } else if (property == u"grid-template" || (property == u"grid" && !value.contains(u"auto-flow"))) {
        addGridTemplate(declarations, value);
    } else if (property == u"text-decoration") {
        addTextDecoration(declarations, value);
    } else if (property == u"-webkit-text-stroke") {
        addTextStroke(declarations, value);
    } else if (property == u"margin" || property == u"padding") {
        addForEachSide(declarations, property + u"-%1", value);
    } else if (property == u"inset") {
        addForEachSide(declarations, u"%1"_s, value);
    } else if (property == u"border-width" || property == u"border-color") {
        addForEachSide(declarations, u"border-%1-"_s + property.section(u'-', 1), value);
    } else if (property == u"border") {
        for (const QString &side : sides()) {
            addBorderSide(declarations, side, value);
        }
    } else if (property == u"border-top" || property == u"border-right" || property == u"border-bottom"
               || property == u"border-left") {
        addBorderSide(declarations, property.section(u'-', 1), value);
    } else if (property == u"border-image") {
        declarations.insert(borderImageDeclarations(value));
    } else if (property == u"border-style") {
        addForEachSide(declarations, u"border-%1-style"_s, value);
    } else if (property == u"outline") {
        addOutline(declarations, value);
    } else if (property == u"border-radius") {
        addRadius(declarations, value);
    } else if (property == u"background") {
        addBackground(declarations, value);
    } else if (property == u"mask") {
        const auto layers = backgroundDeclarations(value);
        for (const auto &[name, part] : layers.asKeyValueRange()) {
            const QString maskName = u"mask"_s + name.sliced(name.indexOf(u'-'));
            // It has no colour, and starts at the border.
            if (maskName != u"mask-color") {
                declarations.insert(
                    maskName,
                    maskName == u"mask-origin" ? QString(part).replace(u"padding-box"_s, u"border-box"_s) : part);
            }
        }
    } else if (property == u"flex") {
        addFlex(declarations, value);
    } else if (property == u"gap") {
        const QStringList gaps = splitValue(value, u' ');
        declarations.insert(u"row-gap"_s, gaps.first());
        declarations.insert(u"column-gap"_s, gaps.last());
    } else if (property == u"place-content" || property == u"place-items" || property == u"place-self") {
        addPlace(declarations, property.section(u'-', 1), value);
    } else if (property == u"grid-area") {
        addGridArea(declarations, value);
    } else if (property == u"grid-column" || property == u"grid-row") {
        addGridLines(declarations, property, value);
    } else if (property == u"transition" || property == u"animation") {
        addMotion(declarations, property, value);
    } else {
        declarations.insert(property, value);
    }
}

} // namespace ao::ui
