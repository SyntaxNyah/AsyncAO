// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QHash>
#include <QList>
#include <QMetaType>
#include <QString>
#include <QStringList>

#include <optional>

// The settings of a server, its plugins and the area the player is in, as Akashi lists them in its STL packets. They
// are only for looking: a slash command changes them.
namespace ao::courtroom {

struct ServerSetting
{
    // One of a type that is not known here is a text.
    enum class Type {
        Text,
        LongText,
        YesNo,
        Choice,
        Number,
        Decimal,
        Time,
        WebAddress,
        Color,
        List,
        Table,
    };

    QString name;
    QString title;
    // The heading it belongs under; empty for none. The first setting of a group brings its picture.
    QString group;
    QString icon;
    Type type = Type::Text;
    QString description;
    // As the server writes it. Empty for a secret, which only says whether there is one.
    QString value;
    QStringList choices;
    std::optional<double> smallest;
    std::optional<double> largest;
    bool isSecret = false;
    bool isSet = false;
    // A change only counts after the server was started again.
    bool needsRestart = false;
    // Why the player may not change it.
    QString refusal;
    // The words of the command, with the new value after them, and whole commands for single values. The one for an
    // empty value clears the setting.
    QStringList command;
    QHash<QString, QStringList> commands;

    // The slash command that gives it this value, or nothing when the player cannot do that.
    [[nodiscard]] std::optional<QString> commandFor(const QString &newValue) const;
    // The value as the player reads and writes it, and what the server calls that. They differ for colors.
    [[nodiscard]] QString written() const;
    [[nodiscard]] QString valueOf(const QString &written) const;
    // What is wrong with what the player wrote; empty for nothing.
    [[nodiscard]] QString problemWith(const QString &written) const;
    // For a table: the names of its columns, then one list for each row.
    [[nodiscard]] QList<QStringList> rows() const;

    bool operator==(const ServerSetting &) const = default;
};

struct SettingPage
{
    // "area", "server", or "plugin/" and its name.
    QString id;
    QString title;
    QList<ServerSetting> settings;

    bool operator==(const SettingPage &) const = default;
};

// Of what the server sent, those that can be read. The pages have no settings yet.
[[nodiscard]] QList<SettingPage> readSettingPages(const QStringList &entries);
[[nodiscard]] QList<ServerSetting> readServerSettings(const QStringList &entries);

// "hidden_cm" as "Hidden CM".
[[nodiscard]] QString titleOfChoice(const QString &choice);

} // namespace ao::courtroom

Q_DECLARE_METATYPE(ao::courtroom::SettingPage)
