#pragma once

#include <aolib/aolib.hpp>
#include <chrono>
#include <optional>
#include <string>
#include <vector>

// What a server tells about itself, as values that can be handed to other threads.
namespace ao::courtroom {

struct Character
{
    std::string name;
    std::string description;
    bool operator==(const Character &) const = default;
};

struct Area
{
    std::string name;
    // Nothing until the server reports it; some never do.
    std::optional<int> playerCount;
    std::string status;
    std::string caseManager;
    std::string lock;
    bool operator==(const Area &) const = default;
};

struct Player
{
    int id = 0;
    std::string oocName;
    std::string character;
    std::string showname;
    int areaId = 0;
    // What moderators recognise the player by; empty for everyone else.
    std::string ipid;
    bool operator==(const Player &) const = default;
};

struct Song
{
    // Empty when the music stops.
    std::string track;
    // Who asked for it.
    int characterId = 0;
    std::string showname;
    bool loops = false;
    aolib::MusicEffects effects;
};

struct Background
{
    std::string name;
    // Nothing when the background comes without one. With a position, even an empty one, the stage starts over.
    std::optional<std::string> position;
    bool operator==(const Background &) const = default;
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
};

enum class RemovalKind {
    Kicked,
    Banned,
};

struct AreasAndMusic
{
    std::vector<std::string> areas;
    std::vector<std::string> music;
};

// Servers send both in one list, areas first.
[[nodiscard]] AreasAndMusic splitAreasAndMusic(const std::vector<aolib::SMMusicListItem> &list);
[[nodiscard]] bool isAudioFile(const std::string &name);

} // namespace ao::courtroom
