// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

#include <ao2/packets.h>
#include <optional>

namespace ao::app {

// Who stands next to the player, and where both of them stand. It stays until the player changes it.
struct Pairing
{
    // The partner's place in the list of characters.
    std::optional<int> partner;
    // Tells whether that place still means the same character.
    QString partnerName;
    bool isSpeakerInFront = true;
    // In percent of the stage, as servers take it: y grows downwards.
    ao2::Offset offset;
    // A locked one stays as it is until the player centres themselves.
    bool isXLocked = false;
    bool isYLocked = false;
    bool isFlipped = false;
};

// Somebody who appears next to the player.
struct PairFigure
{
    // Their character, by its place in the list.
    int character = 0;
    ao2::Offset offset;
    bool isFlipped = false;
    bool isInFront = false;
};

} // namespace ao::app
