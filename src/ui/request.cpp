// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/request.h"

#include <algorithm>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// "p.name" of "{p.name}"; empty for anything else.
QString valueIn(const QString &written)
{
    const bool isOne = written.startsWith(u'{') && written.indexOf(u'}') == written.size() - 1;
    return isOne ? written.sliced(1, written.size() - 2) : QString();
}

// What stands in the theme, before anything was filled in.
QString writtenIn(const Element &element, const QString &attribute)
{
    return element.source != nullptr ? element.source->attributes.value(attribute) : QString();
}

} // namespace

Argument Argument::ofPlayer(const QString &text)
{
    Argument argument;
    argument.m_source = Source::Player;
    argument.m_text = text;
    return argument;
}

std::optional<Argument> Argument::writtenFor(const Element &element, const QString &written)
{
    Argument argument;
    if (!written.contains(u'{')) {
        argument.m_text = written;
        return argument;
    }
    const QString name = valueIn(written);
    for (const RepeatEntry *entry = element.entry.get(); entry != nullptr; entry = entry->around.get()) {
        if (!name.startsWith(entry->prefix)) {
            continue;
        }
        const QString key = name.sliced(entry->prefix.size());
        if (const auto value = entry->values.constFind(key); value != entry->values.cend()) {
            argument.m_source = Source::Entry;
            argument.m_text = *value;
            argument.m_list = entry->list;
            argument.m_key = key;
            return argument;
        }
    }
    return std::nullopt;
}

bool Argument::isAllowed(const QString &written, const QStringList &repeats)
{
    const QString name = valueIn(written);
    return !written.contains(u'{')
        || std::ranges::any_of(repeats, [&name](const QString &repeat) { return name.startsWith(repeat + u'.'); });
}

std::optional<QString> Argument::text() const
{
    return m_source == Source::Entry ? std::nullopt : std::optional(m_text);
}

std::optional<QString> Argument::playerText() const
{
    return m_source == Source::Player || m_text.isEmpty() ? std::optional(m_text) : std::nullopt;
}

std::optional<QString> Argument::entryOf(const QList<AllowedList> &offers) const
{
    const bool isOffered
        = m_source == Source::Entry && std::ranges::any_of(offers, [this](const AllowedList &offer) {
              return offer.key == m_key
                  && (offer.list.endsWith(u'.') ? m_list.startsWith(offer.list) : m_list == offer.list);
          });
    return isOffered ? std::optional(m_text) : std::nullopt;
}

std::optional<Request> Request::writtenFor(const Element &element, const QString &attribute)
{
    const ActionText action = parseAction(writtenIn(element, attribute));
    const std::optional<Argument> argument = Argument::writtenFor(element, action.argument);
    if (action.name.isEmpty() || action.name.contains(u'{') || !argument) {
        return std::nullopt;
    }
    Request request;
    request.m_name = action.name;
    request.m_argument = *argument;
    return request;
}

Request Request::ofPlayer(const QString &action, const QString &text)
{
    const ActionText parts = parseAction(action);
    Request request;
    request.m_name = parts.name;
    request.m_argument = Argument::ofPlayer(parts.argument.isEmpty() ? text : parts.argument);
    return request;
}

ActionText parseAction(const QString &text)
{
    const qsizetype open = text.indexOf(u'(');
    if (open < 0 || !text.endsWith(u')')) {
        return {.name = text, .argument = {}};
    }
    return {.name = text.first(open), .argument = text.sliced(open + 1, text.size() - open - 2)};
}

QString wordFor(const Element &element, const QString &attribute)
{
    const QString written = writtenIn(element, attribute);
    return written.contains(u'{') ? QString() : written;
}

} // namespace ao::ui
