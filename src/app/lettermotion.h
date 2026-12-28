// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "look/texteffects.h"

#include <QColor>
#include <QPointF>

#include <chrono>

namespace ao::app {

// Seconds since the text began to move.
using LetterTime = std::chrono::duration<double>;

// Whether the effect moves letters; the others color them.
[[nodiscard]] bool movesLetters(look::LetterEffect effect);
// Whether the letters look different a moment later.
[[nodiscard]] bool changesInTime(look::LetterEffect effect);

// Of the letter with this number in its text.
[[nodiscard]] QPointF letterOffset(look::LetterEffect effect, LetterTime time, qsizetype number);
[[nodiscard]] QColor letterColor(look::LetterEffect effect, const QColor &usual, LetterTime time, qsizetype number);

} // namespace ao::app
