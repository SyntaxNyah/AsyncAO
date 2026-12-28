// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/looppoints.h"

#include <QByteArray>
#include <QList>

#include <cmath>

namespace ao::audio {
namespace {

// Longer than any song; a larger number is a mistake.
constexpr double mostSeconds = 1e6;

LoopPoint pointOf(const QByteArray &text, bool isInSeconds)
{
    if (!isInSeconds) {
        // Not a whole number is 0.
        return {.samples = static_cast<double>(text.toUInt())};
    }
    const double seconds = text.toDouble();
    return {.seconds = std::isfinite(seconds) && seconds > 0 && seconds < mostSeconds ? seconds : 0};
}

} // namespace

LoopPoints readLoopPoints(QByteArrayView text)
{
    LoopPoints points;
    bool isInSeconds = false;
    const QList<QByteArray> lines = text.toByteArray().split('\n');
    for (const QByteArray &line : lines) {
        const QList<QByteArray> parts = line.split('=');
        if (parts.size() < 2) {
            continue;
        }
        const QByteArray name = parts[0].trimmed();
        const QByteArray value = parts[1].trimmed();
        if (name == "seconds") {
            isInSeconds = isInSeconds || value == "true";
        } else if (name == "loop_start") {
            points.start = pointOf(value, isInSeconds);
        } else if (name == "loop_end") {
            points.end = pointOf(value, isInSeconds);
        } else if (name == "loop_length") {
            // From the start as it is by now.
            const LoopPoint length = pointOf(value, isInSeconds);
            points.end
                = {.samples = points.start.samples + length.samples, .seconds = points.start.seconds + length.seconds};
        }
    }
    return points;
}

} // namespace ao::audio
