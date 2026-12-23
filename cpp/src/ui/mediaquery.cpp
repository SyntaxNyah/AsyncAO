#include "ui/mediaquery.h"

#include "ui/values.h"

#include <QHash>
#include <QRegularExpression>

#include <algorithm>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Brackets inside brackets are read by a call inside the call before it, and the stack has an end.
constexpr int deepestBrackets = 16;
// In a media query, em is the size that the browser starts with.
constexpr double mediaFontSize = 16;

using Kind = MediaQuery::Kind;
using Comparison = MediaQuery::Comparison;

// Reads one question, without its brackets.
using QuestionReader = std::function<std::optional<MediaQuery>(const QString &text)>;

std::optional<MediaQuery> readCondition(QStringView text, const QuestionReader &readQuestion, int depth);

// The position after the bracket that closes the one at the start.
qsizetype afterBrackets(QStringView text, qsizetype start)
{
    int depth = 0;
    QChar quote;
    for (qsizetype i = start; i < text.size(); ++i) {
        const QChar c = text.at(i);
        if (!quote.isNull()) {
            quote = c == quote ? QChar() : quote;
        } else if (c == u'"' || c == u'\'') {
            quote = c;
        } else if (c == u'(') {
            ++depth;
        } else if (c == u')' && --depth == 0) {
            return i + 1;
        }
    }
    return -1;
}

// "(...)" or a function such as "selector(...)"; the text is left with what follows it.
std::optional<MediaQuery> readTerm(QStringView &text, const QuestionReader &readQuestion, int depth)
{
    const auto open = text.indexOf(u'(');
    const bool isFunction = open > 0 && text.first(open) == u"selector";
    if (open < 0 || (open > 0 && !isFunction) || depth > deepestBrackets) {
        return std::nullopt;
    }
    const auto end = afterBrackets(text, open);
    if (end < 0) {
        return std::nullopt;
    }
    const QStringView whole = text.first(end);
    const QStringView inside = whole.sliced(open + 1).chopped(1).trimmed();
    text = text.sliced(end).trimmed();
    if (isFunction) {
        return readQuestion(whole.toString());
    }
    if (inside.startsWith(u'(') || inside.startsWith(u"not ") || inside.startsWith(u"not(")) {
        return readCondition(inside, readQuestion, depth + 1);
    }
    return readQuestion(inside.toString());
}

// The word at the start, when space or a bracket follows it; the text is left with what follows.
bool takeWord(QStringView &text, QStringView word)
{
    const bool isThere = text.startsWith(word, Qt::CaseInsensitive) && text.size() > word.size()
        && (text.at(word.size()).isSpace() || text.at(word.size()) == u'(');
    if (isThere) {
        text = text.sliced(word.size()).trimmed();
    }
    return isThere;
}

std::optional<MediaQuery> readCondition(QStringView text, const QuestionReader &readQuestion, int depth)
{
    text = text.trimmed();
    if (takeWord(text, u"not")) {
        auto term = readTerm(text, readQuestion, depth);
        if (!term || !text.isEmpty()) {
            return std::nullopt;
        }
        return MediaQuery{.kind = Kind::Not, .comparison = {}, .value = 0, .parts = {std::move(*term)}};
    }
    MediaQuery joined{.kind = Kind::All, .comparison = {}, .value = 0, .parts = {}};
    while (true) {
        auto term = readTerm(text, readQuestion, depth);
        if (!term) {
            return std::nullopt;
        }
        joined.parts.push_back(std::move(*term));
        if (text.isEmpty()) {
            return joined;
        }
        const Kind kind = takeWord(text, u"and") ? Kind::All : takeWord(text, u"or") ? Kind::Any : Kind::Never;
        // "and" and "or" cannot be mixed without brackets.
        if (kind == Kind::Never || (joined.parts.size() > 1 && kind != joined.kind)) {
            return std::nullopt;
        }
        joined.kind = kind;
    }
}

MediaQuery question(Kind kind, Comparison comparison, double value)
{
    return {.kind = kind, .comparison = comparison, .value = value, .parts = {}};
}

std::optional<double> readSize(const QString &text)
{
    const auto length
        = readLength(text, {.fontSize = mediaFontSize, .rootFontSize = mediaFontSize, .viewport = QSizeF()});
    const bool isFixed = length && length->isFixed() && !text.contains(u'v');
    return isFixed ? std::optional(length->pixels) : std::nullopt;
}

std::optional<Kind> sizeKind(const QString &name)
{
    if (name == u"width") {
        return Kind::Width;
    }
    return name == u"height" ? std::optional(Kind::Height) : std::nullopt;
}

// "width >= 700px", "700px < width" and "400px < width <= 700px".
std::optional<MediaQuery> readRange(const QString &text)
{
    static const QRegularExpression pattern(
        u"^([^<>=]+?)\\s*([<>]=?|=)\\s*([^<>=]+?)(?:\\s*([<>]=?)\\s*([^<>=]+))?$"_s);
    const QRegularExpressionMatch match = pattern.match(text);
    if (!match.hasMatch()) {
        return std::nullopt;
    }
    static const QHash<QString, Comparison> comparisons{{u"<"_s, Comparison::Less},
                                                        {u"<="_s, Comparison::LessOrEqual},
                                                        {u"="_s, Comparison::Equal},
                                                        {u">="_s, Comparison::GreaterOrEqual},
                                                        {u">"_s, Comparison::Greater}};
    static const QHash<QString, QString> turned{
        {u"<"_s, u">"_s}, {u"<="_s, u">="_s}, {u"="_s, u"="_s}, {u">="_s, u"<="_s}, {u">"_s, u"<"_s}};
    constexpr int leftGroup = 1;
    constexpr int firstGroup = 2;
    constexpr int middleGroup = 3;
    constexpr int secondGroup = 4;
    constexpr int rightGroup = 5;
    const QString left = match.captured(leftGroup);
    const QString middle = match.captured(middleGroup);
    const QString first = match.captured(firstGroup);
    if (!match.hasCaptured(secondGroup)) {
        const bool isNameFirst = sizeKind(left).has_value();
        const auto kind = sizeKind(isNameFirst ? left : middle);
        const auto value = readSize(isNameFirst ? middle : left);
        if (!kind || !value) {
            return std::nullopt;
        }
        return question(*kind, comparisons.value(isNameFirst ? first : turned.value(first)), *value);
    }
    const QString second = match.captured(secondGroup);
    const auto kind = sizeKind(middle);
    const auto low = readSize(left);
    const auto high = readSize(match.captured(rightGroup));
    // Both point the same way.
    if (!kind || !low || !high || first == u"=" || first.front() != second.front()) {
        return std::nullopt;
    }
    return MediaQuery{.kind = Kind::All,
                      .comparison = {},
                      .value = 0,
                      .parts = {question(*kind, comparisons.value(turned.value(first)), *low),
                                question(*kind, comparisons.value(second), *high)}};
}

// "max-width: 700px", "orientation: portrait", or a name alone.
std::optional<MediaQuery> readFeature(const QString &text)
{
    const auto colon = text.indexOf(u':');
    if (colon < 0) {
        if (const auto kind = sizeKind(text)) {
            return question(*kind, Comparison::Greater, 0);
        }
        if (text == u"orientation" || text == u"prefers-color-scheme") {
            return question(Kind::Always, Comparison::Equal, 0);
        }
        if (text == u"prefers-reduced-motion") {
            return question(Kind::ReducedMotion, Comparison::Equal, 1);
        }
        return readRange(text);
    }
    const QString name = text.first(colon).trimmed();
    const QString value = text.sliced(colon + 1).trimmed();
    struct Choice
    {
        QString name;
        QString value;
        Kind kind;
        double number;
    };
    static const QList<Choice> choices{
        {.name = u"orientation"_s, .value = u"portrait"_s, .kind = Kind::Landscape, .number = 0},
        {.name = u"orientation"_s, .value = u"landscape"_s, .kind = Kind::Landscape, .number = 1},
        {.name = u"prefers-color-scheme"_s, .value = u"light"_s, .kind = Kind::Dark, .number = 0},
        {.name = u"prefers-color-scheme"_s, .value = u"dark"_s, .kind = Kind::Dark, .number = 1},
        {.name = u"prefers-reduced-motion"_s, .value = u"no-preference"_s, .kind = Kind::ReducedMotion, .number = 0},
        {.name = u"prefers-reduced-motion"_s, .value = u"reduce"_s, .kind = Kind::ReducedMotion, .number = 1},
    };
    for (const Choice &choice : choices) {
        if (choice.name == name && choice.value == value) {
            return question(choice.kind, Comparison::Equal, choice.number);
        }
    }
    const bool isMinimum = name.startsWith(u"min-");
    const bool isMaximum = name.startsWith(u"max-");
    constexpr qsizetype prefixLength = 4;
    const auto kind = sizeKind(isMinimum || isMaximum ? name.sliced(prefixLength) : name);
    const auto size = readSize(value);
    if (!kind || !size) {
        return std::nullopt;
    }
    const Comparison comparison = isMinimum ? Comparison::GreaterOrEqual
        : isMaximum                         ? Comparison::LessOrEqual
                                            : Comparison::Equal;
    return question(*kind, comparison, *size);
}

// "screen and (...)", "not print" or a condition.
std::optional<MediaQuery> readOneQuery(QStringView text)
{
    text = text.trimmed();
    if (text.startsWith(u'(')) {
        return readCondition(text, readFeature, 0);
    }
    QStringView rest = text;
    const bool isNegated = takeWord(rest, u"not");
    if (isNegated && rest.startsWith(u'(')) {
        return readCondition(text, readFeature, 0);
    }
    if (!isNegated) {
        (void)takeWord(rest, u"only");
    }
    const auto space = std::ranges::find_if(rest, [](QChar c) { return c.isSpace(); }) - rest.begin();
    const QString type = rest.first(space).toString().toLower();
    rest = rest.sliced(space).trimmed();
    if (type != u"all" && type != u"screen" && type != u"print") {
        return std::nullopt;
    }
    MediaQuery query = question(type == u"print" ? Kind::Never : Kind::Always, Comparison::Equal, 0);
    if (!rest.isEmpty()) {
        if (!takeWord(rest, u"and")) {
            return std::nullopt;
        }
        auto condition = readCondition(rest, readFeature, 0);
        if (!condition || condition->kind == Kind::Any) {
            return std::nullopt;
        }
        query = {.kind = Kind::All, .comparison = {}, .value = 0, .parts = {query, std::move(*condition)}};
    }
    if (!isNegated) {
        return query;
    }
    return MediaQuery{.kind = Kind::Not, .comparison = {}, .value = 0, .parts = {std::move(query)}};
}

} // namespace

bool MediaQuery::asksFor(std::initializer_list<Kind> kinds) const
{
    return std::ranges::contains(kinds, kind)
        || std::ranges::any_of(parts, [kinds](const MediaQuery &part) { return part.asksFor(kinds); });
}

std::optional<MediaQuery> readContainerQuery(const QString &text)
{
    auto query = readCondition(text, readFeature, 0);
    const bool asksForMore = query && query->asksFor({Kind::Dark, Kind::ReducedMotion});
    return asksForMore ? std::nullopt : query;
}

bool MediaQuery::matches(const MediaEnvironment &environment) const
{
    const auto partMatches = [&environment](const MediaQuery &part) { return part.matches(environment); };
    double actual = 0;
    switch (kind) {
    case Kind::Never:
        return false;
    case Kind::Always:
        return true;
    case Kind::Not:
        return !partMatches(parts.front());
    case Kind::All:
        return std::ranges::all_of(parts, partMatches);
    case Kind::Any:
        return std::ranges::any_of(parts, partMatches);
    case Kind::Width:
        actual = environment.viewport.width();
        break;
    case Kind::Height:
        actual = environment.viewport.height();
        break;
    case Kind::Landscape:
        actual = environment.viewport.width() > environment.viewport.height() ? 1 : 0;
        break;
    case Kind::Dark:
        actual = environment.isDark ? 1 : 0;
        break;
    case Kind::ReducedMotion:
        actual = environment.prefersReducedMotion ? 1 : 0;
        break;
    }
    switch (comparison) {
    case Comparison::Less:
        return actual < value;
    case Comparison::LessOrEqual:
        return actual <= value;
    case Comparison::Equal:
        return actual == value;
    case Comparison::GreaterOrEqual:
        return actual >= value;
    case Comparison::Greater:
        return actual > value;
    }
    return false;
}

std::optional<MediaQuery> readMediaQuery(const QString &text)
{
    MediaQuery any{.kind = Kind::Any, .comparison = {}, .value = 0, .parts = {}};
    const QStringList queries = splitValue(text, u',');
    for (const QString &each : queries) {
        auto query = readOneQuery(each);
        if (!query) {
            return std::nullopt;
        }
        any.parts.push_back(std::move(*query));
    }
    if (any.parts.empty()) {
        return std::nullopt;
    }
    return any;
}

std::optional<bool> readSupports(const QString &text, const std::function<bool(const QString &question)> &isSupported)
{
    const auto readQuestion = [&isSupported](const QString &each) {
        return std::optional(question(isSupported(each) ? Kind::Always : Kind::Never, Comparison::Equal, 0));
    };
    const auto condition = readCondition(text, readQuestion, 0);
    return condition ? std::optional(condition->matches({})) : std::nullopt;
}

} // namespace ao::ui
