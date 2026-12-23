#include "ui/stylesheet.h"

#include <QRegularExpression>

#include <algorithm>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr qsizetype fourthValue = 3;
// Blocks inside blocks are read by a call inside the call before it, and the stack has an end.
constexpr int deepestBlock = 32;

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
    const QStringList values = forFourSides(value);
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

void addDeclaration(Declarations &declarations, const QString &property, const QString &value)
{
    if (isWideKeyword(value)) {
        // Any value shows which longhands a shorthand stands for; each of them then gets the keyword.
        Declarations longhands;
        addDeclaration(longhands, property, u"0s"_s);
        for (auto longhand = longhands.keyBegin(); longhand != longhands.keyEnd(); ++longhand) {
            declarations.insert(*longhand, value);
        }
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
        declarations.insert(u"mask-image"_s, value);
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

// Whose look has to follow the states of an element.
enum class Depending {
    ItOrOthers,
    OthersOnly,
};

// The last part of a selector is about the element that is styled, also in a list inside that part. In such a list it
// only counts for an element that fits the part around the list: ".star:not(:hover)" is about stars alone.
bool dependsOnStatesOf(const Element &element, const Selector &selector, Depending depending, bool isStyled = true,
                       bool fitsAround = true)
{
    for (const SelectorPart &part : selector.parts) {
        if (!part.dependsOnStates) {
            continue;
        }
        const bool isLast = &part == &selector.parts.constLast();
        const bool isAboutItself = isStyled && isLast;
        const bool fits = (!isLast || fitsAround) && matchesPart(part, element, Compare::AllButStates);
        const bool counts = !isAboutItself || depending == Depending::ItOrOthers;
        if (counts && part.states != States() && fits) {
            return true;
        }
        for (const NestedSelectors &nested : part.nested) {
            const bool isAny = std::ranges::any_of(*nested.selectors, [&](const Selector &inner) {
                return dependsOnStatesOf(element, inner, depending, isAboutItself, fits);
            });
            if (isAny) {
                return true;
            }
        }
    }
    return false;
}

bool looksAtSiblings(const Selector &selector)
{
    return std::ranges::any_of(selector.parts, [](const SelectorPart &part) {
        return part.combinator == Combinator::NextSibling || part.combinator == Combinator::LaterSibling
            || std::ranges::any_of(part.nested, [](const NestedSelectors &nested) {
                   return std::ranges::any_of(*nested.selectors, looksAtSiblings);
               });
    });
}

using MediaCondition = std::shared_ptr<const MediaQuery>;

// The condition of a block inside another one needs both.
MediaCondition narrowed(const MediaCondition &outer, MediaQuery inner)
{
    if (outer) {
        inner = {.kind = MediaQuery::Kind::All, .comparison = {}, .value = 0, .parts = {*outer, std::move(inner)}};
    }
    return std::make_shared<const MediaQuery>(std::move(inner));
}

// Whether "property: value" or "selector(...)" is something we can do.
bool isSupported(const QString &question)
{
    if (question.startsWith(u"selector(")) {
        constexpr qsizetype nameLength = 9;
        return parseSelectors(question.sliced(nameLength).chopped(1), true).has_value();
    }
    const auto block = parseDeclarations(question);
    if (!block) {
        return false;
    }
    bool isAny = false;
    for (const Declarations *map : {&block->normal, &block->important}) {
        for (const auto &[property, value] : map->asKeyValueRange()) {
            if (!isKnownProperty(property) || !isReadable(property, value)) {
                return false;
            }
            isAny = true;
        }
    }
    return isAny;
}

} // namespace

class StyleSheetParser
{
public:
    StyleSheetParser(QString file, QString source) : m_file(std::move(file)), m_source(std::move(source))
    {
        blankOutComments();
    }

    std::expected<StyleSheet, LoadError> parse()
    {
        if (const auto open = m_source.indexOf(u"/*"); open >= 0) {
            m_position = open;
            m_error = u"the comment never ends"_s;
        }
        if (!m_error.isEmpty() || !readRules(nullptr, 0)) {
            const auto line = 1 + static_cast<int>(QStringView(m_source).first(m_position).count(u'\n'));
            return std::unexpected(LoadError{.file = m_file, .line = line, .message = m_error});
        }
        return m_sheet;
    }

private:
    void blankOutComments()
    {
        static const QRegularExpression comment(u"/\\*.*?\\*/"_s, QRegularExpression::DotMatchesEverythingOption);
        const auto matchs = comment.globalMatch(QString(m_source));
        for (const QRegularExpressionMatch &match : matchs) {
            const auto newlines = match.captured().count(u'\n');
            const QString blank(match.capturedLength() - newlines, u' ');
            m_source.replace(match.capturedStart(), match.capturedLength(), blank + QString(newlines, u'\n'));
        }
    }

    bool fail(const QString &message)
    {
        m_error = message;
        return false;
    }

    // The text was put together from the source, so it may not be found there; then the start has to do.
    bool failAt(const QString &text, qsizetype start, const QString &message)
    {
        m_position = std::max(start, m_source.indexOf(text, start));
        return fail(message);
    }

    bool atEndOfBlock()
    {
        while (m_position < m_source.size() && m_source.at(m_position).isSpace()) {
            ++m_position;
        }
        return m_position == m_source.size() || m_source.at(m_position) == u'}';
    }

    bool readUntil(QChar end, QString &text)
    {
        const auto found = m_source.indexOf(end, m_position);
        if (found < 0) {
            return fail(u"missing %1"_s.arg(end));
        }
        text = m_source.sliced(m_position, found - m_position).simplified();
        m_position = found + 1;
        return true;
    }

    // Where the declaration or the start of a block ends: at ";", "{" or "}" outside quotes and brackets.
    [[nodiscard]] qsizetype findEnd() const
    {
        int depth = 0;
        QChar quote;
        for (qsizetype i = m_position; i < m_source.size(); ++i) {
            const QChar c = m_source.at(i);
            if (!quote.isNull()) {
                quote = c == quote ? QChar() : quote;
            } else if (c == u'"' || c == u'\'') {
                quote = c;
            } else if (c == u'(') {
                ++depth;
            } else if (c == u')') {
                --depth;
            } else if (c == u'{' || c == u'}' || (c == u';' && depth <= 0)) {
                return i;
            }
        }
        return m_source.size();
    }

    // Rules and at-rules, to the end of the file or of the block around them.
    bool readRules(const MediaCondition &media, int depth)
    {
        while (!atEndOfBlock()) {
            QString start;
            if (!readUntil(u'{', start)) {
                return false;
            }
            if (start.startsWith(u"@media") || start.startsWith(u"@supports")) {
                if (!readConditional(start, media, nullptr, {}, depth + 1)) {
                    return false;
                }
            } else if (start.startsWith(u"@keyframes") && !media) {
                if (!readKeyframes(start.section(u' ', 1))) {
                    return false;
                }
            } else if (start == u"@font-face" && !media) {
                if (!readFontFace()) {
                    return false;
                }
            } else if (start.startsWith(u'@')) {
                return fail(u"%1 is not supported%2"_s.arg(start, depth > 0 ? u" inside @media"_s : QString()));
            } else if (!readRule(start, media, nullptr, depth + 1)) {
                return false;
            }
        }
        if (depth > 0) {
            QString rest;
            return readUntil(u'}', rest);
        }
        return m_position == m_source.size() || fail(u"} closes nothing"_s);
    }

    // @media or @supports. At the top, its block holds rules; inside a rule, it holds what a rule holds.
    bool readConditional(const QString &start, const MediaCondition &outer, const ParentSelectors &parent,
                         const std::vector<Selector> &selectors, int depth)
    {
        if (depth > deepestBlock) {
            return fail(u"blocks are nested more than %1 deep"_s.arg(deepestBlock));
        }
        MediaCondition media = outer;
        if (start.startsWith(u"@media")) {
            auto query = readMediaQuery(start.section(u' ', 1));
            if (!query) {
                return fail(u"%1 is not supported"_s.arg(start));
            }
            media = narrowed(outer, std::move(*query));
        } else {
            const auto isTrue = readSupports(start.section(u' ', 1), isSupported);
            if (!isTrue) {
                return fail(u"%1 cannot be read"_s.arg(start));
            }
            if (!*isTrue) {
                return skipBlock();
            }
        }
        return selectors.empty() ? readRules(media, depth) : readStyles(selectors, parent, media, depth + 1);
    }

    // What an untrue @supports holds is not read, as it is there for what we cannot do.
    bool skipBlock()
    {
        int depth = 1;
        while (depth > 0) {
            const auto end = findEnd();
            if (end == m_source.size()) {
                return fail(u"missing }"_s);
            }
            const QChar c = m_source.at(end);
            depth += c == u'{' ? 1 : c == u'}' ? -1 : 0;
            m_position = end + 1;
        }
        return true;
    }

    bool readRule(const QString &start, const MediaCondition &media, const ParentSelectors &parent, int depth)
    {
        if (depth > deepestBlock) {
            return fail(u"blocks are nested more than %1 deep"_s.arg(deepestBlock));
        }
        const auto selectors = parseSelectors(start, true, parent);
        if (!selectors) {
            return fail(selectors.error());
        }
        return readStyles(*selectors, parent, media, depth);
    }

    // What is inside the block of a rule: declarations, and nested rules in between.
    bool readStyles(const std::vector<Selector> &selectors, const ParentSelectors &parent, const MediaCondition &media,
                    int depth)
    {
        // & cannot stand for a generated box.
        auto elements = std::make_shared<std::vector<Selector>>();
        std::ranges::copy_if(selectors, std::back_inserter(*elements),
                             [](const Selector &selector) { return selector.generatedBox.isEmpty(); });
        const ParentSelectors own = std::move(elements);

        QString declarations;
        const qsizetype bodyStart = m_position;
        qsizetype declarationsStart = m_position;
        bool hasNested = false;
        while (!atEndOfBlock()) {
            const auto end = findEnd();
            const QString text = m_source.sliced(m_position, end - m_position).simplified();
            const bool isBlock = end < m_source.size() && m_source.at(end) == u'{';
            if (!isBlock) {
                declarations += text + u';';
                m_position = end < m_source.size() && m_source.at(end) == u';' ? end + 1 : end;
                continue;
            }
            if (!addRules(selectors, media, declarations, declarationsStart)) {
                return false;
            }
            declarations.clear();
            hasNested = true;
            m_position = end + 1;
            const bool isConditional = text.startsWith(u"@media") || text.startsWith(u"@supports");
            const bool read = isConditional ? readConditional(text, media, parent, selectors, depth)
                : text.startsWith(u'@')     ? fail(u"%1 is not supported inside a rule"_s.arg(text))
                                            : readRule(text, media, own, depth + 1);
            if (!read) {
                return false;
            }
            declarationsStart = m_position;
        }
        if (m_position == m_source.size()) {
            m_position = bodyStart;
            return fail(u"missing }"_s);
        }
        const bool isLeftEmpty = hasNested && declarations.isEmpty();
        if (!isLeftEmpty && !addRules(selectors, media, declarations, declarationsStart)) {
            return false;
        }
        ++m_position;
        return true;
    }

    bool addRules(const std::vector<Selector> &selectors, const MediaCondition &media, const QString &source,
                  qsizetype start)
    {
        Rule rule;
        rule.media = media;
        if (!readDeclarations(source, start, rule.declarations)) {
            return false;
        }
        for (const Selector &selector : selectors) {
            rule.selector = selector;
            m_sheet.m_rules.append(rule);
        }
        return true;
    }

    // "from", "to" or a percentage, as a share of the whole.
    static std::optional<double> readStep(const QString &text)
    {
        static const QRegularExpression percentage(u"^([0-9]*\\.?[0-9]+)%$"_s);
        constexpr double whole = 100;
        if (text == u"from" || text == u"to") {
            return text == u"to" ? 1 : 0;
        }
        const QRegularExpressionMatch match = percentage.match(text);
        const double percent = match.captured(1).toDouble();
        return match.hasMatch() && percent <= whole ? std::optional(percent / whole) : std::nullopt;
    }

    bool readKeyframes(const QString &name)
    {
        QList<Keyframe> frames;
        while (!atEndOfBlock()) {
            QString steps;
            QString block;
            if (!readUntil(u'{', steps)) {
                return false;
            }
            const auto start = m_position;
            DeclarationBlock declarations;
            if (!readUntil(u'}', block) || !readDeclarations(block, start, declarations)) {
                return false;
            }
            const auto stepNames = splitValue(steps, u',');
            for (const QString &step : stepNames) {
                const auto position = readStep(step);
                if (!position) {
                    return fail(u"the keyframe %1 cannot be read"_s.arg(step));
                }
                // !important has no meaning in a keyframe; browsers leave such a declaration out.
                frames.append({.position = *position, .declarations = declarations.normal});
            }
        }
        std::ranges::stable_sort(frames, {}, &Keyframe::position);
        m_sheet.m_keyframes.insert(name, frames);
        QString rest;
        return readUntil(u'}', rest);
    }

    bool readFontFace()
    {
        static const QStringList known{u"font-family"_s, u"src"_s, u"font-weight"_s, u"font-style"_s,
                                       u"font-display"_s};
        const auto start = m_position;
        const int line = 1 + static_cast<int>(QStringView(m_source).first(start).count(u'\n'));
        QString block;
        if (!readUntil(u'}', block)) {
            return false;
        }
        const auto parsed = parseDeclarations(block);
        if (!parsed) {
            return failAt(parsed.error(), start, u"%1 is not a property with a value"_s.arg(parsed.error()));
        }
        Declarations descriptors = parsed->normal;
        descriptors.insert(parsed->important);
        for (const auto &[property, value] : std::as_const(descriptors).asKeyValueRange()) {
            if (!known.contains(property)) {
                return failAt(property, start, u"%1 is not supported in @font-face"_s.arg(property));
            }
        }
        m_sheet.m_fontFaces.append({.descriptors = descriptors, .line = line});
        return true;
    }

    bool readDeclarations(const QString &source, qsizetype start, DeclarationBlock &declarations)
    {
        const auto parsed = parseDeclarations(source);
        if (!parsed) {
            return failAt(parsed.error(), start, u"%1 is not a property with a value"_s.arg(parsed.error()));
        }
        declarations = *parsed;
        for (const Declarations *map : {&declarations.normal, &declarations.important}) {
            for (const auto &[property, value] : map->asKeyValueRange()) {
                if (!isKnownProperty(property)) {
                    return failAt(property, start, u"%1 is not supported"_s.arg(property));
                }
                if (!isReadable(property, value)) {
                    return failAt(value, start, u"%1 cannot be %2"_s.arg(property, value));
                }
            }
        }
        return true;
    }

    StyleSheet m_sheet;
    QString m_file;
    QString m_source;
    qsizetype m_position = 0;
    QString m_error;
};

std::expected<DeclarationBlock, QString> parseDeclarations(const QString &source)
{
    static const QRegularExpression mark(u"\\s*!\\s*important$"_s, QRegularExpression::CaseInsensitiveOption);
    DeclarationBlock block;
    const QStringList list = splitValue(source, u';');
    for (const QString &text : list) {
        if (text.isEmpty()) {
            continue;
        }
        const auto colon = text.indexOf(u':');
        const QString property = text.first(std::max<qsizetype>(colon, 0)).trimmed();
        QString value = text.sliced(colon + 1).trimmed();
        const QRegularExpressionMatch important = mark.match(value);
        if (important.hasMatch()) {
            value.truncate(important.capturedStart());
        }
        if (property.isEmpty() || value.isEmpty()) {
            return std::unexpected(text);
        }
        addDeclaration(important.hasMatch() ? block.important : block.normal, property, value);
    }
    return block;
}

std::expected<void, LoadError> StyleSheet::add(const QString &file, const QString &source)
{
    return StyleSheetParser(file, source).parse().transform([this](const StyleSheet &sheet) {
        m_rules += sheet.m_rules;
        indexRules();
        m_keyframes.insert(sheet.m_keyframes);
        m_fontFaces += sheet.m_fontFaces;
    });
}

void StyleSheet::useAsBase()
{
    for (Rule &rule : m_rules) {
        rule.isBase = true;
    }
}

void StyleSheet::sortBySpecificity()
{
    std::ranges::stable_sort(m_rules, {},
                             [](const Rule &rule) { return std::pair(!rule.isBase, rule.selector.specificity); });
    indexRules();
}

void StyleSheet::indexRules()
{
    m_index.clear();
    m_stateRules.clear();
    m_siblingRules.clear();
    for (qsizetype i = 0; i < m_rules.size(); ++i) {
        const Selector &selector = m_rules.at(i).selector;
        const SelectorPart &last = selector.parts.constLast();
        RuleIndex &index = m_index[selector.generatedBox];
        if (!last.id.isEmpty()) {
            index.byId[last.id].append(i);
        } else if (!last.classes.isEmpty()) {
            index.byClass[last.classes.constFirst()].append(i);
        } else if (!last.tag.isEmpty()) {
            index.byTag[last.tag].append(i);
        } else {
            index.others.append(i);
        }
        if (std::ranges::any_of(selector.parts, &SelectorPart::dependsOnStates)) {
            m_stateRules.append(i);
        }
        if (looksAtSiblings(selector)) {
            m_siblingRules.append(i);
        }
    }
}

QList<qsizetype> StyleSheet::possibleRules(const Element &element, QStringView generatedBox) const
{
    const auto index = m_index.constFind(generatedBox.toString());
    if (index == m_index.constEnd()) {
        return {};
    }
    QList<qsizetype> rules = index->others;
    rules += index->byTag.value(element.tag);
    if (!element.id.isEmpty()) {
        rules += index->byId.value(element.id);
    }
    for (const QString &name : element.classes) {
        rules += index->byClass.value(name);
    }
    std::ranges::sort(rules);
    // A class can be there twice.
    rules.erase(std::ranges::unique(rules).begin(), rules.end());
    return rules;
}

QList<qsizetype> StyleSheet::matchingRules(const Element &element, const MediaEnvironment &environment,
                                           QStringView generatedBox, States generatedStates) const
{
    QList<qsizetype> matching = possibleRules(element, generatedBox);
    matching.removeIf([this, &element, &environment, generatedStates](qsizetype place) {
        const Rule &rule = m_rules.at(place);
        return (rule.media && !rule.media->matches(environment))
            || (rule.selector.generatedStates & ~generatedStates) != States()
            || !matchesSelector(rule.selector, element, Compare::Everything);
    });
    return matching;
}

Declarations StyleSheet::declarationsOf(const QList<qsizetype> &rules, const DeclarationBlock &own) const
{
    Declarations result;
    for (const qsizetype rule : rules) {
        result.insert(m_rules.at(rule).declarations.normal);
    }
    result.insert(own.normal);
    for (const qsizetype rule : rules) {
        result.insert(m_rules.at(rule).declarations.important);
    }
    result.insert(own.important);
    takeBack(result, rules);
    return result;
}

// "revert" gives a property the value that our own rules say, as if the theme had not mentioned it.
void StyleSheet::takeBack(Declarations &declarations, const QList<qsizetype> &rules) const
{
    for (auto entry = declarations.begin(); entry != declarations.end();) {
        if (entry.value() != u"revert") {
            ++entry;
            continue;
        }
        QString ownValue = u"revert"_s;
        for (const qsizetype rule : rules) {
            if (m_rules.at(rule).isBase) {
                ownValue = m_rules.at(rule).declarations.normal.value(entry.key(), ownValue);
            }
        }
        entry.value() = ownValue;
        ++entry;
    }
}

bool StyleSheet::changesBetween(const MediaEnvironment &before, const MediaEnvironment &after) const
{
    return std::ranges::any_of(m_rules, [&before, &after](const Rule &rule) {
        return rule.media && rule.media->matches(before) != rule.media->matches(after);
    });
}

bool StyleSheet::hasStateRules(const Element &element) const
{
    return std::ranges::any_of(m_stateRules, [this, &element](qsizetype place) {
        return dependsOnStatesOf(element, m_rules.at(place).selector, Depending::ItOrOthers);
    });
}

bool StyleSheet::hasStateRulesForOthers(const Element &element) const
{
    return std::ranges::any_of(m_stateRules, [this, &element](qsizetype place) {
        return dependsOnStatesOf(element, m_rules.at(place).selector, Depending::OthersOnly);
    });
}

bool StyleSheet::hasStateRulesForSiblings(const Element &element) const
{
    return std::ranges::any_of(m_stateRules, [this, &element](qsizetype place) {
        const Selector &selector = m_rules.at(place).selector;
        return looksAtSiblings(selector) && dependsOnStatesOf(element, selector, Depending::OthersOnly);
    });
}

bool StyleSheet::matterToSiblings(const Element &element, const QStringList &classes, const QStringList &ids) const
{
    return std::ranges::any_of(m_siblingRules, [&](qsizetype place) {
        const QList<SelectorPart> &parts = m_rules.at(place).selector.parts;
        for (qsizetype i = 0; i < parts.size(); ++i) {
            const SelectorPart &part = parts.at(i);
            const bool isNested = std::ranges::any_of(part.nested, [](const NestedSelectors &nested) {
                return std::ranges::any_of(*nested.selectors, looksAtSiblings);
            });
            if (isNested) {
                return true;
            }
            const bool isBefore = i + 1 < parts.size()
                && (parts.at(i + 1).combinator == Combinator::NextSibling
                    || parts.at(i + 1).combinator == Combinator::LaterSibling);
            if (isBefore && (part.tag.isEmpty() || part.tag == element.tag)
                && (part.id.isEmpty() || ids.contains(part.id))
                && std::ranges::all_of(part.classes, [&](const QString &name) { return classes.contains(name); })) {
                return true;
            }
        }
        return false;
    });
}

bool StyleSheet::hasGeneratedBox(const Element &element, QStringView name) const
{
    return std::ranges::any_of(possibleRules(element, name), [this, &element](qsizetype place) {
        return matchesSelector(m_rules.at(place).selector, element, Compare::AllButStates);
    });
}

} // namespace ao::ui
