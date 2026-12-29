// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/handlers.h"

#include "values/convert.h"

#include <QLoggingCategory>

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcTheme, "ao.app.theme", QtInfoMsg)

std::optional<QString> read(const ui::Argument &argument, const Handlers::AllowedLists &offers)
{
    const std::optional<QString> entry = argument.entryOf(offers);
    return entry ? entry : argument.text();
}

void refuse(const QString &name)
{
    qCWarning(lcTheme).noquote() << name << "does not take what the theme gives it";
}

} // namespace

Handlers::Handlers(const ui::Screen &screen, QObject *page, Qt::ConnectionType actions)
    : QObject(page), m_screen(screen)
{
    connect(&screen, &ui::Screen::actionRequested, this, &Handlers::runAction, actions);
    connect(&screen, &ui::Screen::valueEdited, this, &Handlers::runValue);
}

void Handlers::onAction(const QString &name, const AllowedLists &offers, Handler handler)
{
    m_actions.insert(name,
                     {.read = [offers](const ui::Argument &argument) { return read(argument, offers); },
                      .handler = std::move(handler)});
}

void Handlers::onMessage(const QString &name, Handler handler)
{
    m_actions.insert(name, {.read = &ui::Argument::playerText, .handler = std::move(handler)});
}

void Handlers::onNumber(const QString &name, const AllowedLists &offers, NumberHandler handler)
{
    onAction(name, offers, [handler = std::move(handler)](const QString &argument) {
        if (const std::optional<int> number = values::numberIn(argument)) {
            handler(*number);
        }
    });
}

void Handlers::onValue(const QString &name, const AllowedLists &offers, Handler handler)
{
    m_values.insert(
        name, {.offers = offers, .handler = [handler = std::move(handler)](const QString &, const QString &value) {
                   handler(value);
               }});
}

void Handlers::onValues(const QString &start, const AllowedLists &offers, PartHandler handler)
{
    m_valueStarts.insert(start, {.offers = offers, .handler = std::move(handler)});
}

void Handlers::onPreview(const ui::AllowedList &offer, const PreviewHandler &handler)
{
    connect(&m_screen, &ui::Screen::pointedAt, this, [this, offer, handler](const ui::Argument &preview) {
        if (!m_isLocked()) {
            handler(preview.entryOf({offer}));
        }
    });
}

bool Handlers::knowsValue(const QString &name) const
{
    const QString start = name.section(u'{', 0, 0);
    return m_values.contains(name)
        || (start != name
            && std::ranges::any_of(m_values.keyBegin(), m_values.keyEnd(),
                                   [&start](const QString &known) { return known.startsWith(start); }))
        || std::ranges::any_of(m_valueStarts.keyBegin(), m_valueStarts.keyEnd(),
                               [&name](const QString &known) { return name.startsWith(known); });
}

void Handlers::runAction(const ui::Request &request)
{
    const auto action = m_actions.constFind(request.name());
    if (m_isLocked() || action == m_actions.cend()) {
        return;
    }
    const std::optional<QString> argument = action->read(request.argument());
    if (!argument) {
        refuse(request.name());
        return;
    }
    // It can be replaced while it runs.
    const Handler handler = action->handler;
    Q_EMIT starting();
    handler(*argument);
    Q_EMIT finished();
}

void Handlers::runValue(const QString &name, const ui::Argument &value)
{
    if (m_isLocked()) {
        return;
    }
    const auto run = [this, &name, &value](const Value &registered, const QString &part) {
        const std::optional<QString> taken = read(value, registered.offers);
        if (!taken) {
            refuse(name);
            return;
        }
        Q_EMIT starting();
        registered.handler(part, *taken);
        Q_EMIT finished();
    };
    if (const auto found = m_values.constFind(name); found != m_values.cend()) {
        run(Value(*found), name);
        return;
    }
    for (const auto &[start, known] : m_valueStarts.asKeyValueRange()) {
        if (name.startsWith(start)) {
            run(Value(known), name.sliced(start.size()));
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
    for (const auto &attribute : {u"on-click"_s, u"on-double-click"_s, u"on-right-click"_s, u"on-submit"_s}) {
        check(ui::parseAction(markup.attributes.value(attribute)).name, &Handlers::knowsAction);
    }
    if (const QString through = markup.attributes.value(u"scroll-through"_s); !through.isEmpty()) {
        check(through + u".next"_s, &Handlers::knowsAction);
        check(through + u".previous"_s, &Handlers::knowsAction);
    }
    if (!markup.attributes.contains(u"readonly"_s)) {
        check(markup.attributes.value(u"bind"_s), &Handlers::knowsValue);
    }
    for (const auto &child : markup.children) {
        unknown.append(unknownNames(*child, pages));
    }
    unknown.removeDuplicates();
    return unknown;
}

bool hasAction(const ui::Element &markup, const QString &name)
{
    return ui::parseAction(markup.attributes.value(u"on-click"_s)).name == name
        || std::ranges::any_of(markup.children, [&name](const auto &child) { return hasAction(*child, name); });
}

} // namespace ao::app

#include "moc_handlers.cpp"
