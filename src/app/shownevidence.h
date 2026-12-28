// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QtTypes>

#include <ao2/packets.h>

namespace ao::app {

// The evidence that a message has brought on the stage, as it was then.
struct ShownEvidence
{
    qsizetype index = 0;
    ao2::LEEvidenceItem item;
    bool isOnTheLeft = true;
    // The message before has presented it too.
    bool isAgain = false;
};

} // namespace ao::app
