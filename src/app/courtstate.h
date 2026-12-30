// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <array>
#include <optional>

namespace ao::app {

// A side has just lost or won health.
struct HealthChange
{
    // Counts all of the courtroom.
    int number = 0;
    int before = 0;
};

struct CourtState
{
    bool recordsTestimony = false;
    // By the numbers of the penalty bars. Nothing until the server has told it.
    std::array<std::optional<int>, 2> health;
    // The last change of each side, for a moment after it happened.
    std::array<std::optional<HealthChange>, 2> changes;
};

} // namespace ao::app
