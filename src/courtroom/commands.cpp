// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/commands.h"

#include <QCoreApplication>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

#include <algorithm>
#include <iterator>
#include <optional>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

constexpr qsizetype mostCommands = 1024;
constexpr qsizetype mostValues = 512;
constexpr QChar slash = u'/';
constexpr QChar space = u' ';
constexpr QLatin1StringView choiceType{"choice"};
constexpr QLatin1StringView yesNoType{"yes_no"};
constexpr QLatin1StringView personType{"person"};

QStringList textsOf(const QJsonValue &value)
{
    QStringList texts;
    const QJsonArray entries = value.toArray();
    std::ranges::transform(entries, std::back_inserter(texts),
                           [](const QJsonValue &entry) { return entry.toString(); });
    return texts;
}

CommandArgument readArgument(const QJsonObject &object)
{
    return {.name = object.value(u"name").toString(),
            .type = object.value(u"type").toString(),
            .description = object.value(u"description").toString(),
            .usual = object.value(u"default").toString(),
            .isOptional = object.value(u"optional").toBool(),
            .takesRest = object.value(u"rest").toBool(),
            .isSecret = object.value(u"secret").toBool(),
            .separator = object.value(u"separator").toString(),
            .choices = textsOf(object.value(u"choices")),
            .meanings = textsOf(object.value(u"meanings")),
            .list = object.value(u"list").toString()};
}

CommandForm readForm(const QJsonObject &object)
{
    CommandForm form{.usage = object.value(u"usage").toString(),
                     .description = object.value(u"description").toString(),
                     .arguments = {}};
    const QJsonArray arguments = object.value(u"arguments").toArray();
    for (const auto &argument : arguments) {
        form.arguments.append(readArgument(argument.toObject()));
    }
    return form;
}

Command readCommand(const QJsonObject &object)
{
    Command command{.name = object.value(u"name").toString(),
                    .aliases = textsOf(object.value(u"aliases")),
                    .description = object.value(u"description").toString(),
                    .forms = {},
                    .group = object.value(u"group").toString(),
                    .section = object.value(u"section").toString(),
                    .icon = object.value(u"icon").toString()};
    const QJsonArray forms = object.value(u"forms").toArray();
    for (const auto &form : forms) {
        command.forms.append(readForm(form.toObject()));
    }
    return command;
}

// The words for each argument, with the one that is still being written last.
QStringList splitArguments(const CommandForm &form, QStringView rest)
{
    QStringList typed;
    while (true) {
        while (rest.startsWith(space)) {
            rest = rest.sliced(1);
        }
        const qsizetype end = rest.indexOf(space);
        const bool takesRest = typed.size() == form.arguments.size() - 1 && form.arguments.at(typed.size()).takesRest;
        if (end < 0 || takesRest) {
            typed.append(rest.toString());
            return typed;
        }
        typed.append(rest.first(end).toString());
        rest = rest.sliced(end + 1);
    }
}

// Whether that can become this form; the last word is still being written.
bool fits(const CommandForm &form, const QStringList &typed)
{
    if (form.arguments.isEmpty()) {
        // Then the server has not described them.
        return form.usage.contains(space);
    }
    if (typed.size() > form.arguments.size()) {
        return false;
    }
    for (qsizetype i = 0; i < typed.size() - 1; ++i) {
        const CommandArgument &argument = form.arguments.at(i);
        if (argument.type != choiceType) {
            continue;
        }
        const auto [given, current] = argument.read(typed.at(i));
        const bool areChoices = std::ranges::all_of(given + QStringList{current}, [&argument](const QString &value) {
            return argument.choices.contains(value, Qt::CaseInsensitive);
        });
        if (!areChoices) {
            return false;
        }
    }
    return true;
}

QString tr(const char *text)
{
    return QCoreApplication::translate("Commands", text);
}

QString explain(const CommandForm &form, const CommandArgument *argument, const QString &command)
{
    if (argument == nullptr) {
        return form.description.isEmpty() ? command : form.description;
    }
    QString text = argument->name;
    if (!argument->description.isEmpty()) {
        text += u": "_s + argument->description;
    }
    if (!argument->usual.isEmpty()) {
        text += space + tr("(%1 if left out)").arg(argument->usual);
    } else if (argument->isOptional) {
        text += space + tr("(can be left out)");
    }
    return text;
}

} // namespace

CommandArgument::Typed CommandArgument::read(const QString &typed) const
{
    if (separator.isEmpty()) {
        return {.given = {}, .current = typed};
    }
    QStringList parts = typed.split(separator);
    QString current = parts.takeLast();
    while (current.startsWith(space)) {
        current.removeFirst();
    }
    QStringList given;
    for (const QString &part : std::as_const(parts)) {
        if (const QString value = part.trimmed(); !value.isEmpty()) {
            given.append(value);
        }
    }
    return {.given = given, .current = current};
}

bool CommandArgument::isPicked() const
{
    return separator.isEmpty() && (type == choiceType || type == yesNoType);
}

std::expected<QString, QString> CommandForm::line(const QString &command, const QStringList &typed) const
{
    QString line = slash + command;
    std::optional<QString> skipped;
    for (qsizetype i = 0; i < arguments.size(); ++i) {
        const CommandArgument &argument = arguments.at(i);
        const QString value = typed.value(i).trimmed();
        if (value.isEmpty()) {
            if (!argument.isOptional) {
                return std::unexpected(argument.name);
            }
            skipped = skipped.value_or(argument.name);
        } else if (skipped) {
            // The server tells arguments apart by their place.
            return std::unexpected(*skipped);
        } else {
            line += space + value;
        }
    }
    return line;
}

CommandList::CommandList(const QStringList &entries)
{
    const QStringList read = entries.first(std::min(entries.size(), mostCommands));
    for (const QString &entry : read) {
        const Command command = readCommand(QJsonDocument::fromJson(entry.toUtf8()).object());
        if (command.name.isEmpty()) {
            continue;
        }
        m_commands.append(command);
        if (!m_groups.contains(command.group)) {
            m_groups.append(command.group);
        }
    }
    std::ranges::sort(m_commands, {}, &Command::name);
}

const Command *CommandList::find(const QString &name) const
{
    const auto found = std::ranges::find_if(m_commands, [&name](const Command &command) {
        return command.name.compare(name, Qt::CaseInsensitive) == 0
            || command.aliases.contains(name, Qt::CaseInsensitive);
    });
    return found != m_commands.end() ? &*found : nullptr;
}

QList<CommandHint> CommandList::nameHints(const QString &start) const
{
    QList<CommandHint> hints;
    for (const Command &command : m_commands) {
        const auto fitting = [&start](const QString &name) { return name.startsWith(start, Qt::CaseInsensitive); };
        const auto alias = std::ranges::find_if(command.aliases, fitting);
        if (!fitting(command.name) && alias == command.aliases.end()) {
            continue;
        }
        const QString name = slash + (fitting(command.name) ? command.name : *alias);
        hints.append({.line = name + space, .text = name, .detail = command.description});
    }
    return hints;
}

QList<CommandHint> CommandList::hints(const QString &line, const Known &known) const
{
    if (!line.startsWith(slash) || m_commands.isEmpty()) {
        return {};
    }
    const qsizetype nameEnd = line.indexOf(space);
    if (nameEnd < 0) {
        return nameHints(line.sliced(1));
    }
    const Command *command = find(line.sliced(1, nameEnd - 1));
    if (command == nullptr) {
        return {};
    }
    const QStringView rest = QStringView(line).sliced(nameEnd + 1);
    QList<CommandForm> forms;
    std::ranges::copy_if(command->forms, std::back_inserter(forms),
                         [rest](const CommandForm &form) { return fits(form, splitArguments(form, rest)); });
    // With none left, all of them say what would fit.
    if (forms.isEmpty()) {
        forms = command->forms;
    }

    QList<CommandHint> values;
    QList<CommandHint> usages;
    for (const CommandForm &form : std::as_const(forms)) {
        const QStringList typed = splitArguments(form, rest);
        const CommandArgument *argument
            = typed.size() <= form.arguments.size() ? &form.arguments.at(typed.size() - 1) : nullptr;
        usages.append({.line = {}, .text = form.usage, .detail = explain(form, argument, command->description)});
        if (argument == nullptr) {
            continue;
        }
        const auto [given, current] = argument->read(typed.constLast());
        const QString before = line.chopped(current.size());
        // After a comma another value can follow, and a space goes on.
        const QString after = argument->separator.isEmpty() || argument->separator == space ? u" "_s : QString();
        const QList<CommandValue> fitting = this->values(form, typed, known);
        for (const CommandValue &value : fitting) {
            if (value.text == current && after.isEmpty()) {
                values.prepend({.line = line + argument->separator,
                                .text = value.text + argument->separator,
                                .detail = tr("add another")});
            } else if (value.text != current && !given.contains(value.text)
                       && !std::ranges::contains(values, value.text, &CommandHint::text)) {
                values.append({.line = before + value.text + after, .text = value.text, .detail = value.detail});
            }
        }
    }
    return values + usages;
}

QList<CommandValue> CommandList::values(const CommandForm &form, const QStringList &typed, const Known &known) const
{
    if (typed.isEmpty() || typed.size() > form.arguments.size()) {
        return {};
    }
    const CommandArgument &argument = form.arguments.at(typed.size() - 1);
    QList<CommandValue> allValues;
    for (qsizetype i = 0; i < argument.choices.size(); ++i) {
        allValues.append({.text = argument.choices.at(i), .detail = argument.meanings.value(i)});
    }
    if (argument.type == yesNoType) {
        allValues.append({{.text = u"yes"_s, .detail = {}}, {.text = u"no"_s, .detail = {}}});
    } else if (argument.type == personType) {
        allValues += known(personType);
    } else if (argument.list == u"command") {
        std::ranges::transform(m_commands, std::back_inserter(allValues), [](const Command &command) {
            return CommandValue{.text = command.name, .detail = command.description};
        });
    } else if (!argument.list.isEmpty()) {
        allValues += known(argument.list);
    }

    const QString current = argument.read(typed.constLast()).current;
    QList<CommandValue> first;
    QList<CommandValue> second;
    for (const CommandValue &value : std::as_const(allValues)) {
        if (value.text.startsWith(current, Qt::CaseInsensitive)) {
            first.append(value);
        } else if (value.text.contains(current, Qt::CaseInsensitive)
                   || value.detail.contains(current, Qt::CaseInsensitive)) {
            second.append(value);
        }
    }
    first += second;
    first.resize(std::min(first.size(), mostValues));
    return first;
}

} // namespace ao::courtroom
