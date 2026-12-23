#pragma once

#include <optional>
#include <string>

namespace aolib {

// A frame split into its player mark (`@<n>#`, Akashi's several_players) and
// the packet behind it. `player` is empty for an unmarked frame.
struct MarkedFrame {
    std::optional<int> player;
    std::string packet;
};

// Split off a valid player mark: '@', one or more ASCII digits that fit an
// int, '#'. Anything else is an unmarked frame, returned unchanged.
MarkedFrame split_player_mark(const std::string& frame);

// Put a player mark in front of an encoded packet (FantaCode or JSON).
std::string add_player_mark(int player, const std::string& packet);

}  // namespace aolib
