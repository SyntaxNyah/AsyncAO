#include "app/handlers.h"

#include "app/action.h"
#include "values/convert.h"

#include <algorithm>
#include <optional>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// Whether one of the names is this one, or can be once the theme has filled it in.
template<typename Value> bool hasName(const QHash<QString, Value> &known, const QString &name)
{
    const qsizetype filled = name.indexOf(u'{');
    if (filled < 0) {
        return known.contains(name);
    }
    const QString start = name.first(filled);
    return std::ranges::any_of(known.keyBegin(), known.keyEnd(),
                               [&start](const QString &candidate) { return candidate.startsWith(start); });
}

} // namespace

Handlers::Handlers(const ui::Screen &screen, QObject *page, Qt::ConnectionType actions) : QObject(page)
{
    connect(&screen, &ui::Screen::actionRequested, this, &Handlers::runAction, actions);
    connect(&screen, &ui::Screen::valueEdited, this, &Handlers::takeValue);
}

void Handlers::onAction(const QString &name, Handler handler)
{
    m_actions.insert(name, std::move(handler));
}

void Handlers::onNumber(const QString &name, std::function<void(int number)> handler)
{
    onAction(name, [handler = std::move(handler)](const QString &argument) {
        if (const std::optional<int> number = values::numberIn(argument)) {
            handler(*number);
        }
    });
}

void Handlers::onValue(const QString &name, Handler handler)
{
    m_values.insert(name, std::move(handler));
}

void Handlers::onValues(const QString &start, PartHandler handler)
{
    m_valueStarts.insert(start, std::move(handler));
}

bool Handlers::knowsAction(const QString &name) const
{
    return hasName(m_actions, name);
}

bool Handlers::knowsValue(const QString &name) const
{
    const auto isStart = [&name](const QString &start) { return name.startsWith(start); };
    return hasName(m_values, name) || std::ranges::any_of(m_valueStarts.keyBegin(), m_valueStarts.keyEnd(), isStart);
}

void Handlers::runAction(const QString &text)
{
    if (m_isLocked()) {
        return;
    }
    const Action action = parseAction(text);
    if (const Handler handler = m_actions.value(action.name)) {
        Q_EMIT starting();
        handler(action.argument);
        Q_EMIT finished();
    }
}

void Handlers::takeValue(const QString &name, const QString &value)
{
    if (m_isLocked()) {
        return;
    }
    if (const Handler handler = m_values.value(name)) {
        Q_EMIT starting();
        handler(value);
        Q_EMIT finished();
        return;
    }
    for (const auto &[start, handler] : m_valueStarts.asKeyValueRange()) {
        if (name.startsWith(start)) {
            Q_EMIT starting();
            handler(name.sliced(start.size()), value);
            Q_EMIT finished();
            return;
        }
    }
}

QStringList unknownNames(const ui::Element &markup, const QList<const Handlers *> &pages)
{
    QStringList unknown;
    const auto check = [&unknown, &pages](const QString &name, bool (Handlers::*knows)(const QString &) const) {
        const bool isKnown
            = std::ranges::any_of(pages, [&name, knows](const Handlers *page) { return (page->*knows)(name); });
        if (!name.isEmpty() && !isKnown && !unknown.contains(name)) {
            unknown.append(name);
        }
    };
    for (const auto &attribute :
         {u"on-click"_s, u"on-double-click"_s, u"on-right-click"_s, u"on-submit"_s, u"on-enter"_s, u"on-leave"_s}) {
        check(parseAction(markup.attributes.value(attribute)).name, &Handlers::knowsAction);
    }
    check(markup.attributes.value(u"bind"_s), &Handlers::knowsValue);
    for (const auto &child : markup.children) {
        unknown.append(unknownNames(*child, pages));
    }
    unknown.removeDuplicates();
    return unknown;
}

bool hasAction(const ui::Element &markup, const QString &name)
{
    return parseAction(markup.attributes.value(u"on-click"_s)).name == name
        || std::ranges::any_of(markup.children, [&name](const auto &child) { return hasAction(*child, name); });
}

bool isWrittenOut(const ui::Element &markup, const QString &action)
{
    for (const auto &[name, value] : markup.attributes.asKeyValueRange()) {
        if (name.startsWith(u"on-") && value == action) {
            return true;
        }
    }
    return std::ranges::any_of(markup.children, [&action](const auto &child) { return isWrittenOut(*child, action); });
}

} // namespace ao::app

#include "moc_handlers.cpp"
