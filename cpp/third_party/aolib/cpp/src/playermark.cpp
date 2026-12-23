#include "aolib/playermark.hpp"

#include <limits>

#include "aolib/error.hpp"

namespace aolib {

MarkedFrame split_player_mark(const std::string& frame) {
    if (frame.empty() || frame[0] != '@') return {std::nullopt, frame};
    long long player = 0;
    std::size_t i = 1;
    for (; i < frame.size() && frame[i] >= '0' && frame[i] <= '9'; ++i) {
        player = player * 10 + (frame[i] - '0');
        if (player > std::numeric_limits<int>::max()) return {std::nullopt, frame};
    }
    if (i == 1 || i >= frame.size() || frame[i] != '#') return {std::nullopt, frame};
    return {static_cast<int>(player), frame.substr(i + 1)};
}

std::string add_player_mark(int player, const std::string& packet) {
    if (player < 0) throw Error("aolib: player mark must not be negative");
    return "@" + std::to_string(player) + "#" + packet;
}

}  // namespace aolib
