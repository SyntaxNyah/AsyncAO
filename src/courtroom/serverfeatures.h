// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QLatin1StringView>
#include <QString>
#include <QStringList>

namespace ao::courtroom {

// Names as servers announce them in FL.
namespace feature {
inline constexpr QLatin1StringView additiveText{"additive"};
inline constexpr QLatin1StringView authPacket{"auth_packet"};
// Slash commands in a packet of their own, and a list of them.
inline constexpr QLatin1StringView commandPackets{"command_packets"};
inline constexpr QLatin1StringView customBlips{"custom_blips"};
inline constexpr QLatin1StringView customShouts{"customobjections"};
inline constexpr QLatin1StringView deskModifiers{"deskmod"};
inline constexpr QLatin1StringView effects{"effects"};
inline constexpr QLatin1StringView expandedDeskModifiers{"expanded_desk_mods"};
inline constexpr QLatin1StringView flipping{"flipping"};
inline constexpr QLatin1StringView loopingSounds{"looping_sfx"};
// How characters and texts look, in a packet of its own.
inline constexpr QLatin1StringView messageExtras{"message_extras"};
inline constexpr QLatin1StringView modcallReason{"modcall_reason"};
// Pair groups, and the ways to show them besides standing together. Pairs of two need none of these.
inline constexpr QLatin1StringView pairCommentary{"pair_commentary"};
inline constexpr QLatin1StringView pairFollow{"pair_follow"};
inline constexpr QLatin1StringView pairGroups{"pair_groups"};
inline constexpr QLatin1StringView pairWide{"pair_wide"};
inline constexpr QLatin1StringView preanimationZoom{"prezoom"};
// More than one player on a connection.
inline constexpr QLatin1StringView severalPlayers{"several_players"};
// The settings of the server and its areas, in a packet of their own.
inline constexpr QLatin1StringView settingsList{"settings_list"};
// Shownames among them, in spite of the name.
inline constexpr QLatin1StringView shownames{"cccc_ic_support"};
inline constexpr QLatin1StringView verticalOffsets{"y_offset"};
} // namespace feature

// How a server lets players log in with AUTH, which it names in FL.
enum class LoginMethod {
    // Only with a command.
    None,
    // "auth_password": the password that all moderators share.
    Password,
    // "auth_basic": a username and a password.
    Basic,
    // Another one, or more than one, which no server should announce.
    Unsupported,
};

// What a server says it can do.
class ServerFeatures
{
public:
    ServerFeatures() = default;
    explicit ServerFeatures(const QStringList &names);

    [[nodiscard]] bool has(QLatin1StringView name) const { return m_names.contains(name); }
    [[nodiscard]] LoginMethod loginMethod() const;

private:
    QStringList m_names;
};

} // namespace ao::courtroom
