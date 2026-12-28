// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serverstate.h"

#include "values/webaddress.h"

#include <QString>
#include <QStringList>
#include <QUrl>

#include <algorithm>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

QString nameOf(const PlayerInfo &player)
{
    for (const QString &name : {player.showname, player.character, player.oocName}) {
        if (!name.trimmed().isEmpty()) {
            return name;
        }
    }
    return {};
}

std::chrono::milliseconds ServerClock::remaining(Clock::time_point now) const
{
    if (!end) {
        return rest;
    }
    return std::max(std::chrono::milliseconds(0), std::chrono::duration_cast<std::chrono::milliseconds>(*end - now));
}

void ServerClock::applyPacket(const ao2::TI &packet, Clock::time_point now)
{
    const std::chrono::milliseconds time(std::max(0, packet.time));
    switch (packet.command) {
    case ao2::TimerCommand::start:
        end.reset();
        rest = std::chrono::milliseconds(0);
        if (time.count() > 0) {
            end = now + time;
        }
        break;
    case ao2::TimerCommand::pause:
        end.reset();
        rest = time;
        break;
    case ao2::TimerCommand::show:
        isVisible = true;
        break;
    case ao2::TimerCommand::hide:
        isVisible = false;
        break;
    }
}

bool isAudioFile(const QString &name)
{
    static const QStringList endings{u".wav"_s, u".mp3"_s, u".mp4"_s, u".ogg"_s, u".opus"_s};
    return std::ranges::any_of(endings,
                               [&name](const QString &ending) { return name.endsWith(ending, Qt::CaseInsensitive); });
}

AreasAndMusic splitAreasAndMusic(const QList<ao2::SMMusicListItem> &list)
{
    auto firstSong = std::ranges::find_if(list, isAudioFile, &ao2::SMMusicListItem::name);
    // What stands right before the first song is the heading of the first category.
    if (firstSong != list.begin() && firstSong != list.end()) {
        --firstSong;
    }
    AreasAndMusic result;
    std::ranges::transform(list.begin(), firstSong, std::back_inserter(result.areas), &ao2::SMMusicListItem::name);
    std::ranges::transform(firstSong, list.end(), std::back_inserter(result.music), &ao2::SMMusicListItem::name);
    return result;
}

QString songName(const QString &track)
{
    const bool isAddress = values::isWebAddress(track);
    const QString file = isAddress ? QUrl(track).fileName() : track.sliced(track.lastIndexOf(u'/') + 1);
    const qsizetype dot = file.lastIndexOf(u'.');
    return dot < 0 ? file : file.first(dot);
}

bool isCategory(const QString &entry)
{
    return songName(entry) == entry;
}

} // namespace ao::courtroom
