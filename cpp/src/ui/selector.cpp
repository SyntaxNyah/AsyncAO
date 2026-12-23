#include "ui/selector.h"

#include <QRegularExpression>

#include <algorithm>
#include <bit>
#include <ranges>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

const QStringList &generatedBoxNames()
{
    static const QStringList names{QString(),
                                   beforeBox.toString(),
                                   afterBox.toString(),
                                   placeholderBox.toString(),
                                   thumbBox.toString(),
                                   scrollbarBox.toString(),
                                   scrollbarThumbBox.toString(),
                                   scrollbarXBox.toString(),
                                   scrollbarXThumbBox.toString()};
    return names;
}

namespace {

constexpr int idSpecificity = 10'000;
constexpr int classSpecificity = 100;
constexpr int tagSpecificity = 1;
// Every nested list is read by a call inside the call before it, and the stack has an end.
constexpr int deepestNesting = 16;

bool isIdentifierStart(QChar c)
{
    return c.isLetter() || c == u'_' || c == u'-';
}

bool isIdentifierPart(QChar c)
{
    return c.isLetterOrNumber() || c == u'_' || c == u'-';
}

// The position of the bracket that closes the one before the start, skipping quotes and what is in them.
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

// "an+b", where odd is 2n+1 and even is 2n.
std::optional<ChildTest> readChildTest(QString text)
{
    static const QRegularExpression formula(u"^([+-]?[0-9]*)n([+-][0-9]+)?$"_s);
    static const QRegularExpression number(u"^[+-]?[0-9]+$"_s);
    constexpr int evenStep = 2;
    text.remove(u' ');
    ChildTest test;
    if (text == u"odd" || text == u"even") {
        test.step = evenStep;
        test.offset = text == u"odd" ? 1 : 0;
        return test;
    }
    bool isRead = false;
    if (const auto match = formula.match(text); match.hasMatch()) {
        const QString step = match.captured(1);
        const QString offset = match.captured(2);
        bool isStepRead = true;
        bool isOffsetRead = true;
        test.step = step.isEmpty() || step == u"+" ? 1 : step == u"-" ? -1 : step.toInt(&isStepRead);
        test.offset = offset.isEmpty() ? 0 : offset.toInt(&isOffsetRead);
        isRead = isStepRead && isOffsetRead;
    } else if (number.match(text).hasMatch()) {
        test.offset = text.toInt(&isRead);
    }
    return isRead ? std::optional(test) : std::nullopt;
}

class SelectorParser
{
public:
    // Where the selectors are.
    enum class Place {
        Rule,
        List,
        // In :has(), where they begin with the element that has something, and in a list there.
        Has,
        ListInHas,
    };

    SelectorParser(QStringView text, bool allowsGeneratedBox, ParentSelectors parent, int depth, Place place)
        : m_text(text), m_allowsGeneratedBox(allowsGeneratedBox), m_parent(std::move(parent)), m_depth(depth),
          m_place(place)
    {
    }

    std::expected<std::vector<Selector>, QString> readList()
    {
        std::vector<Selector> list;
        while (true) {
            const auto selector = readSelector();
            if (!selector) {
                return std::unexpected(selector.error());
            }
            list.push_back(*selector);
            skipSpace();
            if (m_position == m_text.size()) {
                return list;
            }
            ++m_position;
        }
    }

private:
    [[nodiscard]] static std::unexpected<QString> fail(const QString &message) { return std::unexpected(message); }

    void skipSpace()
    {
        while (m_position < m_text.size() && m_text.at(m_position).isSpace()) {
            ++m_position;
        }
    }

    [[nodiscard]] bool atEnd() const { return m_position >= m_text.size() || m_text.at(m_position) == u','; }

    std::optional<QString> readIdentifier()
    {
        const auto start = m_position;
        if (m_position >= m_text.size() || !isIdentifierStart(m_text.at(m_position))) {
            return std::nullopt;
        }
        while (m_position < m_text.size() && isIdentifierPart(m_text.at(m_position))) {
            ++m_position;
        }
        return m_text.sliced(start, m_position - start).toString();
    }

    std::expected<Selector, QString> readSelector()
    {
        Selector selector;
        skipSpace();
        const qsizetype start = m_position;
        const qsizetype end = nextComma(start);
        const QStringView text = m_text.sliced(start, end - start);
        m_selectorText = text;
        const bool isRelative = m_parent != nullptr && !text.contains(u'&');
        Combinator combinator = Combinator::Descendant;
        if (isRelative || m_place == Place::Has) {
            SelectorPart around;
            if (m_place == Place::Has) {
                around.isScope = true;
            } else {
                addParent(around);
            }
            selector.parts.append(around);
            combinator = readCombinator().value_or(Combinator::Descendant);
        }
        while (true) {
            skipSpace();
            auto part = readCompound(selector);
            if (!part) {
                return std::unexpected(part.error());
            }
            part->combinator = std::exchange(combinator, Combinator::Descendant);
            selector.parts.append(*part);
            const auto beforeSpace = m_position;
            skipSpace();
            if (atEnd()) {
                break;
            }
            if (!selector.generatedBox.isEmpty()) {
                return fail(u"::%1 has to be last"_s.arg(selector.generatedBox));
            }
            const bool hasSpace = m_position > beforeSpace;
            const auto next = readCombinator();
            if (!next && !hasSpace) {
                return fail(u"the selector %1 is not supported"_s.arg(text));
            }
            combinator = next.value_or(Combinator::Descendant);
            skipSpace();
            if (atEnd()) {
                return fail(u"the selector '%1' is incomplete"_s.arg(text));
            }
        }
        for (const SelectorPart &part : std::as_const(selector.parts)) {
            selector.specificity += specificityOf(part);
            selector.weight += weightOf(part);
        }
        if (selector.weight > largestSelectorWeight) {
            return fail(u"the selector %1 takes too long to check"_s.arg(text));
        }
        return selector;
    }

    [[nodiscard]] qsizetype nextComma(qsizetype start) const
    {
        int depth = 0;
        QChar quote;
        for (qsizetype i = start; i < m_text.size(); ++i) {
            const QChar c = m_text.at(i);
            if (!quote.isNull()) {
                quote = c == quote ? QChar() : quote;
            } else if (c == u'"' || c == u'\'') {
                quote = c;
            } else if (c == u'(' || c == u'[') {
                ++depth;
            } else if (c == u')' || c == u']') {
                --depth;
            } else if (c == u',' && depth == 0) {
                return i;
            }
        }
        return m_text.size();
    }

    std::optional<Combinator> readCombinator()
    {
        skipSpace();
        if (m_position >= m_text.size()) {
            return std::nullopt;
        }
        const QChar c = m_text.at(m_position);
        const auto combinator = c == u'>' ? std::optional(Combinator::Child)
            : c == u'+'                   ? std::optional(Combinator::NextSibling)
            : c == u'~'                   ? std::optional(Combinator::LaterSibling)
                                          : std::nullopt;
        m_position += combinator ? 1 : 0;
        return combinator;
    }

    void addParent(SelectorPart &part)
    {
        NestedSelectors nested{
            .kind = NestedSelectors::Kind::Any, .dependsOnStates = false, .specificity = 0, .selectors = m_parent};
        for (const Selector &selector : *m_parent) {
            nested.specificity = std::max(nested.specificity, selector.specificity);
        }
        nested.dependsOnStates = std::ranges::any_of(*m_parent, [](const Selector &selector) {
            return std::ranges::any_of(selector.parts, &SelectorPart::dependsOnStates);
        });
        part.dependsOnStates = nested.dependsOnStates;
        part.nested.push_back(std::move(nested));
    }

    std::expected<SelectorPart, QString> readCompound(Selector &selector)
    {
        SelectorPart part;
        const auto start = m_position;
        bool isFirst = true;
        while (m_position < m_text.size()) {
            const QChar c = m_text.at(m_position);
            if (c.isSpace() || c == u',' || c == u'>' || c == u'+' || c == u'~') {
                break;
            }
            std::optional<QString> error;
            if (c == u'*' && isFirst) {
                ++m_position;
            } else if (c == u'.' || c == u'#') {
                ++m_position;
                const auto name = readIdentifier();
                if (!name) {
                    return fail(u"the selector %1 is not supported"_s.arg(m_text.sliced(start)));
                }
                if (c == u'.') {
                    part.classes.append(*name);
                } else {
                    part.id = *name;
                }
            } else if (c == u'[') {
                error = readAttribute(part);
            } else if (c == u':') {
                error = readPseudo(part, selector);
            } else if (c == u'&') {
                if (m_parent == nullptr) {
                    return fail(u"& needs a rule around it"_s);
                }
                ++m_position;
                addParent(part);
            } else if (isFirst && isIdentifierStart(c)) {
                part.tag = readIdentifier().value_or(QString());
            } else {
                return fail(u"the selector %1 is not supported"_s.arg(m_text.sliced(start)));
            }
            if (error) {
                return fail(*error);
            }
            isFirst = false;
        }
        if (m_position == start) {
            return fail(u"the selector '%1' is incomplete"_s.arg(m_selectorText));
        }
        return part;
    }

    std::optional<QString> readAttribute(SelectorPart &part)
    {
        const qsizetype close = closingBracket(m_text, m_position + 1, u'[', u']');
        if (close < 0) {
            return u"missing ]"_s;
        }
        const QString inside = m_text.sliced(m_position + 1, close - m_position - 1).trimmed().toString();
        m_position = close + 1;
        static const QRegularExpression pattern(
            u"^([A-Za-z_][A-Za-z0-9_:.-]*)\\s*(?:([~|^$*]?)=\\s*(?:\"([^\"]*)\"|'([^']*)'|([^\\s\"']+))"
            "(?:\\s+([iIsS]))?)?$"_s);
        const QRegularExpressionMatch match = pattern.match(inside);
        if (!match.hasMatch()) {
            return u"the attribute test [%1] is not supported"_s.arg(inside);
        }
        AttributeTest test{
            .name = match.captured(1), .op = AttributeTest::Operator::Exists, .value = {}, .ignoresCase = false};
        if (test.name == u"id" || test.name == u"class") {
            return u"[%1] is not supported; write #name or .name"_s.arg(test.name);
        }
        static const QHash<QString, AttributeTest::Operator> operators{
            {u""_s, AttributeTest::Operator::Equals},          {u"~"_s, AttributeTest::Operator::ContainsWord},
            {u"|"_s, AttributeTest::Operator::EqualsOrDashed}, {u"^"_s, AttributeTest::Operator::StartsWith},
            {u"$"_s, AttributeTest::Operator::EndsWith},       {u"*"_s, AttributeTest::Operator::Contains},
        };
        constexpr int operatorGroup = 2;
        constexpr int firstValueGroup = 3;
        constexpr int lastValueGroup = 5;
        constexpr int flagGroup = 6;
        if (match.hasCaptured(operatorGroup)) {
            test.op = operators.value(match.captured(operatorGroup));
            for (int group = firstValueGroup; group <= lastValueGroup; ++group) {
                if (match.hasCaptured(group)) {
                    test.value = match.captured(group);
                }
            }
        }
        test.ignoresCase = match.captured(flagGroup).toLower() == u"i";
        part.attributes.append(test);
        return std::nullopt;
    }

    std::optional<QString> readPseudo(SelectorPart &part, Selector &selector)
    {
        ++m_position;
        const bool isElement = m_position < m_text.size() && m_text.at(m_position) == u':';
        m_position += isElement ? 1 : 0;
        const auto name = readIdentifier();
        if (!name) {
            return u"the selector %1 is not supported"_s.arg(m_text);
        }
        if (isElement) {
            if (!m_allowsGeneratedBox || (!generatedBoxNames().contains(*name) && *name != selectionBox)) {
                return u"::%1 is not supported"_s.arg(*name);
            }
            selector.generatedBox = *name;
            return std::nullopt;
        }
        QString argument;
        const bool hasArgument = m_position < m_text.size() && m_text.at(m_position) == u'(';
        if (hasArgument) {
            const qsizetype close = closingBracket(m_text, m_position + 1, u'(', u')');
            if (close < 0) {
                return u"missing )"_s;
            }
            argument = m_text.sliced(m_position + 1, close - m_position - 1).toString();
            m_position = close + 1;
        }
        if (!selector.generatedBox.isEmpty()) {
            // Such a box has no place among the elements, and only the mouse does something with it.
            if (*name != u"hover" && *name != u"active") {
                return u"::%1:%2 is not supported"_s.arg(selector.generatedBox, *name);
            }
            selector.generatedStates |= *name == u"hover" ? State::Hover : State::Active;
            selector.specificity += classSpecificity;
            return std::nullopt;
        }
        return hasArgument ? readFunctionalPseudo(*name, argument, part) : readPseudoClass(*name, part);
    }

    static std::optional<QString> readPseudoClass(const QString &name, SelectorPart &part)
    {
        static const QHash<QString, State> states{
            {u"hover"_s, State::Hover},
            {u"active"_s, State::Active},
            {u"focus"_s, State::Focus},
            {u"focus-visible"_s, State::FocusVisible},
            {u"focus-within"_s, State::FocusWithin},
            {u"checked"_s, State::Checked},
            {u"disabled"_s, State::Disabled},
            {u"open"_s, State::Open},
            {u"placeholder-shown"_s, State::PlaceholderShown},
        };
        // Name, then what it counts: from the end, and of the type.
        struct Counting
        {
            bool countsFromEnd;
            bool countsOfType;
        };
        static const QHash<QString, QList<Counting>> countings{
            {u"first-child"_s, {{.countsFromEnd = false, .countsOfType = false}}},
            {u"last-child"_s, {{.countsFromEnd = true, .countsOfType = false}}},
            {u"only-child"_s,
             {{.countsFromEnd = false, .countsOfType = false}, {.countsFromEnd = true, .countsOfType = false}}},
            {u"first-of-type"_s, {{.countsFromEnd = false, .countsOfType = true}}},
            {u"last-of-type"_s, {{.countsFromEnd = true, .countsOfType = true}}},
            {u"only-of-type"_s,
             {{.countsFromEnd = false, .countsOfType = true}, {.countsFromEnd = true, .countsOfType = true}}},
        };
        if (const auto state = states.constFind(name); state != states.cend()) {
            part.states |= *state;
            part.dependsOnStates = true;
        } else if (const auto counting = countings.constFind(name); counting != countings.cend()) {
            for (const Counting &how : *counting) {
                part.childTests.append(
                    {.step = 0, .offset = 1, .countsFromEnd = how.countsFromEnd, .countsOfType = how.countsOfType});
            }
        } else if (name == u"root") {
            part.isRoot = true;
        } else if (name == u"empty") {
            part.isEmpty = true;
        } else {
            return u":%1 is not supported"_s.arg(name);
        }
        return std::nullopt;
    }

    std::optional<QString> readFunctionalPseudo(const QString &name, const QString &argument, SelectorPart &part)
    {
        static const QHash<QString, ChildTest> counting{
            {u"nth-child"_s, {.step = 0, .offset = 1, .countsFromEnd = false, .countsOfType = false}},
            {u"nth-last-child"_s, {.step = 0, .offset = 1, .countsFromEnd = true, .countsOfType = false}},
            {u"nth-of-type"_s, {.step = 0, .offset = 1, .countsFromEnd = false, .countsOfType = true}},
            {u"nth-last-of-type"_s, {.step = 0, .offset = 1, .countsFromEnd = true, .countsOfType = true}},
        };
        if (const auto kind = counting.constFind(name); kind != counting.cend()) {
            auto test = readChildTest(argument);
            if (!test) {
                return u":%1(%2) is not supported"_s.arg(name, argument);
            }
            test->countsFromEnd = kind->countsFromEnd;
            test->countsOfType = kind->countsOfType;
            part.childTests.append(*test);
            return std::nullopt;
        }
        const bool isHas = name == u"has";
        const bool isInHas = m_place == Place::Has || m_place == Place::ListInHas;
        if (isHas && isInHas) {
            return u":has() is not supported inside :has()"_s;
        }
        if (!isHas && name != u"is" && name != u"where" && name != u"not") {
            return u":%1 is not supported"_s.arg(name);
        }
        if (m_depth >= deepestNesting) {
            return u"selectors are nested more than %1 deep"_s.arg(deepestNesting);
        }
        auto list = SelectorParser(argument, false, nullptr, m_depth + 1,
                                   isHas         ? Place::Has
                                       : isInHas ? Place::ListInHas
                                                 : Place::List)
                        .readList();
        if (!list) {
            return list.error();
        }
        NestedSelectors nested{.kind = isHas        ? NestedSelectors::Kind::Inside
                                   : name == u"not" ? NestedSelectors::Kind::None
                                                    : NestedSelectors::Kind::Any,
                               // What is inside comes and goes.
                               .dependsOnStates = isHas,
                               .specificity = 0,
                               .selectors = nullptr};
        for (const Selector &selector : *list) {
            nested.specificity = name == u"where" ? 0 : std::max(nested.specificity, selector.specificity);
            nested.dependsOnStates
                = nested.dependsOnStates || std::ranges::any_of(selector.parts, &SelectorPart::dependsOnStates);
        }
        part.dependsOnStates = part.dependsOnStates || nested.dependsOnStates;
        nested.selectors = std::make_shared<const std::vector<Selector>>(std::move(*list));
        part.nested.push_back(std::move(nested));
        return std::nullopt;
    }

    static int specificityOf(const SelectorPart &part)
    {
        int specificity = (part.id.isEmpty() ? 0 : idSpecificity) + (part.tag.isEmpty() ? 0 : tagSpecificity);
        const auto classes = part.classes.size() + part.attributes.size()
            + std::popcount(static_cast<unsigned>(part.states.toInt())) + part.childTests.size() + (part.isRoot ? 1 : 0)
            + (part.isEmpty ? 1 : 0);
        specificity += static_cast<int>(classes) * classSpecificity;
        for (const NestedSelectors &nested : part.nested) {
            specificity += nested.specificity;
        }
        return specificity;
    }

    static int weightOf(const SelectorPart &part)
    {
        int weight = 1;
        for (const NestedSelectors &nested : part.nested) {
            for (const Selector &selector : *nested.selectors) {
                weight += selector.weight;
            }
        }
        return weight;
    }

    QStringView m_text;
    // The one that is read now.
    QStringView m_selectorText;
    bool m_allowsGeneratedBox;
    ParentSelectors m_parent;
    int m_depth;
    Place m_place;
    qsizetype m_position = 0;
};

bool hasAttribute(const Element &element, const AttributeTest &test)
{
    const auto found = element.attributes.constFind(test.name);
    if (found == element.attributes.cend()) {
        return false;
    }
    if (test.op == AttributeTest::Operator::Exists) {
        return true;
    }
    const Qt::CaseSensitivity sensitivity = test.ignoresCase ? Qt::CaseInsensitive : Qt::CaseSensitive;
    const QString &actual = *found;
    const QString &wanted = test.value;
    switch (test.op) {
    case AttributeTest::Operator::Exists:
        return true;
    case AttributeTest::Operator::Equals:
        return actual.compare(wanted, sensitivity) == 0;
    case AttributeTest::Operator::ContainsWord: {
        static const QRegularExpression space(u"\\s"_s);
        const bool isWord = !wanted.isEmpty() && !wanted.contains(space);
        const auto words = QStringView(actual).tokenize(u' ', Qt::SkipEmptyParts);
        return isWord
            && std::ranges::any_of(words, [&](QStringView word) { return word.compare(wanted, sensitivity) == 0; });
    }
    case AttributeTest::Operator::EqualsOrDashed:
        return actual.compare(wanted, sensitivity) == 0 || actual.startsWith(wanted + u'-', sensitivity);
    case AttributeTest::Operator::StartsWith:
        return !wanted.isEmpty() && actual.startsWith(wanted, sensitivity);
    case AttributeTest::Operator::EndsWith:
        return !wanted.isEmpty() && actual.endsWith(wanted, sensitivity);
    case AttributeTest::Operator::Contains:
        return !wanted.isEmpty() && actual.contains(wanted, sensitivity);
    }
    return false;
}

bool hasNoContent(const Element &element)
{
    return !element.isUnfilled && std::ranges::all_of(element.children, [](const auto &child) {
        return child->isText() && child->text.isEmpty();
    });
}

bool matchesChildTest(const ChildTest &test, const Element &element)
{
    int position = 1;
    if (element.parent != nullptr) {
        const SiblingPosition &place = element.siblingPosition();
        position = test.countsOfType ? (test.countsFromEnd ? place.ofTypeFromEnd : place.ofType)
                                     : (test.countsFromEnd ? place.fromEnd : place.index);
    }
    if (test.step == 0) {
        return position == test.offset;
    }
    // Wider, as a theme may write any offset.
    const qint64 distance = static_cast<qint64>(position) - test.offset;
    return distance % test.step == 0 && distance / test.step >= 0;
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

Match match(const QList<SelectorPart> &selector, qsizetype last, const Element &element, Compare compare,
            const Element *scope, SiblingMatches *known);

// The same as going back from one sibling to the next, except that none is looked at again.
Match matchLaterSibling(const QList<SelectorPart> &selector, qsizetype last, const Element &element, Compare compare,
                        SiblingMatches &matches)
{
    SiblingMatches::Known &known = matches.of(element.parent, &selector.at(last - 1));
    const SiblingPosition &place = element.siblingPosition();
    int first = 0;
    for (const Element *other = place.previous; other != nullptr; other = other->siblingPosition().previous) {
        const int index = other->siblingPosition().index;
        if (index <= known.checked) {
            break;
        }
        if (match(selector, last - 1, *other, compare, nullptr, &matches) == Match::Yes) {
            first = index;
        }
    }
    known.checked = std::max(known.checked, place.index - 1);
    known.first = known.first == 0 ? first : known.first;
    return known.first != 0 && known.first < place.index ? Match::Yes : Match::NoSibling;
}

Match match(const QList<SelectorPart> &selector, qsizetype last, const Element &element, Compare compare,
            const Element *scope, SiblingMatches *known)
{
    const SelectorPart &part = selector.at(last);
    if (!matchesPart(part, element, compare, scope, known)) {
        return Match::NotHere;
    }
    if (last == 0) {
        return Match::Yes;
    }
    if (part.combinator == Combinator::LaterSibling && known != nullptr && scope == nullptr
        && element.parent != nullptr) {
        return matchLaterSibling(selector, last, element, compare, *known);
    }
    const bool isSibling = part.combinator == Combinator::NextSibling || part.combinator == Combinator::LaterSibling;
    const bool onlyNearest = part.combinator == Combinator::Child || part.combinator == Combinator::NextSibling;
    const auto next = [isSibling](const Element &from) {
        return !isSibling ? from.parent : from.parent != nullptr ? from.siblingPosition().previous : nullptr;
    };
    for (const Element *other = next(element); other != nullptr; other = next(*other)) {
        const Match result = match(selector, last - 1, *other, compare, scope, known);
        if (result == Match::Yes || result == Match::Nowhere || (isSibling && result == Match::NoSibling)) {
            return result;
        }
        if (onlyNearest) {
            return Match::NotHere;
        }
    }
    return isSibling ? Match::NoSibling : Match::Nowhere;
}

template<typename Test> bool isAnyInside(const Element &element, const Test &test)
{
    return std::ranges::any_of(element.children, [&test](const auto &child) {
        return !child->isText() && (test(*child) || isAnyInside(*child, test));
    });
}

bool hasInside(const Selector &wanted, const Element &element, Compare compare)
{
    const auto isIt = [&](const Element &other) { return matchesSelector(wanted, other, compare, &element); };
    // After the element that has something.
    constexpr qsizetype first = 1;
    const Combinator combinator = wanted.parts.at(first).combinator;
    const bool isOnlyPart = wanted.parts.size() == first + 1;
    if (combinator == Combinator::Descendant || (combinator == Combinator::Child && !isOnlyPart)) {
        return isAnyInside(element, isIt);
    }
    if (combinator == Combinator::Child) {
        return std::ranges::any_of(element.children,
                                   [&isIt](const auto &child) { return !child->isText() && isIt(*child); });
    }
    if (element.parent == nullptr) {
        return false;
    }
    const auto &siblings = element.parent->children;
    // Texts between the elements can only move it further back.
    const auto likely = siblings.begin() + (element.siblingPosition().index - 1);
    auto next = std::ranges::find(likely, siblings.end(), &element, [](const auto &sibling) { return sibling.get(); });
    for (++next; next != siblings.end(); ++next) {
        if ((*next)->isText()) {
            continue;
        }
        if (isIt(**next) || (!isOnlyPart && isAnyInside(**next, isIt))) {
            return true;
        }
        if (isOnlyPart && combinator == Combinator::NextSibling) {
            return false;
        }
    }
    return false;
}

} // namespace

std::expected<std::vector<Selector>, QString> parseSelectors(const QString &text, bool allowsGeneratedBox,
                                                             const ParentSelectors &parent)
{
    return SelectorParser(text, allowsGeneratedBox, parent, 0, SelectorParser::Place::Rule).readList();
}

bool hasInside(const NestedSelectors &wanted, const Element &element, Compare compare)
{
    return std::ranges::any_of(*wanted.selectors, [&element, compare](const Selector &selector) {
        return hasInside(selector, element, compare);
    });
}

bool matchesElement(const SelectorPart &part, const Element &element)
{
    const auto hasClass = [&element](const QString &name) { return element.classes.contains(name); };
    const auto passes = [&element](const AttributeTest &test) { return hasAttribute(element, test); };
    return (part.tag.isEmpty() || part.tag == element.tag) && (part.id.isEmpty() || part.id == element.id)
        && std::ranges::all_of(part.classes, hasClass) && std::ranges::all_of(part.attributes, passes);
}

bool matchesPart(const SelectorPart &part, const Element &element, Compare compare, const Element *scope,
                 SiblingMatches *known)
{
    if (part.isScope) {
        return &element == scope;
    }
    if (part.isRoot && element.tag != u"screen") {
        return false;
    }
    const bool isInStates = compare == Compare::AllButStates || (part.states & ~element.states) == States();
    const auto counts = [&element](const ChildTest &test) { return matchesChildTest(test, element); };
    if (!isInStates || !matchesElement(part, element) || (part.isEmpty && !hasNoContent(element))
        || !std::ranges::all_of(part.childTests, counts)) {
        return false;
    }
    return std::ranges::all_of(part.nested, [&](const NestedSelectors &nested) {
        if (compare == Compare::AllButStates && nested.dependsOnStates) {
            return true;
        }
        if (nested.kind == NestedSelectors::Kind::Inside) {
            return hasInside(nested, element, compare);
        }
        const bool isAny = std::ranges::any_of(*nested.selectors, [&](const Selector &selector) {
            return matchesSelector(selector, element, compare, scope, known);
        });
        return isAny != (nested.kind == NestedSelectors::Kind::None);
    });
}

bool matchesSelector(const Selector &selector, const Element &element, Compare compare, const Element *scope,
                     SiblingMatches *known)
{
    return match(selector.parts, selector.parts.size() - 1, element, compare, scope, known) == Match::Yes;
}

} // namespace ao::ui
