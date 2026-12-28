// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QLatin1StringView>

#include <ao2/packets.h>
#include <array>
#include <utility>

// What themes call the sides of a court and the announcements that every server has.
namespace ao::app {

inline constexpr std::array courtSides{std::pair{QLatin1StringView("defense"), ao2::PenaltyBar::defense},
                                       std::pair{QLatin1StringView("prosecution"), ao2::PenaltyBar::prosecution}};
inline constexpr std::array namedAnnouncements{
    std::pair{QLatin1StringView("testimony"), ao2::RTAnimation::witness_testimony},
    std::pair{QLatin1StringView("examination"), ao2::RTAnimation::cross_examination},
    std::pair{QLatin1StringView("guilty"), ao2::RTAnimation::guilty},
    std::pair{QLatin1StringView("notguilty"), ao2::RTAnimation::not_guilty}};

} // namespace ao::app
