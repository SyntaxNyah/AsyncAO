// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/knownvalues.h"

#include <algorithm>
#include <iterator>

namespace ao::app {

using namespace Qt::StringLiterals;

QString iconName(const QString &given)
{
    const bool isName = std::ranges::all_of(given, [](QChar letter) { return letter.isLetterOrNumber(); });
    return isName ? given.toLower() : QString();
}

QList<courtroom::CommandValue> knownValues(const Room &room, const QString &list)
{
    QList<courtroom::CommandValue> values;
    const auto addName = [&values](const QString &name) { values.append({.text = name, .detail = {}}); };
    if (list == u"person") {
        QList<courtroom::PlayerInfo> players = room.players();
        // Those in the player's own area come first.
        const auto ownPlayer = std::ranges::find(players, room.number(), &courtroom::PlayerInfo::id);
        if (ownPlayer != players.end()) {
            std::ranges::stable_partition(players, [area = ownPlayer->areaId](const courtroom::PlayerInfo &player) {
                return player.areaId == area;
            });
        }
        std::ranges::transform(players, std::back_inserter(values), [](const courtroom::PlayerInfo &player) {
            return courtroom::CommandValue{.text = QString::number(player.id),
                                           .detail = u"%1 %2"_s.arg(player.character, player.oocName).trimmed()};
        });
    } else if (list == u"character") {
        std::ranges::for_each(room.characters(), addName);
    } else if (list == u"song") {
        for (const QString &entry : room.musicList()) {
            if (!courtroom::isCategory(entry)) {
                addName(entry);
            }
        }
    }
    return values;
}

} // namespace ao::app
