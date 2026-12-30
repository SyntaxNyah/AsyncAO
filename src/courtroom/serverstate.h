// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>
#include <QStringList>

#include <ao2/packets.h>
#include <array>
#include <chrono>
#include <optional>

// What a server tells about itself, as values that can be handed to other threads.
namespace ao::courtroom {

// The health that both sides begin with.
inline constexpr int highestHealth = 10;

struct Character
{
    QString name;
    QString description;
    bool operator==(const Character &) const = default;
};

struct Area
{
    QString name;
    // Nothing until the server reports it; some never do.
    std::optional<int> playerCount;
    QString status;
    QString caseManager;
    QString lock;
    bool operator==(const Area &) const = default;
};

struct PlayerInfo
{
    int id = 0;
    QString oocName;
    QString character;
    QString showname;
    int areaId = 0;
    // What moderators recognise the player by; empty for everyone else.
    QString ipid;
    bool operator==(const PlayerInfo &) const = default;
};

// What the player is called in lists; empty while nothing is known.
[[nodiscard]] QString nameOf(const PlayerInfo &player);

struct Song
{
    // Empty when the music stops.
    QString track;
    // Who asked for it.
    int characterId = 0;
    QString showname;
    bool loops = false;
    ao2::MusicEffects effects;
    ao2::MusicChannel channel = ao2::MusicChannel::music;
};

// What to call a track: without folder and format, as in AO2-Client.
[[nodiscard]] QString songName(const QString &track);
// What has neither a folder nor a format in the list of music is the heading of a category.
[[nodiscard]] bool isCategory(const QString &entry);
// The song servers know as silence.
inline constexpr QLatin1StringView stopSong{"~stop.mp3"};

struct AreaBackground
{
    QString name;
    // Nothing when the background comes without one. With a position, even an empty one, the stage starts over.
    std::optional<QString> position;
    bool operator==(const AreaBackground &) const = default;
};

// One of the clocks a server can show. It holds when it ends, so that it runs on without more packets.
struct ServerClock
{
    using Clock = std::chrono::steady_clock;

    bool isVisible = false;
    // Set while it runs.
    std::optional<Clock::time_point> end;
    // What is left while it does not.
    std::chrono::milliseconds rest{0};

    [[nodiscard]] std::chrono::milliseconds remaining(Clock::time_point now) const;
    // Does what the server says.
    void applyPacket(const ao2::TI &packet, Clock::time_point now);
};

// AO2-Client has as many.
inline constexpr std::size_t clockCount = 5;
using ServerClocks = std::array<ServerClock, clockCount>;

enum class RemovalKind {
    Kicked,
    Banned,
};

struct AreasAndMusic
{
    QStringList areas;
    QStringList music;
};

// Servers send both in one list, areas first.
[[nodiscard]] AreasAndMusic splitAreasAndMusic(const QList<ao2::SMMusicListItem> &list);
[[nodiscard]] bool isAudioFile(const QString &name);

} // namespace ao::courtroom
