// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/shownevidence.h"
#include "courtroom/assetaddresses.h"
#include "stage/stage.h"

#include <QHash>
#include <QString>

#include <ao2/packets.h>
#include <optional>

namespace ao::app {

// The stage and its chatbox, as the theme gets them.
[[nodiscard]] QHash<QString, QString> stageValues(const stage::Stage &stage);
// The values that change while a text appears.
[[nodiscard]] QHash<QString, QString> textValues(const stage::ShownText &text);
// The values for the member who comments from the corner.
[[nodiscard]] QHash<QString, QString> commentValues(const stage::Stage &stage);
[[nodiscard]] QHash<QString, QString> evidenceValues(const std::optional<ShownEvidence> &evidence,
                                                     const courtroom::AssetAddresses &assets);

} // namespace ao::app
