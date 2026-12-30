// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/messageplan.h"

#include <QtTypes>

#include <chrono>
#include <functional>
#include <optional>

namespace ao::stage {

// How much of a text has appeared, for a time since the start of its message.
[[nodiscard]] qsizetype lettersAt(const courtroom::MessagePlan &plan, std::chrono::milliseconds time);

// Blips are handed to the player a little before they are heard, so that a busy moment does not delay them. Those
// before have been; gives back how many have been now.
[[nodiscard]] qsizetype sendBlips(const courtroom::MessagePlan &plan, qsizetype sent, std::chrono::milliseconds time,
                                  const std::function<void(std::chrono::milliseconds)> &send);

// When the next letter or blip is due, or the text begins or ends.
[[nodiscard]] std::optional<std::chrono::milliseconds>
nextTextStep(const courtroom::MessagePlan &plan, qsizetype sentBlips, std::chrono::milliseconds time);

} // namespace ao::stage
