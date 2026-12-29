// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "look/texteffects.h"

#include <QList>
#include <QString>

#include <ao2/packets.h>
#include <cstdint>

namespace ao::courtroom {

// What the player can do to a message without knowing its markup. The first four are for words, the others happen
// at one place in the text.
enum class TextMark : std::uint8_t {
    Bold,
    Italic,
    Slower,
    Faster,
    Shake,
    Flash,
    Pause,
    LineBreak,
};

// A message as it is being written, with its markup.
struct Draft
{
    QString text{}; // NOLINT(readability-redundant-member-init)
    // What is selected. Without a length it is the place of the cursor.
    qsizetype start = 0;
    qsizetype length = 0;
    QList<look::EffectRange> effects{}; // NOLINT(readability-redundant-member-init)
};

// What all of the selected letters have in common.
struct SelectedMarks
{
    bool isBold = false;
    bool isItalic = false;
    // Above 0 for slower text, below 0 for faster.
    int slowness = 0;
    // Right before the selection.
    bool shakes = false;
    bool flashes = false;
    bool pauses = false;
    // White for the color of the message, and for several colors.
    ao2::TextColor color = ao2::TextColor::white;
};

[[nodiscard]] SelectedMarks selectedMarks(const Draft &draft);
// Gives it to the selected letters, or takes it from them when they all have it. Those that happen at one place come
// before the selection, or to the cursor. The same letters are selected afterwards.
[[nodiscard]] Draft withMark(const Draft &draft, TextMark mark);
// White takes the color of the selected letters away.
[[nodiscard]] Draft withColor(const Draft &draft, ao2::TextColor color);

} // namespace ao::courtroom
