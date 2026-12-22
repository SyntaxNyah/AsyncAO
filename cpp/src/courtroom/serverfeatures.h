#pragma once

#include <set>
#include <string>
#include <string_view>
#include <vector>

namespace ao::courtroom {

// Names as servers announce them in FL.
namespace feature {
inline constexpr std::string_view authPacket = "auth_packet";
inline constexpr std::string_view effects = "effects";
inline constexpr std::string_view modcallReason = "modcall_reason";
// More than one player on a connection.
inline constexpr std::string_view severalPlayers = "several_players";
// Shownames among them, in spite of the name.
inline constexpr std::string_view shownames = "cccc_ic_support";
} // namespace feature

// What a server says it can do.
class ServerFeatures
{
public:
    ServerFeatures() = default;
    explicit ServerFeatures(const std::vector<std::string> &names);

    [[nodiscard]] bool has(std::string_view name) const { return m_names.contains(name); }

private:
    std::set<std::string, std::less<>> m_names;
};

} // namespace ao::courtroom
