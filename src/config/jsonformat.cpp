// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "config/jsonformat.h"

#include <QIODevice>
#include <QJsonDocument>
#include <QJsonObject>
#include <QJsonParseError>
#include <QLoggingCategory>
#include <QMap>
#include <QVariant>

namespace ao::config {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcJson, "ao.config.json", QtInfoMsg)

constexpr QChar separator = u'/';

void readObject(const QJsonObject &object, const QString &group, QSettings::SettingsMap &settings)
{
    for (auto entry = object.begin(); entry != object.end(); ++entry) {
        const QString name = group + entry.key();
        const QJsonObject inner = entry->toObject();
        if (inner.isEmpty()) {
            settings.insert(name, entry->toVariant());
        } else {
            readObject(inner, name + separator, settings);
        }
    }
}

bool readJson(QIODevice &device, QSettings::SettingsMap &settings)
{
    const QByteArray content = device.readAll();
    if (content.isEmpty()) {
        return true;
    }
    QJsonParseError error;
    const QJsonDocument document = QJsonDocument::fromJson(content, &error);
    if (!document.isObject()) {
        qCWarning(lcJson) << "the settings cannot be read:" << error.errorString() << "at byte" << error.offset;
        return false;
    }
    readObject(document.object(), {}, settings);
    return true;
}

void insert(QJsonObject &object, const QString &name, const QJsonValue &value)
{
    const qsizetype end = name.indexOf(separator);
    const QString group = name.first(end < 0 ? name.size() : end);
    const QJsonValue existing = object.value(group);
    // Where a value already has the name of the group, the longer name stays in one piece.
    if (end < 0 || !(existing.isUndefined() || existing.isObject())) {
        object.insert(name, value);
        return;
    }
    QJsonObject inner = existing.toObject();
    insert(inner, name.sliced(end + 1), value);
    object.insert(group, inner);
}

bool writeJson(QIODevice &device, const QSettings::SettingsMap &settings)
{
    QJsonObject object;
    for (const auto &[name, value] : settings.asKeyValueRange()) {
        insert(object, name, QJsonValue::fromVariant(value));
    }
    const QByteArray content = QJsonDocument(object).toJson();
    return device.write(content) == content.size();
}

} // namespace

QSettings::Format jsonFormat()
{
    static const QSettings::Format format = QSettings::registerFormat(u"json"_s, readJson, writeJson);
    return format;
}

} // namespace ao::config
