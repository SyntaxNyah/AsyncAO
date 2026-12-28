// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/formats.h"

#include <QCoreApplication>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

#include <algorithm>
#include <array>

namespace ao::media {

using namespace Qt::StringLiterals;

namespace {

struct GroupName
{
    QLatin1StringView name;
    Group group = Group::Exact;
};

constexpr std::array groupNames{
    GroupName{.name = "charicon_extensions"_L1, .group = Group::CharacterIcon},
    GroupName{.name = "emote_extensions"_L1, .group = Group::Sprite},
    GroupName{.name = "emotions_extensions"_L1, .group = Group::EmoteButton},
    GroupName{.name = "background_extensions"_L1, .group = Group::Background},
    GroupName{.name = "sfx_extensions"_L1, .group = Group::Sound},
    GroupName{.name = "blips_extensions"_L1, .group = Group::Blip},
};

constexpr bool isSound(Group group)
{
    return group == Group::Sound || group == Group::Blip;
}

QStringList formatsFrom(const QJsonArray &list, Group group)
{
    const QStringList known = everyFormat(group);
    QStringList formats;
    for (const auto entry : list) {
        QString format = entry.toString().trimmed().toLower();
        // webAO tells still and animated files apart with .webp.static and .webp.animated; both are named .webp.
        if (format.startsWith(u".webp.")) {
            format = u".webp"_s;
        }
        if (known.contains(format) && !formats.contains(format)) {
            formats.append(format);
        }
    }
    return formats;
}

} // namespace

std::expected<FormatLists, QString> parseFormatLists(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isObject()) {
        return std::unexpected(QCoreApplication::translate("Media", "The list of formats cannot be read."));
    }
    const QJsonObject object = document.object();
    FormatLists lists;
    for (const GroupName &row : groupNames) {
        const QStringList formats = formatsFrom(object.value(row.name).toArray(), row.group);
        if (!formats.isEmpty()) {
            lists.insert(row.group, formats);
        }
    }
    return lists;
}

QStringList everyFormat(Group group)
{
    if (group == Group::Exact) {
        return {QString()};
    }
    if (isSound(group)) {
        return {u".opus"_s, u".ogg"_s, u".mp3"_s, u".wav"_s};
    }
    return {u".webp"_s, u".png"_s, u".apng"_s, u".gif"_s, u".jpg"_s, u".jpeg"_s};
}

QStringList Formats::of(Group group) const
{
    if (const auto list = m_lists.constFind(group); list != m_lists.constEnd()) {
        return *list;
    }
    QStringList formats = everyFormat(group);
    if (const auto found = m_found.constFind(group); found != m_found.constEnd()) {
        std::ranges::stable_sort(formats, std::ranges::greater{},
                                 [&found](const QString &format) { return found->value(format); });
    }
    return formats;
}

} // namespace ao::media
