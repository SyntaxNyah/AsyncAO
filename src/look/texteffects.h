// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>

namespace ao::look {

inline constexpr qsizetype mostLetterEffects = 8;

// What the letters of a text do.
enum class LetterEffect {
    None,
    Shake,
    Wave,
    Rainbow,
    Bounce,
    Sway,
    Shiver,
    Wobble,
    Tremble,
    Float,
    Pulse,
    Gradient,
    Blink,
    Sparkle,
};

struct EffectRange
{
    // In the message as it is sent, with its markup.
    qsizetype start = 0;
    qsizetype length = 0;
    LetterEffect effect = LetterEffect::None;
    bool operator==(const EffectRange &) const = default;
};

// The packet counts whole characters after the spaces at the start, as servers may take those away.
[[nodiscard]] QList<EffectRange> readTextEffects(const QString &effects, const QString &message);
[[nodiscard]] QString writeTextEffects(const QList<EffectRange> &ranges, const QString &message);

// Where the ranges are once the text was edited. What is written next to one does not belong to it.
[[nodiscard]] QList<EffectRange> afterEdit(const QList<EffectRange> &ranges, const QString &before,
                                           const QString &after);

[[nodiscard]] LetterEffect letterEffectNamed(const QString &name);
[[nodiscard]] QString nameOf(LetterEffect effect);

} // namespace ao::look
