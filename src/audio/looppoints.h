// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArrayView>

namespace ao::audio {

// A place in a song, given in samples, in seconds, or as a sum of both.
struct LoopPoint
{
    double samples = 0;
    double seconds = 0;
    bool operator==(const LoopPoint &) const = default;
};

// The part of a song that repeats.
struct LoopPoints
{
    LoopPoint start = {};
    // The end of the file when it does not lie after the start.
    LoopPoint end = {};
    bool operator==(const LoopPoints &) const = default;
};

// Reads the text file next to a song, "<song>.txt", as AOMusicPlayer::playStream in AO2-Client does. Numbers are
// samples until a line "seconds=true"; the lines after it are in seconds.
[[nodiscard]] LoopPoints readLoopPoints(QByteArrayView text);

} // namespace ao::audio
