// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/style.h"

#include <QFontDatabase>
#include <QGuiApplication>
#include <QPalette>
#include <QRegularExpression>
#include <QSet>

#include <algorithm>
#include <cmath>
#include <functional>
#include <limits>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Turns the text of one property into its part of the style; false when the text is not valid.
using Reader = std::function<bool(const QString &text, const Units &units, ComputedStyle &style)>;

// Takes the part of the style that one property sets from another style.
using Copier = std::function<void(const ComputedStyle &from, ComputedStyle &to)>;

struct Property
{
    Reader read;
    Copier copy;
};

template<typename T> using Names = QHash<QString, T>;

// Picks a nested member: member<&ComputedStyle::padding, &Sides<Length>::top>(style) is style.padding.top.
template<auto First, auto... Rest> auto &member(auto &object)
{
    if constexpr (sizeof...(Rest) == 0) {
        return object.*First;
    } else {
        return member<Rest...>(object.*First);
    }
}

// For a reader that sets the member at the path.
template<auto... Path> Property property(const Reader &read)
{
    return {.read = read,
            .copy = [](const ComputedStyle &from, ComputedStyle &to) { member<Path...>(to) = member<Path...>(from); }};
}

template<auto... Path> Property lengthReader()
{
    return property<Path...>([](const QString &text, const Units &units, ComputedStyle &style) {
        const auto length = readLength(text, units);
        if (length) {
            member<Path...>(style) = *length;
        }
        return length.has_value();
    });
}

// For properties that take a length without a percentage.
template<auto... Path> Property pixelReader()
{
    return property<Path...>([](const QString &text, const Units &units, ComputedStyle &style) {
        const auto length = readLength(text, units);
        if (!length || !length->isFixed()) {
            return false;
        }
        member<Path...>(style) = length->pixels;
        return true;
    });
}

template<auto... Path> Property colorReader()
{
    return property<Path...>([](const QString &text, const Units &, ComputedStyle &style) {
        const auto color = text == u"currentcolor" ? style.color : readColor(text);
        if (color) {
            member<Path...>(style) = *color;
        }
        return color.has_value();
    });
}

// For a colour that "currentcolor" leaves open.
template<auto... Path> Property optionalColorReader()
{
    return property<Path...>([](const QString &text, const Units &, ComputedStyle &style) {
        const bool isOpen = text == u"currentcolor" || text == u"auto";
        member<Path...>(style) = isOpen ? std::nullopt : readColor(text);
        return isOpen || member<Path...>(style).has_value();
    });
}

template<auto Member> Property numberReader()
{
    return property<Member>([](const QString &text, const Units &, ComputedStyle &style) {
        using Number = std::remove_reference_t<decltype(style.*Member)>;
        const auto number = readNumber(text);
        if (number) {
            style.*Member = static_cast<Number>(*number);
        }
        return number.has_value();
    });
}

// Like nameReader, for a member of a member.
template<auto... Path, typename T> Reader namedMember(const Names<T> &names)
{
    return [names](const QString &text, const Units &, ComputedStyle &style) {
        const auto found = names.constFind(text);
        if (found != names.cend()) {
            member<Path...>(style) = *found;
        }
        return found != names.cend();
    };
}

template<auto Member, typename T> Property nameReader(const Names<T> &names)
{
    return property<Member>([names](const QString &text, const Units &, ComputedStyle &style) {
        const auto found = names.constFind(text);
        if (found == names.cend()) {
            return false;
        }
        style.*Member = *found;
        return true;
    });
}

const Names<Align> &alignNames()
{
    static const Names<Align> names{
        {u"auto"_s, Align::Auto},
        {u"normal"_s, Align::Stretch},
        {u"stretch"_s, Align::Stretch},
        {u"start"_s, Align::Start},
        {u"flex-start"_s, Align::Start},
        {u"center"_s, Align::Center},
        {u"end"_s, Align::End},
        {u"flex-end"_s, Align::End},
        {u"space-between"_s, Align::SpaceBetween},
        {u"space-around"_s, Align::SpaceAround},
        {u"space-evenly"_s, Align::SpaceEvenly},
        {u"baseline"_s, Align::Baseline},
        {u"first baseline"_s, Align::Baseline},
    };
    return names;
}

std::optional<Track> readTrack(const QString &text, const Units &units)
{
    if (text.endsWith(u"fr")) {
        bool isNumber = false;
        const double fraction = text.chopped(2).toDouble(&isNumber);
        return isNumber && std::isfinite(fraction) && fraction >= 0
            ? std::optional(Track{.kind = Track::Kind::Fraction, .length = {}, .fraction = fraction})
            : std::nullopt;
    }
    if (text == u"auto" || text == u"min-content" || text == u"max-content") {
        return Track{};
    }
    if (const auto call = readFunction(text); call && call->name == u"minmax" && call->arguments.size() == 2) {
        const auto minimum = readTrack(call->arguments.first(), units);
        const auto maximum = readTrack(call->arguments.last(), units);
        if (!minimum || !maximum) {
            return std::nullopt;
        }
        Track track = *maximum;
        if (track.kind != Track::Kind::Length) {
            track.length = minimum->length;
        }
        return track;
    }
    const auto length = readLength(text, units);
    return length ? std::optional(Track{.kind = Track::Kind::Length, .length = *length}) : std::nullopt;
}

// "[a b] 1fr [c]" with the names in brackets taken as one word each.
QStringList trackWords(const QString &text)
{
    QString joined;
    bool isInNames = false;
    for (const QChar c : text) {
        if (c == u'[') {
            joined += u" [";
            isInNames = true;
        } else if (c == u']') {
            joined += u"] ";
            isInNames = false;
        } else {
            joined += isInNames && c.isSpace() ? u',' : c;
        }
    }
    QStringList words = splitValue(joined, u' ');
    words.removeAll(QString());
    return words;
}

// Appends the tracks and line names that the text lists.
bool addTracks(const QString &text, const Units &units, TrackList &list)
{
    const QStringList words = trackWords(text);
    for (const QString &word : words) {
        if (word.startsWith(u'[') && word.endsWith(u']')) {
            const auto line = static_cast<int>(list.tracks.size()) + 1;
            const QStringList names = word.sliced(1, word.size() - 2).split(u',', Qt::SkipEmptyParts);
            if (list.lineNames.size() + names.size() > lastGridLine) {
                return false;
            }
            for (const QString &name : names) {
                list.lineNames.append({name, line});
            }
            continue;
        }
        const FunctionCall call = readFunction(word).value_or(FunctionCall{});
        if (call.name != u"repeat" || call.arguments.size() != 2) {
            const auto track = readTrack(word, units);
            if (!track || list.tracks.size() >= lastGridLine) {
                return false;
            }
            list.tracks.append(*track);
            continue;
        }
        const QString times = call.arguments.first();
        const bool fills = times == u"auto-fill" || times == u"auto-fit";
        list.fills = list.fills || fills;
        list.dropsEmpty = list.dropsEmpty || times == u"auto-fit";
        const int count = fills ? 1 : times.toInt();
        if (count < 1 || count > lastGridLine) {
            return false;
        }
        for (int i = 0; i < count; ++i) {
            const qsizetype before = list.tracks.size();
            const bool isRead
                = !call.arguments.last().contains(u"repeat(") && addTracks(call.arguments.last(), units, list);
            if (!isRead || list.tracks.size() == before) {
                return false;
            }
        }
    }
    return true;
}

std::optional<TrackList> readTracks(const QString &text, const Units &units)
{
    TrackList list;
    if (text == u"none" || text == u"auto") {
        if (text == u"auto") {
            list.tracks.append(Track{.kind = Track::Kind::Content, .length = {}});
        }
        return list;
    }
    return addTracks(text, units, list) ? std::optional(list) : std::nullopt;
}

// Rows of names in quotes, where "." stands for no name; every name has to fill a rectangle.
std::optional<GridAreas> readAreas(const QString &text)
{
    GridAreas areas;
    if (text == u"none") {
        return areas;
    }
    static const QRegularExpression quoted(u"\\s*(?:\"([^\"]*)\"|'([^']*)')\\s*"_s);
    static const QRegularExpression spaces(u"\\s+"_s);
    QHash<QString, qsizetype> indexes;
    QHash<QString, int> cells;
    qsizetype read = 0;
    for (auto row = quoted.match(text); row.hasMatch() && row.capturedStart() == read; row = quoted.match(text, read)) {
        read = row.capturedEnd();
        const QString names = row.captured(1) + row.captured(2);
        const QStringList columns = names.split(spaces, Qt::SkipEmptyParts);
        const int line = ++areas.rows;
        if (areas.columns == 0) {
            areas.columns = static_cast<int>(columns.size());
        }
        if (columns.isEmpty() || columns.size() != areas.columns || line > lastGridLine
            || areas.columns > lastGridLine) {
            return std::nullopt;
        }
        for (int i = 0; i < areas.columns; ++i) {
            const QString &name = columns.at(i);
            if (name.count(u'.') == name.size()) {
                continue;
            }
            ++cells[name];
            const auto found = indexes.constFind(name);
            if (found == indexes.cend()) {
                if (areas.named.size() >= lastGridLine) {
                    return std::nullopt;
                }
                indexes.insert(name, areas.named.size());
                areas.named.append({.name = name, .top = line, .bottom = line + 1, .left = i + 1, .right = i + 2});
                continue;
            }
            GridArea &area = areas.named[*found];
            area.bottom = line + 1;
            area.left = std::min(area.left, i + 1);
            area.right = std::max(area.right, i + 2);
        }
    }
    const auto isRectangle = [&cells](const GridArea &area) {
        return cells.value(area.name) == (area.bottom - area.top) * (area.right - area.left);
    };
    const bool isRead = read == text.size() && areas.rows > 0 && std::ranges::all_of(areas.named, isRectangle);
    return isRead ? std::optional(areas) : std::nullopt;
}

template<auto Member> Property trackReader()
{
    return property<Member>([](const QString &text, const Units &units, ComputedStyle &style) {
        const auto tracks = readTracks(text, units);
        if (tracks) {
            style.*Member = *tracks;
        }
        return tracks.has_value();
    });
}

// A line or a number of tracks.
std::optional<int> readGridNumber(const QString &text)
{
    bool isNumber = false;
    const int number = text.toInt(&isNumber);
    return isNumber && number > 0 && number <= lastGridLine ? std::optional(number) : std::nullopt;
}

bool readGridSpan(const QString &text, GridLines &lines)
{
    const auto span = readGridNumber(text.section(u' ', 1));
    lines.span = span.value_or(lines.span);
    return span.has_value();
}

bool isLineName(const QString &text)
{
    static const QRegularExpression name(u"^-?[A-Za-z_][A-Za-z0-9_-]*$"_s);
    return name.match(text).hasMatch();
}

// "auto", "span 2", a line number or the name of a line or area.
bool readGridLine(const QString &text, int &line, QString &name, GridLines &lines)
{
    if (text.startsWith(u"span ")) {
        return readGridSpan(text, lines);
    }
    const bool isFromEnd = text.startsWith(u'-');
    const auto number = readGridNumber(isFromEnd ? text.sliced(1) : text);
    line = isFromEnd ? -number.value_or(0) : number.value_or(0);
    name = !number && text != u"auto" && isLineName(text) ? text : QString();
    return number || !name.isEmpty() || text == u"auto";
}

template<auto Lines> bool readGridStart(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    GridLines &lines = style.*Lines;
    return readGridLine(text, lines.start, lines.startName, lines);
}

template<auto Lines> bool readGridEnd(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    GridLines &lines = style.*Lines;
    return readGridLine(text, lines.end, lines.endName, lines);
}

// The font of the system that a word such as "monospace" stands for, or the name itself.
QString familyNamed(const QString &name)
{
    static const QHash<QString, QFont::StyleHint> kinds{{u"monospace"_s, QFont::Monospace},
                                                        {u"ui-monospace"_s, QFont::Monospace},
                                                        {u"serif"_s, QFont::Serif},
                                                        {u"ui-serif"_s, QFont::Serif},
                                                        {u"sans-serif"_s, QFont::SansSerif}};
    if (name == u"system-ui" || name == u"ui-sans-serif") {
        return QFontDatabase::systemFont(QFontDatabase::GeneralFont).family();
    }
    const auto kind = kinds.constFind(name);
    if (kind == kinds.cend()) {
        return name;
    }
    QFont font;
    font.setStyleHint(*kind);
    return font.defaultFamily();
}

bool readFontFamily(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    if (text.trimmed().isEmpty()) {
        return false;
    }
    QStringList families;
    const auto familyNames = splitValue(text, u',');
    for (const QString &family : familyNames) {
        families.append(familyNamed(QString(family).remove(u'"').remove(u'\'')));
    }
    style.font.setFamilies(families);
    return true;
}

bool readFontSize(const QString &text, const Units &units, ComputedStyle &style)
{
    // As shares of the size of the page.
    static const Names<double> sizes{{u"xx-small"_s, 0.5625}, {u"x-small"_s, 0.625}, {u"small"_s, 0.8125},
                                     {u"medium"_s, 1.0},      {u"large"_s, 1.125},   {u"x-large"_s, 1.5},
                                     {u"xx-large"_s, 2.0},    {u"xxx-large"_s, 3.0}};
    static const Names<double> steps{{u"smaller"_s, 1 / 1.2}, {u"larger"_s, 1.2}};
    if (const double share = sizes.value(text); share > 0) {
        style.font.setPixelSize(std::max(1, qRound(share * units.rootFontSize)));
        return true;
    }
    if (const double step = steps.value(text); step > 0) {
        style.font.setPixelSize(std::max(1, qRound(step * units.fontSize)));
        return true;
    }
    const auto size = readLength(text, units);
    if (!size || size->isAuto) {
        return false;
    }
    style.font.setPixelSize(std::max(1, qRound(size->resolveOrZero(units.fontSize))));
    return true;
}

bool readFontWeight(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    if (text == u"bolder" || text == u"lighter") {
        const int before = style.font.weight();
        const bool isLight = before < (text == u"bolder" ? QFont::Medium : QFont::Bold);
        style.font.setWeight(text == u"bolder" ? (isLight ? QFont::Bold : QFont::Black)
                                               : (isLight ? QFont::Thin : QFont::Normal));
        return true;
    }
    bool isNumber = false;
    const int weight = text == u"bold" ? QFont::Bold : text == u"normal" ? QFont::Normal : text.toInt(&isNumber);
    style.font.setWeight(static_cast<QFont::Weight>(std::clamp(weight, 1, static_cast<int>(QFont::Black))));
    return isNumber || text == u"bold" || text == u"normal";
}

bool readFontStyle(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    style.font.setItalic(text == u"italic" || text == u"oblique");
    return true;
}

bool readDecorationLines(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    const QStringList words = splitValue(text, u' ');
    LineDecoration &lines = style.decoration;
    lines.isUnderlined = words.contains(u"underline");
    lines.isOverlined = words.contains(u"overline");
    lines.isStruckOut = words.contains(u"line-through");
    const int wordCount = (lines.isUnderlined ? 1 : 0) + (lines.isOverlined ? 1 : 0) + (lines.isStruckOut ? 1 : 0);
    return text == u"none" || words.size() == wordCount;
}

bool readDecorationThickness(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto thickness = readLength(text == u"from-font" ? u"auto"_s : text, units);
    // A percentage is one of the font size.
    style.decoration.thickness = thickness.value_or(Length());
    return thickness.has_value() && text != u"none";
}

bool readTextWrap(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    static const QStringList known{u"wrap"_s, u"nowrap"_s, u"balance"_s, u"pretty"_s, u"stable"_s};
    style.wrapsText = text != u"nowrap";
    style.balancesLines = text == u"balance";
    return known.contains(text);
}

std::optional<double> readSpacing(const QString &text, const Units &units)
{
    const auto spacing = readLength(text == u"normal" ? u"0"_s : text, units);
    return spacing && !spacing->isAuto ? std::optional(spacing->pixels) : std::nullopt;
}

bool readLetterSpacing(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto spacing = readSpacing(text, units);
    if (spacing) {
        style.font.setLetterSpacing(QFont::AbsoluteSpacing, *spacing);
    }
    return spacing.has_value();
}

bool readWordSpacing(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto spacing = readSpacing(text, units);
    if (spacing) {
        style.font.setWordSpacing(*spacing);
    }
    return spacing.has_value();
}

bool readLineHeight(const QString &text, const Units &units, ComputedStyle &style)
{
    if (text == u"normal") {
        style.lineHeight = 0;
        return true;
    }
    bool isFactor = false;
    const double factor = text.toDouble(&isFactor);
    if (isFactor) {
        style.lineHeight = factor * units.fontSize;
        return true;
    }
    const auto length = readLength(text, units);
    if (length) {
        style.lineHeight = length->resolveOrZero(units.fontSize);
    }
    return length.has_value();
}

template<auto Member> bool readFilterList(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto filter = readFilter(text, units);
    style.*Member = filter.value_or(Filter());
    return filter.has_value();
}

bool readClipPath(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto shape = readClipShape(text, units);
    style.clipPath = shape.value_or(ClipShape());
    return shape.has_value();
}

bool readShadowList(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto shadows = readShadows(text, units);
    style.shadows = shadows.value_or(QList<Shadow>());
    return shadows.has_value();
}

// The translate, rotate and scale properties are transform functions without the brackets.
template<auto Member> Property singleTransformReader(const QString &function, QChar separator)
{
    return property<Member>([function, separator](const QString &text, const Units &units, ComputedStyle &style) {
        const QString arguments = splitValue(text, separator).join(u", "_s);
        const QString call = text == u"none" ? text : u"%1(%2)"_s.arg(function, arguments);
        const auto transform = readTransform(call, units);
        if (transform) {
            style.*Member = *transform;
        }
        return transform.has_value();
    });
}

bool readTransformList(const QString &text, const Units &units, ComputedStyle &style)
{
    const auto transform = readTransform(text, units);
    style.transform = transform.value_or(Transform());
    return transform.has_value();
}

bool readTransformOrigin(const QString &text, const Units &units, ComputedStyle &style)
{
    static const Names<QString> positions{
        {u"left"_s, u"0%"_s},    {u"top"_s, u"0%"_s},      {u"center"_s, u"50%"_s},
        {u"right"_s, u"100%"_s}, {u"bottom"_s, u"100%"_s},
    };
    QStringList parts = splitValue(text, u' ');
    if (parts.size() == 1) {
        parts.append(u"center"_s);
    }
    if (parts.first() == u"top" || parts.first() == u"bottom") {
        std::swap(parts[0], parts[1]);
    }
    for (QString &part : parts) {
        part = positions.value(part, part);
    }
    const auto origin = readTransform(u"translate(%1)"_s.arg(parts.join(u", "_s)), units);
    if (origin) {
        style.transformOrigin = *origin;
    }
    return origin.has_value();
}

bool readCaretColor(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    if (text == u"auto") {
        style.caretColor.reset();
        return true;
    }
    style.caretColor = text == u"currentcolor" ? style.color : readColor(text);
    return style.caretColor.has_value();
}

bool readDisplay(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    static const QHash<QString, Display> names{{u"none"_s, Display::None},       {u"block"_s, Display::Block},
                                               {u"flow-root"_s, Display::Block}, {u"flex"_s, Display::Flex},
                                               {u"grid"_s, Display::Grid},       {u"inline"_s, Display::Inline}};
    constexpr QStringView prefix = u"inline-";
    const bool isBoxInLine = text.startsWith(prefix);
    const auto found = names.constFind(isBoxInLine ? text.sliced(prefix.size()) : text);
    if (found == names.cend()) {
        return false;
    }
    style.display = *found;
    style.standsInLine = isBoxInLine || *found == Display::Inline;
    return true;
}

bool readVerticalAlign(const QString &text, const Units &units, ComputedStyle &style)
{
    using Kind = VerticalAlign::Kind;
    static const QHash<QString, Kind> names{{u"baseline"_s, Kind::Baseline}, {u"sub"_s, Kind::Sub},
                                            {u"super"_s, Kind::Super},       {u"top"_s, Kind::Top},
                                            {u"text-top"_s, Kind::Top},      {u"middle"_s, Kind::Middle},
                                            {u"bottom"_s, Kind::Bottom},     {u"text-bottom"_s, Kind::Bottom}};
    if (const auto found = names.constFind(text); found != names.cend()) {
        style.verticalAlign = {.kind = *found};
        return true;
    }
    const auto length = readLength(text, units);
    if (length && !length->isAuto) {
        style.verticalAlign = {.kind = Kind::Length, .length = *length};
    }
    return length && !length->isAuto;
}

bool readContent(const QString &text, const Units & /*units*/, ComputedStyle &style)
{
    const bool isText = text.size() >= 2 && (text.startsWith(u'"') || text.startsWith(u'\''));
    if (isText) {
        style.content = text.sliced(1, text.size() - 2);
    } else {
        style.content.reset();
    }
    return isText || text == u"none" || text == u"normal";
}

// Transitions and animations are lists: the first value of each property belongs to the first entry, and so on.
template<auto List>
Property
listReader(std::function<
               bool(const QString &text,
                    typename std::remove_reference_t<decltype(std::declval<ComputedStyle>().*List)>::value_type &entry)>
               readEntry,
           bool setsCount)
{
    return property<List>(
        [readEntry = std::move(readEntry), setsCount](const QString &text, const Units &, ComputedStyle &style) {
            auto &list = style.*List;
            const QStringList parts = splitValue(text, u',');
            if (setsCount) {
                list.resize(text == u"none" ? 0 : parts.size());
            }
            for (qsizetype i = 0; i < list.size(); ++i) {
                if (!readEntry(parts.at(i % parts.size()), list[i])) {
                    return false;
                }
            }
            return true;
        });
}

template<auto Member, typename Entry> bool readEntryTime(const QString &text, Entry &entry)
{
    const auto time = readTime(text);
    if (time) {
        entry.*Member = *time;
    }
    return time.has_value();
}

template<auto Member, typename Entry> bool readEntryDuration(const QString &text, Entry &entry)
{
    return readEntryTime<Member, Entry>(text, entry) && (entry.*Member).count() >= 0;
}

template<typename Entry> bool readEntryTiming(const QString &text, Entry &entry)
{
    const auto timing = readTiming(text);
    if (timing) {
        entry.timing = *timing;
    }
    return timing.has_value();
}

bool readIterations(const QString &text, Animation &animation)
{
    bool isNumber = false;
    const double count = text.toDouble(&isNumber);
    animation.iterations = text == u"infinite" ? std::numeric_limits<double>::infinity() : count;
    return (isNumber && std::isfinite(count) && count >= 0) || text == u"infinite";
}

bool readAnimationDirection(const QString &text, Animation &animation)
{
    animation.startsReversed = text.endsWith(u"reverse");
    animation.alternates = text.startsWith(u"alternate");
    return animation.startsReversed || animation.alternates || text == u"normal";
}

bool readFillMode(const QString &text, Animation &animation)
{
    animation.fillsBefore = text == u"both" || text == u"backwards";
    animation.fillsAfter = text == u"both" || text == u"forwards";
    return animation.fillsBefore || animation.fillsAfter || text == u"none";
}

// The parts of the font that are properties of their own.
Property fontProperty(const Reader &read, void (*copy)(const QFont &from, QFont &to))
{
    // Without the family an @font-face rule put in, which is worked out again where the copy lands.
    return {.read = read, .copy = [copy](const ComputedStyle &from, ComputedStyle &to) {
                copy(from.writtenFont ? *from.writtenFont : from.font, to.font);
            }};
}

void addWrappingReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    // Whether lines wrap, and what stays of the spaces.
    static const Names<std::pair<bool, Spaces>> whiteSpaces{
        {u"normal"_s, {true, Spaces::Collapse}},        {u"nowrap"_s, {false, Spaces::Collapse}},
        {u"pre"_s, {false, Spaces::Preserve}},          {u"pre-wrap"_s, {true, Spaces::Preserve}},
        {u"pre-line"_s, {true, Spaces::PreserveLines}},
    };
    readers.insert(u"white-space"_s,
                   Property{.read =
                                [](const QString &text, const Units &, ComputedStyle &style) {
                                    const auto found = whiteSpaces.constFind(text);
                                    if (found == whiteSpaces.cend()) {
                                        return false;
                                    }
                                    style.wrapsText = found->first;
                                    style.spaces = found->second;
                                    return true;
                                },
                            .copy =
                                [](const ComputedStyle &from, ComputedStyle &to) {
                                    to.wrapsText = from.wrapsText;
                                    to.spaces = from.spaces;
                                }});
    const Names<bool> wraps{{u"normal"_s, false}, {u"anywhere"_s, true}, {u"break-word"_s, true}};
    readers.insert(u"overflow-wrap"_s, nameReader<&S::breaksLongWords>(wraps));
    readers.insert(u"text-wrap"_s,
                   Property{.read = readTextWrap, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                                to.wrapsText = from.wrapsText;
                                to.balancesLines = from.balancesLines;
                            }});
    readers.insert(u"text-indent"_s, lengthReader<&S::textIndent>());
    readers.insert(u"word-break"_s,
                   nameReader<&S::wordBreak>(Names<WordBreak>{{u"normal"_s, WordBreak::Normal},
                                                              {u"break-all"_s, WordBreak::BreakAll},
                                                              {u"keep-all"_s, WordBreak::KeepAll}}));
}

void addDecorationReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    using D = LineDecoration;
    readers.insert(u"text-decoration-line"_s,
                   Property{.read = readDecorationLines, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                                to.decoration.isUnderlined = from.decoration.isUnderlined;
                                to.decoration.isOverlined = from.decoration.isOverlined;
                                to.decoration.isStruckOut = from.decoration.isStruckOut;
                            }});
    const Names<D::Style> lines{{u"solid"_s, D::Style::Solid},
                                {u"double"_s, D::Style::Double},
                                {u"dotted"_s, D::Style::Dotted},
                                {u"dashed"_s, D::Style::Dashed},
                                {u"wavy"_s, D::Style::Wavy}};
    readers.insert(u"text-decoration-style"_s,
                   property<&S::decoration, &D::style>(namedMember<&S::decoration, &D::style>(lines)));
    readers.insert(u"text-decoration-color"_s, optionalColorReader<&S::decoration, &D::color>());
    readers.insert(u"text-decoration-thickness"_s, property<&S::decoration, &D::thickness>(readDecorationThickness));
    readers.insert(u"text-underline-offset"_s, lengthReader<&S::decoration, &D::offset>());
    readers.insert(u"-webkit-text-stroke-width"_s, pixelReader<&S::stroke, &TextStroke::width>());
    readers.insert(u"-webkit-text-stroke-color"_s, optionalColorReader<&S::stroke, &TextStroke::color>());
    readers.insert(u"-webkit-text-fill-color"_s, optionalColorReader<&S::fillColor>());
}

void addTextReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    readers.insert(u"font-family"_s,
                   fontProperty(readFontFamily, [](const QFont &from, QFont &to) { to.setFamilies(from.families()); }));
    readers.insert(u"font-size"_s,
                   fontProperty(readFontSize, [](const QFont &from, QFont &to) { to.setPixelSize(from.pixelSize()); }));
    readers.insert(u"font-weight"_s,
                   fontProperty(readFontWeight, [](const QFont &from, QFont &to) { to.setWeight(from.weight()); }));
    readers.insert(u"font-style"_s,
                   fontProperty(readFontStyle, [](const QFont &from, QFont &to) { to.setItalic(from.italic()); }));
    readers.insert(u"word-spacing"_s, fontProperty(readWordSpacing, [](const QFont &from, QFont &to) {
                       to.setWordSpacing(from.wordSpacing());
                   }));
    addDecorationReaders(readers);
    readers.insert(u"letter-spacing"_s, fontProperty(readLetterSpacing, [](const QFont &from, QFont &to) {
                       to.setLetterSpacing(from.letterSpacingType(), from.letterSpacing());
                   }));
    readers.insert(u"line-height"_s, property<&S::lineHeight>(readLineHeight));
    static const Names<QFont::Capitalization> transforms{{u"none"_s, QFont::MixedCase},
                                                         {u"uppercase"_s, QFont::AllUppercase},
                                                         {u"lowercase"_s, QFont::AllLowercase},
                                                         {u"capitalize"_s, QFont::Capitalize}};
    readers.insert(u"text-transform"_s,
                   fontProperty(
                       [](const QString &text, const Units &, ComputedStyle &style) {
                           const auto found = transforms.constFind(text);
                           if (found != transforms.cend()) {
                               style.font.setCapitalization(*found);
                           }
                           return found != transforms.cend();
                       },
                       [](const QFont &from, QFont &to) { to.setCapitalization(from.capitalization()); }));
    readers.insert(u"text-shadow"_s,
                   property<&S::textShadows>([](const QString &text, const Units &units, ComputedStyle &style) {
                       const auto shadows = readShadows(text, units);
                       if (!shadows || std::ranges::any_of(*shadows, &Shadow::isInset)) {
                           return false;
                       }
                       style.textShadows = *shadows;
                       return true;
                   }));
    readers.insert(u"color"_s, colorReader<&S::color>());
    readers.insert(u"caret-color"_s, property<&S::caretColor>(readCaretColor));
    // light-dark() follows the system, so this has nothing to do; "light" and "dark" alone would, and are refused.
    readers.insert(u"color-scheme"_s,
                   Property{.read =
                                [](const QString &text, const Units &, ComputedStyle &) {
                                    return text == u"normal" || text == u"light dark" || text == u"dark light";
                                },
                            .copy = [](const ComputedStyle &, ComputedStyle &) { }});
    readers.insert(u"content"_s, property<&S::content>(readContent));
    readers.insert(u"text-align"_s,
                   nameReader<&S::textAlignment>(Names<Qt::Alignment>{{u"left"_s, Qt::AlignLeft},
                                                                      {u"start"_s, Qt::AlignLeft},
                                                                      {u"center"_s, Qt::AlignHCenter},
                                                                      {u"right"_s, Qt::AlignRight},
                                                                      {u"end"_s, Qt::AlignRight},
                                                                      {u"justify"_s, Qt::AlignJustify}}));
    addWrappingReaders(readers);
}

void addArrangementReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    readers.insert(u"display"_s, {.read = readDisplay, .copy = [](const S &from, S &to) {
                                      to.display = from.display;
                                      to.standsInLine = from.standsInLine;
                                  }});
    readers.insert(u"container-type"_s,
                   nameReader<&S::containerType>(Names<ContainerType>{{u"normal"_s, ContainerType::Normal},
                                                                      {u"inline-size"_s, ContainerType::InlineSize},
                                                                      {u"size"_s, ContainerType::Size}}));
    readers.insert(u"container-name"_s, property<&S::containerNames>([](const QString &text, const Units &, S &style) {
                       style.containerNames = text == u"none" ? QStringList() : splitValue(text, u' ');
                       return true;
                   }));
    readers.insert(u"vertical-align"_s, property<&S::verticalAlign>(readVerticalAlign));
    readers.insert(u"flex-direction"_s,
                   nameReader<&S::direction>(Names<Direction>{{u"row"_s, Direction::Row},
                                                              {u"row-reverse"_s, Direction::RowReverse},
                                                              {u"column"_s, Direction::Column},
                                                              {u"column-reverse"_s, Direction::ColumnReverse}}));
    readers.insert(u"flex-wrap"_s,
                   Property{.read =
                                [](const QString &text, const Units &, ComputedStyle &style) {
                                    const bool isReverse = text == u"wrap-reverse";
                                    style.wraps = isReverse || text == u"wrap";
                                    style.wrapsReverse = isReverse;
                                    return style.wraps || text == u"nowrap";
                                },
                            .copy =
                                [](const ComputedStyle &from, ComputedStyle &to) {
                                    to.wraps = from.wraps;
                                    to.wrapsReverse = from.wrapsReverse;
                                }});
    readers.insert(u"flex-grow"_s, numberReader<&S::grow>());
    readers.insert(u"flex-shrink"_s, numberReader<&S::shrink>());
    readers.insert(u"flex-basis"_s, lengthReader<&S::basis>());
    readers.insert(u"order"_s, numberReader<&S::order>());
    readers.insert(u"justify-content"_s, nameReader<&S::justifyContent>(alignNames()));
    readers.insert(u"align-items"_s, nameReader<&S::alignItems>(alignNames()));
    readers.insert(u"align-self"_s, nameReader<&S::alignSelf>(alignNames()));
    readers.insert(u"align-content"_s, nameReader<&S::alignContent>(alignNames()));
    readers.insert(u"justify-items"_s, nameReader<&S::justifyItems>(alignNames()));
    readers.insert(u"justify-self"_s, nameReader<&S::justifySelf>(alignNames()));
    readers.insert(u"row-gap"_s, lengthReader<&S::rowGap>());
    readers.insert(u"column-gap"_s, lengthReader<&S::columnGap>());
    readers.insert(u"grid-template-columns"_s, trackReader<&S::columns>());
    readers.insert(u"grid-template-rows"_s, trackReader<&S::rows>());
    readers.insert(u"grid-auto-columns"_s, trackReader<&S::autoColumns>());
    readers.insert(u"grid-auto-rows"_s, trackReader<&S::autoRows>());
    readers.insert(u"grid-template-areas"_s,
                   property<&S::areas>([](const QString &text, const Units &, ComputedStyle &style) {
                       const auto areas = readAreas(text);
                       style.areas = areas.value_or(GridAreas());
                       return areas.has_value();
                   }));
    readers.insert(u"grid-auto-flow"_s,
                   Property{.read =
                                [](const QString &text, const Units &, ComputedStyle &style) {
                                    QStringList words = text.split(u' ', Qt::SkipEmptyParts);
                                    style.gridFillsHoles = words.removeAll(u"dense"_s) == 1;
                                    const QString direction = words.value(0, u"row"_s);
                                    style.gridFlowsByColumn = direction == u"column";
                                    return words.size() <= 1 && (style.gridFlowsByColumn || direction == u"row");
                                },
                            .copy =
                                [](const ComputedStyle &from, ComputedStyle &to) {
                                    to.gridFlowsByColumn = from.gridFlowsByColumn;
                                    to.gridFillsHoles = from.gridFillsHoles;
                                }});
    readers.insert(
        u"grid-column-start"_s,
        Property{.read = readGridStart<&S::column>, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                     to.column.start = from.column.start;
                     to.column.startName = from.column.startName;
                     to.column.span = from.column.span;
                 }});
    readers.insert(u"grid-column-end"_s,
                   Property{.read = readGridEnd<&S::column>, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                                to.column.end = from.column.end;
                                to.column.endName = from.column.endName;
                                to.column.span = from.column.span;
                            }});
    readers.insert(u"grid-row-start"_s,
                   Property{.read = readGridStart<&S::row>, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                                to.row.start = from.row.start;
                                to.row.startName = from.row.startName;
                                to.row.span = from.row.span;
                            }});
    readers.insert(u"grid-row-end"_s,
                   Property{.read = readGridEnd<&S::row>, .copy = [](const ComputedStyle &from, ComputedStyle &to) {
                                to.row.end = from.row.end;
                                to.row.endName = from.row.endName;
                                to.row.span = from.row.span;
                            }});
    readers.insert(u"position"_s,
                   nameReader<&S::position>(Names<Position>{{u"static"_s, Position::Static},
                                                            {u"relative"_s, Position::Relative},
                                                            {u"absolute"_s, Position::Absolute},
                                                            {u"fixed"_s, Position::Fixed},
                                                            {u"sticky"_s, Position::Sticky}}));
    readers.insert(u"z-index"_s, numberReader<&S::zIndex>());
}

bool readAspectRatio(const QString &text, const Units &, ComputedStyle &style)
{
    if (text == u"auto") {
        style.aspectRatio = 0;
        return true;
    }
    const QStringList parts = splitValue(text, u'/');
    const auto width = readNumber(parts.first().trimmed());
    const auto height = parts.size() > 1 ? readNumber(parts.at(1).trimmed()) : std::optional(1.0);
    if (!width || !height || *width < 0 || *height < 0 || parts.size() > 2) {
        return false;
    }
    style.aspectRatio = *height > 0 ? *width / *height : 0;
    return true;
}

void addPointerReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    static const Names<std::optional<Qt::CursorShape>> cursors{
        {u"auto"_s, std::nullopt},
        {u"default"_s, Qt::ArrowCursor},
        {u"none"_s, Qt::BlankCursor},
        {u"pointer"_s, Qt::PointingHandCursor},
        {u"text"_s, Qt::IBeamCursor},
        {u"wait"_s, Qt::WaitCursor},
        {u"progress"_s, Qt::BusyCursor},
        {u"help"_s, Qt::WhatsThisCursor},
        {u"crosshair"_s, Qt::CrossCursor},
        {u"move"_s, Qt::SizeAllCursor},
        {u"grab"_s, Qt::OpenHandCursor},
        {u"grabbing"_s, Qt::ClosedHandCursor},
        {u"not-allowed"_s, Qt::ForbiddenCursor},
        {u"ew-resize"_s, Qt::SizeHorCursor},
        {u"ns-resize"_s, Qt::SizeVerCursor},
        {u"nwse-resize"_s, Qt::SizeFDiagCursor},
        {u"nesw-resize"_s, Qt::SizeBDiagCursor},
        {u"col-resize"_s, Qt::SplitHCursor},
        {u"row-resize"_s, Qt::SplitVCursor},
    };
    readers.insert(u"cursor"_s, nameReader<&S::cursor>(cursors));
    readers.insert(u"pointer-events"_s,
                   nameReader<&S::takesPointer>(Names<bool>{{u"auto"_s, true}, {u"none"_s, false}}));
    readers.insert(u"user-select"_s, nameReader<&S::selectsText>(Names<bool>{{u"text"_s, true}, {u"none"_s, false}}));
}

void addLineReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    using L = Sides<LineStyle>;
    const Names<LineStyle> lines{{u"solid"_s, LineStyle::Solid},   {u"dashed"_s, LineStyle::Dashed},
                                 {u"dotted"_s, LineStyle::Dotted}, {u"double"_s, LineStyle::Double},
                                 {u"none"_s, LineStyle::None},     {u"hidden"_s, LineStyle::None}};
    readers.insert(u"border-top-style"_s,
                   property<&S::borderStyle, &L::top>(namedMember<&S::borderStyle, &L::top>(lines)));
    readers.insert(u"border-right-style"_s,
                   property<&S::borderStyle, &L::right>(namedMember<&S::borderStyle, &L::right>(lines)));
    readers.insert(u"border-bottom-style"_s,
                   property<&S::borderStyle, &L::bottom>(namedMember<&S::borderStyle, &L::bottom>(lines)));
    readers.insert(u"border-left-style"_s,
                   property<&S::borderStyle, &L::left>(namedMember<&S::borderStyle, &L::left>(lines)));
    readers.insert(u"outline-style"_s, nameReader<&S::outlineStyle>(lines));
    readers.insert(u"outline-width"_s, pixelReader<&S::outlineWidth>());
    readers.insert(u"outline-offset"_s, pixelReader<&S::outlineOffset>());
    readers.insert(u"outline-color"_s, colorReader<&S::outlineColor>());
}

void addSizeReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    using L = Sides<Length>;
    readers.insert(u"box-sizing"_s,
                   nameReader<&S::sizesIncludeEdges>(Names<bool>{{u"border-box"_s, true}, {u"content-box"_s, false}}));
    readers.insert(u"aspect-ratio"_s, property<&S::aspectRatio>(readAspectRatio));
    readers.insert(u"width"_s, lengthReader<&S::width>());
    readers.insert(u"height"_s, lengthReader<&S::height>());
    readers.insert(u"min-width"_s, lengthReader<&S::minimumWidth>());
    readers.insert(u"min-height"_s, lengthReader<&S::minimumHeight>());
    readers.insert(u"max-width"_s, lengthReader<&S::maximumWidth>());
    readers.insert(u"max-height"_s, lengthReader<&S::maximumHeight>());
    readers.insert(u"top"_s, lengthReader<&S::inset, &L::top>());
    readers.insert(u"right"_s, lengthReader<&S::inset, &L::right>());
    readers.insert(u"bottom"_s, lengthReader<&S::inset, &L::bottom>());
    readers.insert(u"left"_s, lengthReader<&S::inset, &L::left>());
    readers.insert(u"margin-top"_s, lengthReader<&S::margin, &L::top>());
    readers.insert(u"margin-right"_s, lengthReader<&S::margin, &L::right>());
    readers.insert(u"margin-bottom"_s, lengthReader<&S::margin, &L::bottom>());
    readers.insert(u"margin-left"_s, lengthReader<&S::margin, &L::left>());
    readers.insert(u"padding-top"_s, lengthReader<&S::padding, &L::top>());
    readers.insert(u"padding-right"_s, lengthReader<&S::padding, &L::right>());
    readers.insert(u"padding-bottom"_s, lengthReader<&S::padding, &L::bottom>());
    readers.insert(u"padding-left"_s, lengthReader<&S::padding, &L::left>());
    const Names<Overflow> overflows{{u"visible"_s, Overflow::Visible},
                                    {u"hidden"_s, Overflow::Hidden},
                                    {u"clip"_s, Overflow::Hidden},
                                    {u"auto"_s, Overflow::Scroll},
                                    {u"scroll"_s, Overflow::Scroll}};
    readers.insert(u"overflow-x"_s, nameReader<&S::overflowX>(overflows));
    readers.insert(u"overflow-y"_s, nameReader<&S::overflowY>(overflows));
}

// For one of the lists of backgroundLayers or mask.
template<auto Lists, auto List, typename Read> Property listsReader(Read read)
{
    return property<Lists, List>([read](const QString &text, const Units &units, ComputedStyle &style) {
        auto values = [&] {
            if constexpr (std::is_invocable_v<Read, const QString &, const Units &>) {
                return read(text, units);
            } else {
                return read(text);
            }
        }();
        if (values) {
            member<Lists, List>(style) = *values;
        }
        return values.has_value();
    });
}

// A mask is made of the same layers as a background.
template<auto Lists> void addLayerReaders(QHash<QString, Property> &readers, const QString &prefix)
{
    using L = BackgroundLists;
    readers.insert(prefix + u"-image", listsReader<Lists, &L::images>(readBackgroundImages));
    readers.insert(prefix + u"-size", listsReader<Lists, &L::sizes>(readBackgroundSizes));
    readers.insert(prefix + u"-position", listsReader<Lists, &L::positions>(readBackgroundPositions));
    readers.insert(prefix + u"-repeat", listsReader<Lists, &L::repeats>(readBackgroundRepeats));
    readers.insert(prefix + u"-origin", listsReader<Lists, &L::origins>(readBackgroundBoxes));
    readers.insert(prefix + u"-clip", listsReader<Lists, &L::clips>(readBackgroundBoxes));
}

// One radius for both directions, or one for each.
template<auto Corner> Property cornerReader()
{
    return property<&ComputedStyle::radius, Corner>([](const QString &text, const Units &units, ComputedStyle &style) {
        const QStringList words = splitValue(text, u' ');
        const auto across = readLength(words.constFirst(), units);
        const auto down = readLength(words.constLast(), units);
        const bool isRead = words.size() <= 2 && across && down && !across->isAuto && !down->isAuto;
        if (isRead) {
            style.radius.*Corner = {.across = *across, .down = *down};
        }
        return isRead;
    });
}

void addBorderImageReaders(QHash<QString, Property> &readers)
{
    const auto plain = [](bool (*read)(const QString &, BorderImage &)) -> Reader {
        return
            [read](const QString &text, const Units &, ComputedStyle &style) { return read(text, style.borderImage); };
    };
    const auto withUnits = [](bool (*read)(const QString &, const Units &, BorderImage &)) -> Reader {
        return [read](const QString &text, const Units &units, ComputedStyle &style) {
            return read(text, units, style.borderImage);
        };
    };
    const auto add
        = [&readers](const QString &name, const Reader &read, void (*copy)(const BorderImage &, BorderImage &)) {
              readers.insert(name, Property{.read = read, .copy = [copy](const ComputedStyle &from, ComputedStyle &to) {
                                                copy(from.borderImage, to.borderImage);
                                            }});
          };
    add(u"border-image-source"_s, plain(readBorderImageSource),
        [](const BorderImage &from, BorderImage &to) { to.picture = from.picture; });
    add(u"border-image-slice"_s, plain(readBorderImageSlice), [](const BorderImage &from, BorderImage &to) {
        to.slice = from.slice;
        to.fillsMiddle = from.fillsMiddle;
    });
    add(u"border-image-width"_s, withUnits(readBorderImageWidth),
        [](const BorderImage &from, BorderImage &to) { to.width = from.width; });
    add(u"border-image-outset"_s, withUnits(readBorderImageOutset),
        [](const BorderImage &from, BorderImage &to) { to.outset = from.outset; });
    add(u"border-image-repeat"_s, plain(readBorderImageRepeat), [](const BorderImage &from, BorderImage &to) {
        to.repeatX = from.repeatX;
        to.repeatY = from.repeatY;
    });
}

void addPaintReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    using W = Sides<double>;
    using C = Sides<QColor>;
    using R = Corners<CornerRadius>;
    readers.insert(u"background-color"_s, colorReader<&S::background>());
    addLayerReaders<&S::backgroundLayers>(readers, u"background"_s);
    addLayerReaders<&S::mask>(readers, u"mask"_s);
    addBorderImageReaders(readers);
    readers.insert(u"border-top-width"_s, pixelReader<&S::borderWidth, &W::top>());
    readers.insert(u"border-right-width"_s, pixelReader<&S::borderWidth, &W::right>());
    readers.insert(u"border-bottom-width"_s, pixelReader<&S::borderWidth, &W::bottom>());
    readers.insert(u"border-left-width"_s, pixelReader<&S::borderWidth, &W::left>());
    readers.insert(u"border-top-color"_s, colorReader<&S::borderColor, &C::top>());
    readers.insert(u"border-right-color"_s, colorReader<&S::borderColor, &C::right>());
    readers.insert(u"border-bottom-color"_s, colorReader<&S::borderColor, &C::bottom>());
    readers.insert(u"border-left-color"_s, colorReader<&S::borderColor, &C::left>());
    readers.insert(u"border-top-left-radius"_s, cornerReader<&R::topLeft>());
    readers.insert(u"border-top-right-radius"_s, cornerReader<&R::topRight>());
    readers.insert(u"border-bottom-right-radius"_s, cornerReader<&R::bottomRight>());
    readers.insert(u"border-bottom-left-radius"_s, cornerReader<&R::bottomLeft>());
    readers.insert(u"box-shadow"_s, property<&S::shadows>(readShadowList));
    readers.insert(u"isolation"_s, nameReader<&S::isIsolated>(Names<bool>{{u"auto"_s, false}, {u"isolate"_s, true}}));
    readers.insert(u"object-position"_s,
                   property<&S::objectPosition>([](const QString &text, const Units &units, ComputedStyle &style) {
                       const auto point = readPoint(text, units);
                       if (point) {
                           style.objectPosition = *point;
                       }
                       return point.has_value();
                   }));
    readers.insert(u"filter"_s, property<&S::filter>(readFilterList<&S::filter>));
    readers.insert(u"backdrop-filter"_s, property<&S::backdropFilter>(readFilterList<&S::backdropFilter>));
    readers.insert(u"clip-path"_s, property<&S::clipPath>(readClipPath));
    readers.insert(u"mix-blend-mode"_s,
                   nameReader<&S::blendMode>(Names<BlendMode>{{u"normal"_s, BlendMode::Normal},
                                                              {u"multiply"_s, BlendMode::Multiply},
                                                              {u"screen"_s, BlendMode::Screen},
                                                              {u"overlay"_s, BlendMode::Overlay},
                                                              {u"darken"_s, BlendMode::Darken},
                                                              {u"lighten"_s, BlendMode::Lighten},
                                                              {u"color-dodge"_s, BlendMode::ColorDodge},
                                                              {u"color-burn"_s, BlendMode::ColorBurn},
                                                              {u"hard-light"_s, BlendMode::HardLight},
                                                              {u"soft-light"_s, BlendMode::SoftLight},
                                                              {u"difference"_s, BlendMode::Difference},
                                                              {u"exclusion"_s, BlendMode::Exclusion},
                                                              {u"hue"_s, BlendMode::Hue},
                                                              {u"saturation"_s, BlendMode::Saturation},
                                                              {u"color"_s, BlendMode::Color},
                                                              {u"luminosity"_s, BlendMode::Luminosity},
                                                              {u"plus-lighter"_s, BlendMode::PlusLighter}}));
    readers.insert(u"text-overflow"_s,
                   nameReader<&S::endsInDots>(Names<bool>{{u"clip"_s, false}, {u"ellipsis"_s, true}}));
    readers.insert(u"line-clamp"_s,
                   property<&S::mostLines>([](const QString &text, const Units &, ComputedStyle &style) {
                       bool isNumber = false;
                       const int lines = text.toInt(&isNumber);
                       style.mostLines = isNumber ? lines : 0;
                       return isNumber ? lines > 0 : text == u"none";
                   }));
    readers.insert(u"object-fit"_s,
                   nameReader<&S::fit>(Names<Fit>{{u"fill"_s, Fit::Fill},
                                                  {u"contain"_s, Fit::Contain},
                                                  {u"cover"_s, Fit::Cover},
                                                  {u"none"_s, Fit::None},
                                                  {u"scale-down"_s, Fit::ScaleDown}}));
    readers.insert(u"image-rendering"_s,
                   nameReader<&S::smoothsPictures>(Names<bool>{{u"auto"_s, true},
                                                               {u"smooth"_s, true},
                                                               {u"high-quality"_s, true},
                                                               {u"pixelated"_s, false},
                                                               {u"crisp-edges"_s, false}}));
    readers.insert(u"opacity"_s, numberReader<&S::opacity>());
    readers.insert(u"visibility"_s, nameReader<&S::isVisible>(Names<bool>{{u"visible"_s, true}, {u"hidden"_s, false}}));
}

void addMotionReaders(QHash<QString, Property> &readers)
{
    using S = ComputedStyle;
    readers.insert(u"translate"_s, singleTransformReader<&S::translate>(u"translate"_s, u' '));
    readers.insert(u"rotate"_s, singleTransformReader<&S::rotate>(u"rotate"_s, u' '));
    readers.insert(u"scale"_s, singleTransformReader<&S::scale>(u"scale"_s, u' '));
    readers.insert(u"transform"_s, property<&S::transform>(readTransformList));
    readers.insert(u"transform-origin"_s, property<&S::transformOrigin>(readTransformOrigin));

    const auto readProperty = [](const QString &text, Transition &transition) {
        transition.property = text;
        return true;
    };
    readers.insert(u"transition-property"_s, listReader<&S::transitions>(readProperty, true));
    readers.insert(u"transition-duration"_s,
                   listReader<&S::transitions>(readEntryDuration<&Transition::duration, Transition>, false));
    readers.insert(u"transition-delay"_s,
                   listReader<&S::transitions>(readEntryTime<&Transition::delay, Transition>, false));
    readers.insert(u"transition-timing-function"_s, listReader<&S::transitions>(readEntryTiming<Transition>, false));

    const auto readName = [](const QString &text, Animation &animation) {
        animation.name = text;
        return true;
    };
    const auto readPlayState = [](const QString &text, Animation &animation) {
        animation.isPaused = text == u"paused";
        return animation.isPaused || text == u"running";
    };
    readers.insert(u"animation-name"_s, listReader<&S::animations>(readName, true));
    readers.insert(u"animation-duration"_s,
                   listReader<&S::animations>(readEntryDuration<&Animation::duration, Animation>, false));
    readers.insert(u"animation-delay"_s,
                   listReader<&S::animations>(readEntryTime<&Animation::delay, Animation>, false));
    readers.insert(u"animation-timing-function"_s, listReader<&S::animations>(readEntryTiming<Animation>, false));
    readers.insert(u"animation-iteration-count"_s, listReader<&S::animations>(readIterations, false));
    readers.insert(u"animation-direction"_s, listReader<&S::animations>(readAnimationDirection, false));
    readers.insert(u"animation-fill-mode"_s, listReader<&S::animations>(readFillMode, false));
    readers.insert(u"animation-play-state"_s, listReader<&S::animations>(readPlayState, false));
}

const QHash<QString, Property> &allReaders()
{
    static const QHash<QString, Property> readers = [] {
        QHash<QString, Property> result;
        addTextReaders(result);
        addArrangementReaders(result);
        addSizeReaders(result);
        addPaintReaders(result);
        addLineReaders(result);
        addPointerReaders(result);
        addMotionReaders(result);
        return result;
    }();
    return readers;
}

// These set what others depend on: em lengths, currentcolor, and how many transitions and animations there are.
const QStringList &firstProperties()
{
    static const QStringList names{
        u"font-size"_s,           u"font-family"_s,    u"font-weight"_s,       u"font-style"_s,    u"color"_s,
        u"transition-property"_s, u"animation-name"_s, u"grid-column-start"_s, u"grid-row-start"_s};
    return names;
}

// The ones that pass on to the elements inside without being asked to.
bool isInherited(const QString &name)
{
    static const QSet<QString> names{u"color"_s,
                                     u"font-family"_s,
                                     u"font-size"_s,
                                     u"font-weight"_s,
                                     u"font-style"_s,
                                     u"letter-spacing"_s,
                                     u"line-height"_s,
                                     u"text-align"_s,
                                     u"text-decoration-line"_s,
                                     u"text-decoration-style"_s,
                                     u"text-decoration-color"_s,
                                     u"text-decoration-thickness"_s,
                                     u"text-underline-offset"_s,
                                     u"-webkit-text-stroke-width"_s,
                                     u"-webkit-text-stroke-color"_s,
                                     u"-webkit-text-fill-color"_s,
                                     u"text-indent"_s,
                                     u"text-wrap"_s,
                                     u"word-spacing"_s,
                                     u"image-rendering"_s,
                                     u"white-space"_s,
                                     u"visibility"_s,
                                     u"overflow-wrap"_s,
                                     u"word-break"_s,
                                     u"text-transform"_s,
                                     u"text-shadow"_s,
                                     u"caret-color"_s,
                                     u"cursor"_s,
                                     u"pointer-events"_s};
    return names.contains(name);
}

ComputedStyle initialStyle(const Units &units)
{
    ComputedStyle style;
    style.font.setPixelSize(qRound(units.rootFontSize));
    style.font.setHintingPreference(QFont::PreferNoHinting);
    return style;
}

} // namespace

// Innermost first.
QString withVariables(QString value, const QHash<QString, QString> &variables)
{
    constexpr QStringView use = u"var(";
    // A variable can name another one; more replacements than this only happen when they go in a circle.
    qsizetype replacementsLeft = variables.size() + value.size();
    for (auto start = value.lastIndexOf(use); start >= 0; start = value.lastIndexOf(use)) {
        const auto nameStart = start + use.size();
        const auto end = closingBracket(value, nameStart);
        if (end < 0 || replacementsLeft == 0) {
            return {};
        }
        const QString inside = value.sliced(nameStart, end - nameStart);
        const auto comma = inside.indexOf(u',');
        const QString name = (comma < 0 ? inside : inside.first(comma)).trimmed();
        const QString fallback = comma < 0 ? QString() : inside.sliced(comma + 1).trimmed();
        value.replace(start, end + 1 - start, variables.value(name, fallback));
        --replacementsLeft;
    }
    return value;
}

namespace {

// Which colour counts is known before anything else, so light-dark() is replaced like a variable.
QString withScheme(QString value, bool isDark)
{
    constexpr QStringView use = u"light-dark(";
    for (auto start = value.lastIndexOf(use); start >= 0; start = value.lastIndexOf(use)) {
        const auto inside = start + use.size();
        const auto end = closingBracket(value, inside);
        const QStringList colors = end < 0 ? QStringList() : splitValue(value.sliced(inside, end - inside), u',');
        if (colors.size() != 2) {
            return {};
        }
        value.replace(start, end + 1 - start, colors.at(isDark ? 1 : 0).trimmed());
    }
    return value;
}

bool usesViewport(QStringView text)
{
    return text.contains(u"vw") || text.contains(u"vh") || text.contains(u"vmin") || text.contains(u"vmax");
}

template<auto... Path> AnimatableProperty animatable(const QString &name, bool changesLayout)
{
    return {.name = name,
            .changesLayout = changesLayout,
            .isEqual
            = [](const ComputedStyle &a, const ComputedStyle &b) { return member<Path...>(a) == member<Path...>(b); },
            .mix =
                [](const ComputedStyle &from, const ComputedStyle &to, double progress, ComputedStyle &result) {
                    auto &target = member<Path...>(result);
                    using Value = std::remove_reference_t<decltype(target)>;
                    const auto mixed = between(member<Path...>(from), member<Path...>(to), progress);
                    target = static_cast<Value>(mixed);
                }};
}

void mixFontSize(const ComputedStyle &from, const ComputedStyle &to, double progress, ComputedStyle &result)
{
    result.font.setPixelSize(qRound(between(from.font.pixelSize(), to.font.pixelSize(), progress)));
}

bool hasEqualFontSize(const ComputedStyle &a, const ComputedStyle &b)
{
    return a.font.pixelSize() == b.font.pixelSize();
}

} // namespace

bool isWideKeyword(QStringView value)
{
    return value == u"inherit" || value == u"initial" || value == u"unset" || value == u"revert";
}

ComputedStyle computeStyle(const Declarations &declarations, const ComputedStyle &parent, const Units &units,
                           QStringList &problems)
{
    ComputedStyle style;
    style.variables = parent.variables;
    style.faces = parent.faces;
    style.font = parent.writtenFont.value_or(parent.font);
    style.color = parent.color;
    style.caretColor = parent.caretColor;
    style.lineHeight = parent.lineHeight;
    style.textAlignment = parent.textAlignment;
    style.wrapsText = parent.wrapsText;
    style.spaces = parent.spaces;
    style.breaksLongWords = parent.breaksLongWords;
    style.wordBreak = parent.wordBreak;
    style.textShadows = parent.textShadows;
    style.textIndent = parent.textIndent;
    style.balancesLines = parent.balancesLines;
    style.decoration = parent.decoration;
    style.stroke = parent.stroke;
    style.fillColor = parent.fillColor;
    style.smoothsPictures = parent.smoothsPictures;
    style.cursor = parent.cursor;
    style.takesPointer = parent.takesPointer;
    style.selectsText = parent.selectsText;
    style.isVisible = parent.isVisible;
    for (const auto &[name, text] : declarations.asKeyValueRange()) {
        if (!name.startsWith(u"--")) {
            continue;
        }
        // A variable is inherited, so of the keywords only "initial" changes what is already there.
        if (text == u"initial") {
            style.variables.remove(name);
        } else if (!isWideKeyword(text)) {
            style.variables.insert(name, text);
        }
    }

    Units ownUnits = units;
    ownUnits.fontSize = parent.font.pixelSize();
    ownUnits.font = &style.font;
    const auto read = [&declarations, &parent, &problems, &style, &ownUnits](const QString &name) {
        QString text = withVariables(declarations.value(name), style.variables);
        style.dependsOnViewport = style.dependsOnViewport || usesViewport(text);
        if (text.contains(u"light-dark(")) {
            style.dependsOnViewport = true;
            text = withScheme(text, ownUnits.isDark);
        }
        const auto reader = allReaders().constFind(name);
        if (reader != allReaders().cend() && isWideKeyword(text)) {
            // Where "revert" is still here, no rule of our own says anything, which makes it "unset".
            const bool isFromParent = text == u"inherit" || (text != u"initial" && isInherited(name));
            reader->copy(isFromParent ? parent : initialStyle(ownUnits), style);
            style.takesFromParent = style.takesFromParent || (isFromParent && !isInherited(name));
            style.dependsOnViewport = style.dependsOnViewport || (isFromParent && parent.dependsOnViewport);
        } else if (reader == allReaders().cend() || !reader->read(text, ownUnits, style)) {
            problems.append(u"%1: %2"_s.arg(name, text));
        }
    };
    for (const QString &name : firstProperties()) {
        if (declarations.contains(name)) {
            read(name);
        }
        ownUnits.fontSize = style.font.pixelSize();
    }
    // ch and ex are measured with the letters that are drawn.
    const QFont measured = style.faces ? withFaces(style.font, *style.faces) : style.font;
    ownUnits.font = &measured;
    for (const auto &[name, text] : declarations.asKeyValueRange()) {
        if (!name.startsWith(u"--") && !firstProperties().contains(name)) {
            read(name);
        }
    }
    if (!declarations.contains(u"outline-color"_s)) {
        style.outlineColor = style.color;
    }
    const auto removeWidthWithoutLine
        = [](LineStyle line, double &width) { width = line == LineStyle::None ? 0 : width; };
    removeWidthWithoutLine(style.borderStyle.top, style.borderWidth.top);
    removeWidthWithoutLine(style.borderStyle.right, style.borderWidth.right);
    removeWidthWithoutLine(style.borderStyle.bottom, style.borderWidth.bottom);
    removeWidthWithoutLine(style.borderStyle.left, style.borderWidth.left);
    removeWidthWithoutLine(style.outlineStyle, style.outlineWidth);
    // One that is cut off or scrolls in one direction does not show more in the other.
    if (style.overflowX == Overflow::Visible && style.overflowY != Overflow::Visible) {
        style.overflowX = Overflow::Scroll;
    } else if (style.overflowY == Overflow::Visible && style.overflowX != Overflow::Visible) {
        style.overflowY = Overflow::Scroll;
    }
    const LineDecoration &lines = style.decoration;
    style.font.setUnderline(lines.isUnderlined && lines.isPlain());
    style.font.setOverline(lines.isOverlined && lines.isPlain());
    style.font.setStrikeOut(lines.isStruckOut && lines.isPlain());
    if (style.faces) {
        const QFont written = style.font;
        style.font = withFaces(written, *style.faces);
        if (style.font != written) {
            style.writtenFont = written;
        }
    }
    return style;
}

bool isKnownProperty(const QString &name)
{
    return name.startsWith(u"--") || allReaders().contains(name);
}

bool isReadable(const QString &property, const QString &value)
{
    if (property.startsWith(u"--") || value.contains(u"var(") || (isWideKeyword(value) && isKnownProperty(property))) {
        return true;
    }
    // Any sizes will do, as long as no unit is zero.
    constexpr QSizeF someWindow(1000, 1000);
    Units units;
    units.viewport = someWindow;
    units.fontSize = 1;
    units.rootFontSize = 1;
    if (value.contains(u"light-dark(")) {
        const QString light = withScheme(value, false);
        const QString dark = withScheme(value, true);
        return !light.isEmpty() && !dark.isEmpty() && isReadable(property, light) && isReadable(property, dark);
    }
    ComputedStyle style;
    // The values of transitions and animations belong to entries that other properties make.
    const qsizetype entries = splitValue(value, u',').size();
    style.transitions.resize(entries);
    style.animations.resize(entries);
    const auto reader = allReaders().constFind(property);
    return reader != allReaders().cend() && reader->read(value, units, style);
}

const QList<AnimatableProperty> &animatableProperties()
{
    using S = ComputedStyle;
    using L = Sides<Length>;
    using W = Sides<double>;
    using C = Sides<QColor>;
    using R = Corners<CornerRadius>;
    static const QList<AnimatableProperty> properties{
        animatable<&S::color>(u"color"_s, false),
        animatable<&S::background>(u"background-color"_s, false),
        animatable<&S::borderColor, &C::top>(u"border-top-color"_s, false),
        animatable<&S::borderColor, &C::right>(u"border-right-color"_s, false),
        animatable<&S::borderColor, &C::bottom>(u"border-bottom-color"_s, false),
        animatable<&S::borderColor, &C::left>(u"border-left-color"_s, false),
        animatable<&S::radius, &R::topLeft>(u"border-top-left-radius"_s, false),
        animatable<&S::radius, &R::topRight>(u"border-top-right-radius"_s, false),
        animatable<&S::radius, &R::bottomRight>(u"border-bottom-right-radius"_s, false),
        animatable<&S::radius, &R::bottomLeft>(u"border-bottom-left-radius"_s, false),
        animatable<&S::shadows>(u"box-shadow"_s, false),
        animatable<&S::backgroundLayers, &BackgroundLists::positions>(u"background-position"_s, false),
        animatable<&S::backgroundLayers, &BackgroundLists::sizes>(u"background-size"_s, false),
        animatable<&S::textShadows>(u"text-shadow"_s, false),
        animatable<&S::opacity>(u"opacity"_s, false),
        animatable<&S::outlineWidth>(u"outline-width"_s, false),
        animatable<&S::outlineOffset>(u"outline-offset"_s, false),
        animatable<&S::outlineColor>(u"outline-color"_s, false),
        animatable<&S::filter>(u"filter"_s, false),
        animatable<&S::backdropFilter>(u"backdrop-filter"_s, false),
        animatable<&S::clipPath>(u"clip-path"_s, false),
        animatable<&S::translate>(u"translate"_s, false),
        animatable<&S::rotate>(u"rotate"_s, false),
        animatable<&S::scale>(u"scale"_s, false),
        animatable<&S::transform>(u"transform"_s, false),
        animatable<&S::transformOrigin>(u"transform-origin"_s, false),
        animatable<&S::width>(u"width"_s, true),
        animatable<&S::height>(u"height"_s, true),
        animatable<&S::minimumWidth>(u"min-width"_s, true),
        animatable<&S::minimumHeight>(u"min-height"_s, true),
        animatable<&S::maximumWidth>(u"max-width"_s, true),
        animatable<&S::maximumHeight>(u"max-height"_s, true),
        animatable<&S::inset, &L::top>(u"top"_s, true),
        animatable<&S::inset, &L::right>(u"right"_s, true),
        animatable<&S::inset, &L::bottom>(u"bottom"_s, true),
        animatable<&S::inset, &L::left>(u"left"_s, true),
        animatable<&S::margin, &L::top>(u"margin-top"_s, true),
        animatable<&S::margin, &L::right>(u"margin-right"_s, true),
        animatable<&S::margin, &L::bottom>(u"margin-bottom"_s, true),
        animatable<&S::margin, &L::left>(u"margin-left"_s, true),
        animatable<&S::padding, &L::top>(u"padding-top"_s, true),
        animatable<&S::padding, &L::right>(u"padding-right"_s, true),
        animatable<&S::padding, &L::bottom>(u"padding-bottom"_s, true),
        animatable<&S::padding, &L::left>(u"padding-left"_s, true),
        animatable<&S::borderWidth, &W::top>(u"border-top-width"_s, true),
        animatable<&S::borderWidth, &W::right>(u"border-right-width"_s, true),
        animatable<&S::borderWidth, &W::bottom>(u"border-bottom-width"_s, true),
        animatable<&S::borderWidth, &W::left>(u"border-left-width"_s, true),
        animatable<&S::rowGap>(u"row-gap"_s, true),
        animatable<&S::columnGap>(u"column-gap"_s, true),
        animatable<&S::grow>(u"flex-grow"_s, true),
        animatable<&S::shrink>(u"flex-shrink"_s, true),
        animatable<&S::basis>(u"flex-basis"_s, true),
        animatable<&S::lineHeight>(u"line-height"_s, true),
        AnimatableProperty{
            .name = u"font-size"_s, .changesLayout = true, .isEqual = hasEqualFontSize, .mix = mixFontSize},
    };
    return properties;
}

namespace {

// Whether the same text would stand in the same lines, apart from what ends it early.
bool haveSameLines(const ComputedStyle &a, const ComputedStyle &b)
{
    return a.font == b.font && a.lineHeight == b.lineHeight && a.textAlignment == b.textAlignment
        && a.wrapsText == b.wrapsText && a.spaces == b.spaces && a.breaksLongWords == b.breaksLongWords
        && a.wordBreak == b.wordBreak && a.textIndent == b.textIndent && a.balancesLines == b.balancesLines;
}

} // namespace

SelectionColors selectionColorsOf(const ComputedStyle &style)
{
    const QPalette palette = QGuiApplication::palette();
    const auto background = readColor(style.variables.value(u"--selection-bg"_s));
    const auto letters = readColor(style.variables.value(u"--selection-color"_s));
    return {.background = background.value_or(palette.color(QPalette::Highlight)),
            .letters = letters.value_or(background ? style.color : palette.color(QPalette::HighlightedText))};
}

bool haveSameLetters(const ComputedStyle &a, const ComputedStyle &b)
{
    return haveSameLines(a, b) && a.endsInDots == b.endsInDots && a.mostLines == b.mostLines && a.content == b.content;
}

bool passOnTheSame(const ComputedStyle &a, const ComputedStyle &b)
{
    return haveSameLines(a, b) && a.writtenFont == b.writtenFont && a.color == b.color && a.caretColor == b.caretColor
        && a.textShadows == b.textShadows && a.decoration == b.decoration && a.stroke == b.stroke
        && a.fillColor == b.fillColor && a.smoothsPictures == b.smoothsPictures && a.cursor == b.cursor
        && a.takesPointer == b.takesPointer && a.selectsText == b.selectsText && a.isVisible == b.isVisible
        && a.variables == b.variables;
}

bool haveSameLayout(const ComputedStyle &a, const ComputedStyle &b)
{
    const bool sameSizes = std::ranges::all_of(animatableProperties(), [&a, &b](const AnimatableProperty &property) {
        return !property.changesLayout || property.isEqual(a, b);
    });
    return sameSizes && haveSameLines(a, b) && a.writtenFont == b.writtenFont && a.display == b.display
        && a.standsInLine == b.standsInLine && a.containerType == b.containerType && a.verticalAlign == b.verticalAlign
        && a.direction == b.direction && a.wraps == b.wraps && a.justifyContent == b.justifyContent
        && a.alignItems == b.alignItems && a.alignSelf == b.alignSelf && a.order == b.order && a.columns == b.columns
        && a.rows == b.rows && a.column == b.column && a.row == b.row && a.position == b.position
        && a.sizesIncludeEdges == b.sizesIncludeEdges && a.aspectRatio == b.aspectRatio && a.endsInDots == b.endsInDots
        && a.mostLines == b.mostLines && a.alignContent == b.alignContent && a.justifyItems == b.justifyItems
        && a.justifySelf == b.justifySelf && a.wrapsReverse == b.wrapsReverse
        && a.gridFlowsByColumn == b.gridFlowsByColumn && a.gridFillsHoles == b.gridFillsHoles
        && a.autoColumns == b.autoColumns && a.autoRows == b.autoRows && a.areas == b.areas && a.content == b.content
        && a.overflowX == b.overflowX && a.overflowY == b.overflowY;
}

} // namespace ao::ui
