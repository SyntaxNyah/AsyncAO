// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"
#include "courtroom/chatmessage.h"
#include "stage/stage.h"

#include <memory>

namespace ao::app {

// What the player wants to see.
[[nodiscard]] stage::StageOptions stageOptions(const config::Settings &settings);
// The same of a single message.
[[nodiscard]] std::shared_ptr<const courtroom::ChatMessage>
asWanted(const std::shared_ptr<const courtroom::ChatMessage> &message, const config::Settings &settings);

} // namespace ao::app
