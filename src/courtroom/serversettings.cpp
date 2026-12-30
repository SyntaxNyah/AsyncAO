// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serversettings.h"

#include "values/webaddress.h"

#include <QCoreApplication>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QTime>
#include <QUrl>

#include <algorithm>
#include <cmath>
#include <set>

namespace ao::courtroom {

using namespace Qt::StringLiterals;
using Type = ServerSetting::Type;

namespace {

constexpr qsizetype mostEntries = 512;
constexpr qsizetype mostRows = 64;
constexpr qsizetype mostColumns = 6;
constexpr QChar space = u' ';
constexpr int hexadecimal = 16;
constexpr int colorDigits = 6;
constexpr int mostColor = 0xffffff;
constexpr auto timeFormat = "HH:mm"_L1;

QString tr(const char *text)
{
    return QCoreApplication::translate("ServerSettings", text);
}

Type typeOf(const QString &name)
{
    static const QHash<QString, Type> types{
        {u"long_text"_s, Type::LongText}, {u"yes_no"_s, Type::YesNo},    {u"choice"_s, Type::Choice},
        {u"number"_s, Type::Number},      {u"decimal"_s, Type::Decimal}, {u"time"_s, Type::Time},
        {u"url"_s, Type::WebAddress},     {u"color"_s, Type::Color},     {u"list"_s, Type::List},
        {u"table"_s, Type::Table},
    };
    return types.value(name, Type::Text);
}

QStringList textsOf(const QJsonValue &value)
{
    QStringList texts;
    const QJsonArray entries = value.toArray();
    for (const auto &entry : entries) {
        if (texts.size() == mostEntries) {
            break;
        }
        texts.append(entry.toString());
    }
    return texts;
}

std::optional<double> numberOf(const QJsonValue &value)
{
    return value.isDouble() ? std::optional(value.toDouble()) : std::nullopt;
}

ServerSetting readSetting(const QJsonObject &object)
{
    ServerSetting setting{.name = object.value(u"name").toString(),
                          .title = object.value(u"title").toString(),
                          .group = object.value(u"group").toString(),
                          .icon = object.value(u"icon").toString(),
                          .type = typeOf(object.value(u"type").toString()),
                          .description = object.value(u"description").toString(),
                          .value = object.value(u"value").toString(),
                          .choices = textsOf(object.value(u"choices")),
                          .smallest = numberOf(object.value(u"min")),
                          .largest = numberOf(object.value(u"max")),
                          .isSecret = object.value(u"secret").toBool(),
                          .isSet = object.value(u"is_set").toBool(),
                          .needsRestart = object.value(u"restart").toBool(),
                          .refusal = object.value(u"refusal").toString(),
                          .command = textsOf(object.value(u"command")),
                          .commands = {}};
    if (setting.title.isEmpty()) {
        setting.title = setting.name;
    }
    const QJsonObject commands = object.value(u"commands").toObject();
    for (auto command = commands.begin(); command != commands.end() && setting.commands.size() < mostEntries;
         ++command) {
        setting.commands.insert(command.key(), textsOf(command.value()));
    }
    if (setting.type == Type::Choice) {
        // The server also names those that this player cannot have.
        setting.choices.removeIf(
            [&setting](const QString &choice) { return choice != setting.value && !setting.commandFor(choice); });
        if (!setting.choices.contains(setting.value)) {
            setting.choices.prepend(setting.value);
        }
    }
    return setting;
}

QString textOfCell(const QJsonValue &value)
{
    if (value.isBool()) {
        return value.toBool() ? tr("Yes") : tr("No");
    }
    const QString text = value.toVariant().toString();
    return text.isEmpty() ? u"–"_s : text;
}

QString problemWithNumber(const ServerSetting &setting, const QString &written)
{
    const bool isWhole = setting.type == Type::Number;
    bool isNumber = false;
    const double number = written.toDouble(&isNumber);
    if (isNumber && std::isfinite(number) && (!isWhole || number == std::trunc(number))
        && number >= setting.smallest.value_or(number) && number <= setting.largest.value_or(number)) {
        return {};
    }
    const QString smallest = setting.smallest ? QString::number(*setting.smallest) : QString();
    const QString largest = setting.largest ? QString::number(*setting.largest) : QString();
    const QString kind = isWhole ? tr("a whole number") : tr("a number");
    if (setting.smallest && setting.largest) {
        return tr("It has to be %1 from %2 to %3.").arg(kind, smallest, largest);
    }
    if (setting.smallest) {
        return tr("It has to be %1, %2 or more.").arg(kind, smallest);
    }
    return setting.largest ? tr("It has to be %1, at most %2.").arg(kind, largest) : tr("It has to be %1.").arg(kind);
}

} // namespace

std::optional<QString> ServerSetting::commandFor(const QString &newValue) const
{
    if (!refusal.isEmpty()) {
        return std::nullopt;
    }
    if (const QStringList whole = commands.value(newValue); !whole.isEmpty()) {
        return u'/' + whole.join(space);
    }
    if (command.isEmpty() || newValue.trimmed().isEmpty()) {
        return std::nullopt;
    }
    return u'/' + command.join(space) + space + newValue;
}

QString ServerSetting::written() const
{
    if (type != Type::Color || value.isEmpty()) {
        return value;
    }
    return u"#%1"_s.arg(std::clamp(value.toInt(), 0, mostColor), colorDigits, hexadecimal, '0'_L1);
}

QString ServerSetting::valueOf(const QString &written) const
{
    if (type != Type::Color || written.isEmpty()) {
        return written;
    }
    const QStringView digits = QStringView(written).trimmed().sliced(written.trimmed().startsWith(u'#') ? 1 : 0);
    bool isColor = false;
    const int color = digits.toInt(&isColor, hexadecimal);
    return isColor && digits.size() == colorDigits && color >= 0 ? QString::number(color) : QString();
}

QString ServerSetting::problemWith(const QString &written) const
{
    const QString text = written.trimmed();
    if (text.isEmpty()) {
        return commandFor({}) ? QString() : tr("It cannot be empty.");
    }
    switch (type) {
    case Type::Number:
    case Type::Decimal:
        return problemWithNumber(*this, text);
    case Type::Time:
        return QTime::fromString(text, timeFormat).isValid() ? QString() : tr("It has to be a time like 04:30.");
    case Type::WebAddress:
        return values::isWebPage(QUrl(text, QUrl::StrictMode))
            ? QString()
            : tr("It has to be an address that begins with http:// or https://.");
    case Type::Color:
        return valueOf(text).isEmpty() ? tr("It has to be a color like #ff8800.") : QString();
    default:
        return {};
    }
}

QList<QStringList> ServerSetting::rows() const
{
    if (type != Type::Table) {
        return {};
    }
    const QJsonArray entries = QJsonDocument::fromJson(value.toUtf8()).array();
    const qsizetype count = std::min(entries.size(), mostRows);
    std::set<QString> names;
    for (qsizetype i = 0; i < count; ++i) {
        const QStringList keys = entries.at(i).toObject().keys();
        names.insert(keys.begin(), keys.end());
    }
    QStringList columns(names.begin(), names.end());
    columns.resize(std::min(columns.size(), mostColumns));
    QList<QStringList> rows;
    if (count > 0) {
        QStringList titles;
        for (const QString &column : std::as_const(columns)) {
            titles.append(titleOfChoice(column));
        }
        rows.append(titles);
    }
    for (qsizetype i = 0; i < count; ++i) {
        const QJsonValue entry = entries.at(i);
        QStringList cells;
        if (entry.isObject()) {
            for (const QString &column : std::as_const(columns)) {
                cells.append(textOfCell(entry.toObject().value(column)));
            }
        } else {
            cells.append(textOfCell(entry));
        }
        rows.append(cells);
    }
    return rows;
}

QList<SettingPage> readSettingPages(const QStringList &entries)
{
    QList<SettingPage> pages;
    for (const QString &entry : entries.first(std::min(entries.size(), mostEntries))) {
        const QJsonObject object = QJsonDocument::fromJson(entry.toUtf8()).object();
        const QString id = object.value(u"page").toString();
        if (!id.isEmpty() && !std::ranges::contains(pages, id, &SettingPage::id)) {
            const QString title = object.value(u"title").toString();
            pages.append({.id = id, .title = title.isEmpty() ? id : title, .settings = {}});
        }
    }
    return pages;
}

QList<ServerSetting> readServerSettings(const QStringList &entries)
{
    QList<ServerSetting> settings;
    for (const QString &entry : entries.first(std::min(entries.size(), mostEntries))) {
        const ServerSetting setting = readSetting(QJsonDocument::fromJson(entry.toUtf8()).object());
        if (!setting.name.isEmpty()) {
            settings.append(setting);
        }
    }
    return settings;
}

QString titleOfChoice(const QString &choice)
{
    static const QStringList abbreviations{u"ffa"_s, u"cm"_s, u"rp"_s, u"sql"_s, u"id"_s};
    QStringList words = QString(choice).replace(u'-', u'_').split(u'_', Qt::SkipEmptyParts);
    for (qsizetype i = 0; i < words.size(); ++i) {
        QString &word = words[i];
        if (abbreviations.contains(word)) {
            word = word.toUpper();
        } else if (i == 0) {
            word = word.first(1).toUpper() + word.sliced(1);
        }
    }
    return words.isEmpty() ? choice : words.join(space);
}

} // namespace ao::courtroom
