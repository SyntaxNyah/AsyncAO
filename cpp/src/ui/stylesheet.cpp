#include "ui/stylesheet.h"

#include <QRegularExpression>

#include <algorithm>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

const QStringList &generatedBoxNames()
{
    static const QStringList names{QString(), beforeBox.toString(), afterBox.toString(), placeholderBox.toString(),
                                   thumbBox.toString()};
    return names;
}

namespace {

constexpr int idSpecificity = 10'000;
constexpr int classSpecificity = 100;
constexpr int tagSpecificity = 1;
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
    const QStringList values = forFourSides(value);
    declarations.insert(u"border-top-left-radius"_s, values.at(0));
    declarations.insert(u"border-top-right-radius"_s, values.at(1));
    declarations.insert(u"border-bottom-right-radius"_s, values.at(2));
    declarations.insert(u"border-bottom-left-radius"_s, values.at(fourthValue));
}

void addBorderSide(Declarations &declarations, const QString &side, const QString &value)
{
    if (value == u"none" || value == u"0") {
        declarations.insert(u"border-%1-width"_s.arg(side), u"0"_s);
        return;
    }
    const QStringList parts = splitValue(value, u' ');
    declarations.insert(u"border-%1-width"_s.arg(side), parts.first());
    declarations.insert(u"border-%1-color"_s.arg(side), parts.size() > 2 ? parts.last() : u"currentcolor"_s);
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

void addGridArea(Declarations &declarations, const QString &value)
{
    // Row start, column start, row end, column end.
    const QStringList lines = splitValue(value, u'/');
    declarations.insert(u"grid-row-start"_s, lines.first());
    declarations.insert(u"grid-column-start"_s, lines.value(1, lines.first()));
    declarations.insert(u"grid-row-end"_s, lines.value(2, u"auto"_s));
    declarations.insert(u"grid-column-end"_s, lines.value(fourthValue, u"auto"_s));
}

void addGridLines(Declarations &declarations, const QString &property, const QString &value)
{
    const QStringList lines = splitValue(value, u'/');
    declarations.insert(property + u"-start", lines.first());
    declarations.insert(property + u"-end", lines.value(1, u"auto"_s));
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
    if (property == u"margin" || property == u"padding") {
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

bool isAtEdge(const Element &element, bool first)
{
    if (element.parent == nullptr) {
        return false;
    }
    const auto &siblings = element.parent->children;
    return (first ? siblings.front() : siblings.back()).get() == &element;
}

bool hasAttribute(const Element &element, const AttributeTest &test)
{
    const auto attribute = element.attributes.constFind(test.name);
    return attribute != element.attributes.cend() && (!test.value || *attribute == *test.value);
}

// Whether the states count, or only what stays the same as long as the element is there.
enum class Compare {
    Everything,
    AllButStates,
};

bool matchesPart(const SelectorPart &part, const Element &element, Compare compare)
{
    if (part.isRoot && element.tag != u"screen") {
        return false;
    }
    if (!part.tag.isEmpty() && part.tag != element.tag) {
        return false;
    }
    if (!part.id.isEmpty() && part.id != element.id) {
        return false;
    }
    if ((part.isFirstChild && !isAtEdge(element, true)) || (part.isLastChild && !isAtEdge(element, false))) {
        return false;
    }
    const bool isInStates = compare == Compare::AllButStates || (part.states & ~element.states) == States();
    const auto hasClass = [&element](const QString &name) { return element.classes.contains(name); };
    const auto passes = [&element](const AttributeTest &test) { return hasAttribute(element, test); };
    return isInStates && std::ranges::all_of(part.classes, hasClass) && std::ranges::all_of(part.attributes, passes);
}

const Element *previousSibling(const Element &element)
{
    const Element *previous = nullptr;
    if (element.parent != nullptr) {
        for (const auto &sibling : element.parent->children) {
            if (sibling.get() == &element) {
                break;
            }
            previous = sibling.get();
        }
    }
    return previous;
}

// How a selector failed to match, so that the search stops as soon as nothing else can match either. Without this,
// long selectors would try every combination of the elements around.
enum class Match {
    Yes,
    NotHere,
    // No earlier sibling can match.
    NoSibling,
    // No element further out can match.
    Nowhere,
};

Match match(const QList<SelectorPart> &selector, qsizetype last, const Element &element, Compare compare)
{
    const SelectorPart &part = selector.at(last);
    if (!matchesPart(part, element, compare)) {
        return Match::NotHere;
    }
    if (last == 0) {
        return Match::Yes;
    }
    const bool isSibling = part.combinator == Combinator::NextSibling || part.combinator == Combinator::LaterSibling;
    const bool onlyNearest = part.combinator == Combinator::Child || part.combinator == Combinator::NextSibling;
    const auto next = [isSibling](const Element &from) { return isSibling ? previousSibling(from) : from.parent; };
    for (const Element *other = next(element); other != nullptr; other = next(*other)) {
        const Match result = match(selector, last - 1, *other, compare);
        if (result == Match::Yes || result == Match::Nowhere || (isSibling && result == Match::NoSibling)) {
            return result;
        }
        if (onlyNearest) {
            return Match::NotHere;
        }
    }
    return isSibling ? Match::NoSibling : Match::Nowhere;
}

bool matches(const Rule &rule, const Element &element, Compare compare = Compare::Everything)
{
    return match(rule.selector, rule.selector.size() - 1, element, compare) == Match::Yes;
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
        if (!m_error.isEmpty() || !readRules(std::nullopt)) {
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

    bool readRules(std::optional<double> maximumWidth)
    {
        const bool isInMedia = maximumWidth.has_value();
        while (!atEndOfBlock()) {
            QString start;
            if (!readUntil(u'{', start)) {
                return false;
            }
            if (isInMedia && start.startsWith(u'@')) {
                return fail(u"%1 is not supported inside @media"_s.arg(start));
            }
            const bool read = start.startsWith(u"@media") ? readMedia(start)
                : start.startsWith(u"@keyframes")         ? readKeyframes(start.section(u' ', 1))
                : start == u"@font-face"                  ? readFontFace()
                                                          : readRule(start, maximumWidth);
            if (!read) {
                return false;
            }
        }
        if (isInMedia) {
            QString rest;
            return readUntil(u'}', rest);
        }
        return m_position == m_source.size() || fail(u"} closes nothing"_s);
    }

    bool readMedia(const QString &start)
    {
        static const QRegularExpression maximumWidth(u"^@media \\(max-width: ([0-9]+(?:\\.[0-9]+)?)px\\)$"_s);
        const QRegularExpressionMatch match = maximumWidth.match(start);
        if (!match.hasMatch()) {
            return fail(u"%1 is not supported"_s.arg(start));
        }
        return readRules(match.captured(1).toDouble());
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
            Declarations declarations;
            if (!readUntil(u'{', steps) || !readBlock(declarations)) {
                return false;
            }
            const auto stepNames = splitValue(steps, u',');
            for (const QString &step : stepNames) {
                const auto position = readStep(step);
                if (!position) {
                    return fail(u"the keyframe %1 cannot be read"_s.arg(step));
                }
                frames.append({.position = *position, .declarations = declarations});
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
        for (const auto &[property, value] : parsed->asKeyValueRange()) {
            if (!known.contains(property)) {
                return failAt(property, start, u"%1 is not supported in @font-face"_s.arg(property));
            }
        }
        m_sheet.m_fontFaces.append({.descriptors = *parsed, .line = line});
        return true;
    }

    bool readBlock(Declarations &declarations)
    {
        QString block;
        const auto start = m_position;
        if (!readUntil(u'}', block)) {
            return false;
        }
        const auto parsed = parseDeclarations(block);
        if (!parsed) {
            return failAt(parsed.error(), start, u"%1 is not a property with a value"_s.arg(parsed.error()));
        }
        declarations = *parsed;
        for (const auto &[property, value] : declarations.asKeyValueRange()) {
            if (!isKnownProperty(property)) {
                return failAt(property, start, u"%1 is not supported"_s.arg(property));
            }
            if (!isReadable(property, value)) {
                return failAt(value, start, u"%1 cannot be %2"_s.arg(property, value));
            }
        }
        return true;
    }

    bool readRule(const QString &selectors, std::optional<double> maximumWidth)
    {
        Rule rule;
        rule.maximumViewportWidth = maximumWidth;
        if (!readBlock(rule.declarations)) {
            return false;
        }
        const QStringList list = splitValue(selectors, u',');
        return std::ranges::all_of(list, [this, &rule](const QString &selector) { return addRule(rule, selector); });
    }

    bool addRule(Rule rule, QString selector)
    {
        static const QHash<QString, Combinator> combinators{
            {u">"_s, Combinator::Child},
            {u"+"_s, Combinator::NextSibling},
            {u"~"_s, Combinator::LaterSibling},
        };
        rule.generatedBox = selector.section(u"::"_s, 1);
        if (!generatedBoxNames().contains(rule.generatedBox)) {
            return fail(u"::%1 is not supported"_s.arg(rule.generatedBox));
        }
        selector = selector.section(u"::"_s, 0, 0);

        Combinator combinator = Combinator::Descendant;
        const QStringList parts = selector.split(u' ', Qt::SkipEmptyParts);
        for (const QString &text : parts) {
            if (combinators.contains(text)) {
                if (rule.selector.isEmpty() || combinator != Combinator::Descendant) {
                    return fail(u"the selector %1 is incomplete"_s.arg(selector));
                }
                combinator = combinators.value(text);
                continue;
            }
            SelectorPart part;
            part.combinator = std::exchange(combinator, Combinator::Descendant);
            if (!readPart(text, part, rule.specificity)) {
                return false;
            }
            rule.selector.append(part);
        }
        if (rule.selector.isEmpty() || combinator != Combinator::Descendant) {
            return fail(u"the selector '%1' is incomplete"_s.arg(selector));
        }
        m_sheet.m_rules.append(rule);
        return true;
    }

    bool readPart(const QString &text, SelectorPart &part, int &specificity)
    {
        static const QRegularExpression piece(u"([.#:]?)([A-Za-z_][A-Za-z0-9_-]*)"
                                              "|\\[([a-z-]+)(?:=(?:\"([^\"\\]]*)\"|([^\"\\]]+)))?\\]"_s);
        qsizetype read = text.startsWith(u'*') ? 1 : 0;
        const auto matchs = piece.globalMatch(text);
        for (const QRegularExpressionMatch &match : matchs) {
            const QString kind = match.captured(1);
            const QString name = match.captured(2);
            read += match.capturedLength();
            if (name.isEmpty()) {
                specificity += classSpecificity;
                if (!readAttributeTest(match, part)) {
                    return false;
                }
            } else if (kind == u"#") {
                part.id = name;
                specificity += idSpecificity;
            } else if (kind == u".") {
                part.classes.append(name);
                specificity += classSpecificity;
            } else if (kind == u":") {
                specificity += classSpecificity;
                if (!readPseudoClass(name, part)) {
                    return false;
                }
            } else {
                part.tag = name;
                specificity += tagSpecificity;
            }
        }
        return read == text.size() || fail(u"the selector %1 is not supported"_s.arg(text));
    }

    bool readAttributeTest(const QRegularExpressionMatch &match, SelectorPart &part)
    {
        constexpr int nameGroup = 3;
        constexpr int quotedGroup = 4;
        constexpr int plainGroup = 5;
        AttributeTest test{.name = match.captured(nameGroup), .value = {}};
        if (test.name == u"id" || test.name == u"class") {
            return fail(u"[%1] is not supported; write #name or .name"_s.arg(test.name));
        }
        if (match.hasCaptured(quotedGroup)) {
            test.value = match.captured(quotedGroup);
        } else if (match.hasCaptured(plainGroup)) {
            test.value = match.captured(plainGroup);
        }
        part.attributes.append(test);
        return true;
    }

    bool readPseudoClass(const QString &name, SelectorPart &part)
    {
        static const QHash<QString, State> states{
            {u"hover"_s, State::Hover},
            {u"active"_s, State::Active},
            {u"focus"_s, State::Focus},
            {u"checked"_s, State::Checked},
            {u"disabled"_s, State::Disabled},
            {u"open"_s, State::Open},
            {u"placeholder-shown"_s, State::PlaceholderShown},
        };
        if (const auto state = states.constFind(name); state != states.cend()) {
            part.states |= *state;
        } else if (name == u"root") {
            part.isRoot = true;
        } else if (name == u"first-child") {
            part.isFirstChild = true;
        } else if (name == u"last-child") {
            part.isLastChild = true;
        } else {
            return fail(u":%1 is not supported"_s.arg(name));
        }
        return true;
    }

    StyleSheet m_sheet;
    QString m_file;
    QString m_source;
    qsizetype m_position = 0;
    QString m_error;
};

std::expected<Declarations, QString> parseDeclarations(const QString &source)
{
    Declarations declarations;
    const QStringList list = splitValue(source, u';');
    for (const QString &text : list) {
        if (text.isEmpty()) {
            continue;
        }
        const auto colon = text.indexOf(u':');
        const QString property = text.first(std::max<qsizetype>(colon, 0)).trimmed();
        const QString value = text.sliced(colon + 1).trimmed();
        if (property.isEmpty() || value.isEmpty()) {
            return std::unexpected(text);
        }
        addDeclaration(declarations, property, value);
    }
    return declarations;
}

std::expected<void, LoadError> StyleSheet::add(const QString &file, const QString &source)
{
    return StyleSheetParser(file, source).parse().transform([this](const StyleSheet &sheet) {
        m_rules += sheet.m_rules;
        findGeneratedBoxRules();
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
    std::ranges::stable_sort(m_rules, {}, [](const Rule &rule) { return std::pair(!rule.isBase, rule.specificity); });
    findGeneratedBoxRules();
}

void StyleSheet::findGeneratedBoxRules()
{
    m_generatedBoxRules.clear();
    for (qsizetype i = 0; i < m_rules.size(); ++i) {
        if (!m_rules.at(i).generatedBox.isEmpty()) {
            m_generatedBoxRules.append(i);
        }
    }
}

QList<qsizetype> StyleSheet::matchingRules(const Element &element, double viewportWidth, QStringView generatedBox) const
{
    QList<qsizetype> matching;
    for (qsizetype i = 0; i < m_rules.size(); ++i) {
        const Rule &rule = m_rules.at(i);
        const bool applies = rule.generatedBox == generatedBox
            && (!rule.maximumViewportWidth || viewportWidth <= *rule.maximumViewportWidth) && matches(rule, element);
        if (applies) {
            matching.append(i);
        }
    }
    return matching;
}

Declarations StyleSheet::declarationsOf(const QList<qsizetype> &rules) const
{
    Declarations result;
    for (const qsizetype rule : rules) {
        result.insert(m_rules.at(rule).declarations);
    }
    return result;
}

bool StyleSheet::changesBetween(double oldWidth, double newWidth) const
{
    return std::ranges::any_of(m_rules, [oldWidth, newWidth](const Rule &rule) {
        const auto &maximum = rule.maximumViewportWidth;
        return maximum && (oldWidth <= *maximum) != (newWidth <= *maximum);
    });
}

bool StyleSheet::hasStateRules(const Element &element) const
{
    return std::ranges::any_of(m_rules,
                               [&element](const Rule &rule) {
                                   const SelectorPart &last = rule.selector.last();
                                   return last.states != States() && matchesPart(last, element, Compare::AllButStates);
                               })
        || hasStateRulesForOthers(element);
}

bool StyleSheet::hasStateRulesForOthers(const Element &element) const
{
    const auto needsState = [&element](const SelectorPart &part) {
        return part.states != States() && matchesPart(part, element, Compare::AllButStates);
    };
    return std::ranges::any_of(m_rules, [&needsState](const Rule &rule) {
        return std::any_of(rule.selector.cbegin(), rule.selector.cend() - 1, needsState);
    });
}

bool StyleSheet::hasGeneratedBox(const Element &element, QStringView name) const
{
    return std::ranges::any_of(m_generatedBoxRules, [this, &element, &name](qsizetype place) {
        const Rule &rule = m_rules.at(place);
        return rule.generatedBox == name && matches(rule, element, Compare::AllButStates);
    });
}

} // namespace ao::ui
