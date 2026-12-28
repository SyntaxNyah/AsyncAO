// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"
#include "audio/ring.h"

#include <QMutex>
#include <QtTypes>

#include <atomic>
#include <deque>

namespace ao::audio {

// A song on its way from the thread that decodes it to the one that mixes it.
class SongFeed
{
public:
    // How far a song is decoded ahead of what is heard.
    static constexpr int secondsAhead = 4;

    Ring<Frame> frames{std::size_t{mixRate} * secondsAhead};
    // Everything was put into frames.
    std::atomic<bool> isComplete = false;
    // Playback has begun, even if the song is muted.
    std::atomic<bool> hasStarted = false;
    // How many frames left the queue.
    std::atomic<qint64> taken = 0;

    // From its frame `at` on, the feed has the song from this second on.
    void addPass(qint64 at, double second);
    void setLength(double seconds);
    // Where in the song a frame of the feed lies.
    [[nodiscard]] double secondOf(qint64 frame) const;
    // 0 while it is not known.
    [[nodiscard]] double length() const;

private:
    struct Pass
    {
        qint64 at = 0;
        double second = 0;
    };

    mutable QMutex m_mutex;
    // A looping song has one for each time it began again; those that were heard are dropped.
    std::deque<Pass> m_passes;
    double m_length = 0;
};

} // namespace ao::audio
