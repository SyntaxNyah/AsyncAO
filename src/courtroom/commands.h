// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>
#include <QStringList>

#include <expected>
#include <functional>

// The slash commands that a server lets the player use, as Akashi lists them in its CML packet, and the help for
// writing them.
namespace ao::courtroom {

struct CommandArgument
{
    // The values that are complete, and the one that is still being written, which can be empty.
    struct Typed
    {
        QStringList given;
        QString current;
    };

    QString name;
    // "choice", "yes_no" and "person" mean something here; of others only the description shows.
    QString type;
    QString description;
    // What the server takes when it is left out.
    QString usual;
    bool isOptional = false;
    // It takes the rest of the line.
    bool takesRest = false;
    bool isSecret = false;
    // Stands between the values where there can be several; empty where there is one.
    QString separator;
    // All there are for a "choice", and suggestions for other types.
    QStringList choices;
    // What they mean, in the same order; there can be fewer.
    QStringList meanings;
    // Which values the client knows itself, such as "character" or "song"; empty for none.
    QString list;

    [[nodiscard]] Typed read(const QString &typed) const;
    // Nothing else can be meant than one of its values.
    [[nodiscard]] bool isPicked() const;
};

// One way to use a command.
struct CommandForm
{
    QString usage;
    QString description;
    QList<CommandArgument> arguments;

    // The line that runs it, or the name of the argument that is missing.
    [[nodiscard]] std::expected<QString, QString> line(const QString &command, const QStringList &typed) const;
};

struct Command
{
    QString name;
    QStringList aliases;
    QString description;
    QList<CommandForm> forms;
    // Where it belongs when all of them show, and what stands above some groups. Servers can leave both out.
    QString group;
    QString section;
    // What the server calls the picture of the group.
    QString icon;
};

struct CommandValue
{
    QString text;
    QString detail;
    bool operator==(const CommandValue &) const = default;
};

// Something that can come next in the line, or an explanation.
struct CommandHint
{
    // The whole line with it; empty for an explanation.
    QString line;
    QString text;
    QString detail;
};

class CommandList
{
public:
    // What the client knows of "person", "character" and other lists that servers only name.
    using Known = std::function<QList<CommandValue>(const QString &list)>;

    CommandList() = default;
    // One JSON object in each entry. Those that nobody can read are left out.
    explicit CommandList(const QStringList &entries);

    // Sorted by name.
    [[nodiscard]] const QList<Command> &all() const { return m_commands; }
    // In the order of the server; an empty one for commands without a group.
    [[nodiscard]] const QStringList &groups() const { return m_groups; }
    // By its name or another one it has; null when there is none.
    [[nodiscard]] const Command *find(const QString &name) const;

    // What can follow in a line, and after that how its command is used.
    [[nodiscard]] QList<CommandHint> hints(const QString &line, const Known &known) const;
    // For the last of the arguments that are typed so far; what begins like it comes first.
    [[nodiscard]] QList<CommandValue> values(const CommandForm &form, const QStringList &typed,
                                             const Known &known) const;

private:
    [[nodiscard]] QList<CommandHint> nameHints(const QString &start) const;

    QList<Command> m_commands;
    QStringList m_groups;
};

} // namespace ao::courtroom
