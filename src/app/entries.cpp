// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/entries.h"

#include "values/convert.h"

#include <QCoreApplication>
#include <QStringList>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

QString entryId(int list, qsizetype index)
{
    return u"%1-%2"_s.arg(list).arg(index);
}

std::optional<int> entryIndex(const QString &id, int list)
{
    const bool isOfList = values::numberIn(id.section(u'-', 0, 0)) == list;
    return isOfList ? values::numberIn(id.section(u'-', 1, 1)) : std::nullopt;
}

QString shownName(const courtroom::PlayerInfo &player)
{
    const QString name = courtroom::nameOf(player);
    return name.isEmpty() ? QCoreApplication::translate("Entries", "Player %1").arg(player.id) : name;
}

QString shownName(const Room &room, int player)
{
    const auto found = std::ranges::find(room.players(), player, &courtroom::PlayerInfo::id);
    if (found != room.players().end()) {
        return shownName(*found);
    }
    courtroom::PlayerInfo unknown;
    unknown.id = player;
    return shownName(unknown);
}

QString searchedText(const courtroom::PlayerInfo &player)
{
    return QStringList{QString::number(player.id), player.showname, player.character, player.oocName, player.ipid}.join(
        u' ');
}

ui::Model::Entry playerEntry(const Room &room, const courtroom::PlayerInfo &player)
{
    const QString name = shownName(player);
    const bool hasCharacter = !player.character.isEmpty();
    return {{u"id"_s, QString::number(player.id)},
            {u"name"_s, name},
            {u"initials"_s, (hasCharacter ? player.character : name).left(2)},
            {u"icon"_s, hasCharacter ? room.assets().characterIcon(player.character).toString() : QString()}};
}

} // namespace ao::app
