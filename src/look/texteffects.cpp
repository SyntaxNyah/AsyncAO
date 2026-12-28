// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "look/texteffects.h"

#include <QLatin1StringView>
#include <QStringList>

#include <algorithm>
#include <array>

namespace ao::look {

using namespace Qt::StringLiterals;

namespace {

constexpr std::array names{""_L1,      "shake"_L1,    "wave"_L1,   "rainbow"_L1, "bounce"_L1,
                           "sway"_L1,  "shiver"_L1,   "wobble"_L1, "tremble"_L1, "float"_L1,
                           "pulse"_L1, "gradient"_L1, "blink"_L1,  "sparkle"_L1};

qsizetype spacesBefore(const QString &message)
{
    const auto letter = std::ranges::find_if_not(message, [](QChar character) { return character.isSpace(); });
    return std::distance(message.begin(), letter);
}

// Where each whole character of the text begins, and its end.
QList<qsizetype> beginnings(const QString &message)
{
    QList<qsizetype> places;
    for (qsizetype i = spacesBefore(message); i < message.size(); ++i) {
        if (!message.at(i).isLowSurrogate() || i == 0 || !message.at(i - 1).isHighSurrogate()) {
            places.append(i);
        }
    }
    places.append(message.size());
    return places;
}

} // namespace

QList<EffectRange> readTextEffects(const QString &effects, const QString &message)
{
    if (effects.isEmpty()) {
        return {};
    }
    const QList<qsizetype> places = beginnings(message);
    const qsizetype count = places.size() - 1;
    QList<EffectRange> ranges;
    const QStringList parts = effects.split(u';');
    for (const QString &part : parts) {
        bool hasStart = false;
        bool hasLength = false;
        const qsizetype start = part.section(u'.', 0, 0).toInt(&hasStart);
        const qsizetype length = part.section(u'.', 1, 1).toInt(&hasLength);
        const LetterEffect effect = letterEffectNamed(part.section(u'.', 2));
        if (hasStart && hasLength && effect != LetterEffect::None && start >= 0 && start < count && length > 0
            && ranges.size() < mostLetterEffects) {
            const qsizetype first = places.at(start);
            ranges.append({.start = first,
                           .length = places.at(start + std::min(length, count - start)) - first,
                           .effect = effect});
        }
    }
    return ranges;
}

QString writeTextEffects(const QList<EffectRange> &ranges, const QString &message)
{
    const QList<qsizetype> places = beginnings(message);
    const auto countUntil
        = [&places](qsizetype index) { return std::distance(places.begin(), std::ranges::lower_bound(places, index)); };
    QStringList parts;
    for (const EffectRange &range : ranges) {
        const qsizetype start = countUntil(range.start);
        const qsizetype length = countUntil(std::min(range.start + range.length, message.size())) - start;
        if (range.effect != LetterEffect::None && length > 0 && parts.size() < mostLetterEffects) {
            parts.append(u"%1.%2.%3"_s.arg(start).arg(length).arg(nameOf(range.effect)));
        }
    }
    return parts.join(u';');
}

QList<EffectRange> afterEdit(const QList<EffectRange> &ranges, const QString &before, const QString &after)
{
    const auto shorter = std::min(before.size(), after.size());
    qsizetype start = 0;
    while (start < shorter && before.at(start) == after.at(start)) {
        ++start;
    }
    qsizetype same = 0;
    while (same < shorter - start && before.at(before.size() - 1 - same) == after.at(after.size() - 1 - same)) {
        ++same;
    }
    // Everything from here on has only moved.
    const qsizetype rest = before.size() - same;
    const qsizetype moved = after.size() - before.size();

    QList<EffectRange> changed;
    for (EffectRange range : ranges) {
        qsizetype end = range.start + range.length;
        if (range.start >= rest) {
            range.start += moved;
        } else if (range.start >= start) {
            range.start = after.size() - same;
        }
        if (end > start) {
            end = end >= rest ? end + moved : start;
        }
        range.length = end - range.start;
        if (range.length > 0) {
            changed.append(range);
        }
    }
    return changed;
}

LetterEffect letterEffectNamed(const QString &name)
{
    const auto *found = std::ranges::find(names, name);
    return found != names.end() ? static_cast<LetterEffect>(std::distance(names.begin(), found)) : LetterEffect::None;
}

QString nameOf(LetterEffect effect)
{
    return names.at(static_cast<std::size_t>(effect));
}

} // namespace ao::look
