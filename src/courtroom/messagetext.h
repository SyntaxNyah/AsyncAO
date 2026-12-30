// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "look/texteffects.h"

#include <QColor>
#include <QList>
#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <optional>
#include <variant>

namespace ao::courtroom {

struct TextSpeed
{
    static constexpr std::chrono::milliseconds usualLetterTime{40};
    static constexpr int usualLettersPerBlip = 2;

    std::chrono::milliseconds letterTime = usualLetterTime;
    // 0 for a single blip at the start.
    int lettersPerBlip = usualLettersPerBlip;
    bool hasBlipsOnSpaces = false;
};

// A named color, which the theme defines, or an exact one.
using LetterColor = std::variant<ao2::TextColor, QColor>;

struct LetterStyle
{
    LetterColor color = ao2::TextColor::white;
    bool isBold = false;
    bool isItalic = false;
    look::LetterEffect effect = look::LetterEffect::None;
    bool operator==(const LetterStyle &) const = default;
};

struct StyledPart
{
    qsizetype length = 0;
    LetterStyle style;
    bool operator==(const StyledPart &) const = default;
};

// A letter of the message as it was written, or a code such as "\\s".
struct WrittenPiece
{
    qsizetype length = 0;
    LetterColor color = ao2::TextColor::white;
    bool isCode = false;
    bool operator==(const WrittenPiece &) const = default;
};

struct Letter
{
    // When the letter appears, from the start of the text.
    std::chrono::milliseconds time{0};
    // How much of the text is seen from then on.
    qsizetype end = 0;
    // Whether the character moves its mouth.
    bool isSpoken = true;
};

enum class TextEffect {
    Shake,
    Flash,
};

struct TimedEffect
{
    std::chrono::milliseconds time{0};
    TextEffect effect = TextEffect::Shake;
};

// The text of a message without its markup, and everything that happens while it appears. All times are known before
// the first letter shows, so sounds can be planned to the exact moment.
struct MessageText
{
    QString text{}; // NOLINT(readability-redundant-member-init)
    Qt::Alignment alignment = Qt::AlignLeft;
    // Together they cover the whole text.
    QList<StyledPart> styles{}; // NOLINT(readability-redundant-member-init)
    // In the order they appear; letters of the same time appear together.
    QList<Letter> letters{}; // NOLINT(readability-redundant-member-init)
    QList<std::chrono::milliseconds> blips{}; // NOLINT(readability-redundant-member-init)
    QList<TimedEffect> effects{}; // NOLINT(readability-redundant-member-init)
    // Together they cover the message as it was written, markup and all.
    QList<WrittenPiece> written{}; // NOLINT(readability-redundant-member-init)
    // When the text counts as finished, which is a moment after its last letter.
    std::chrono::milliseconds length{0};
};

// Reads AO2's markup and AsyncAO's additions to it: \c with a color, \b and \i.
[[nodiscard]] MessageText readMessageText(const QString &message, ao2::TextColor color, const TextSpeed &speed,
                                          const QList<look::EffectRange> &effects = {});

// How often text can become slower, and faster, than the usual speed.
inline constexpr int mostSpeedSteps = 3;

// What to write before and after a text to give it that color.
struct ColorMark
{
    QChar start;
    QChar end;
    ao2::TextColor color = ao2::TextColor::white;
    // Part of the text too.
    bool isShown = false;
};
// Nothing for those that have no such characters.
[[nodiscard]] std::optional<ColorMark> colorMarksOf(ao2::TextColor color);

} // namespace ao::courtroom
