// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/songfeed.h"

#include <QMutexLocker>

#include <algorithm>

namespace ao::audio {

void SongFeed::addPass(qint64 at, double second)
{
    const QMutexLocker lock(&m_mutex);
    while (m_passes.size() > 1 && m_passes[1].at <= taken) {
        m_passes.pop_front();
    }
    m_passes.push_back({.at = at, .second = second});
}

void SongFeed::setLength(double seconds)
{
    const QMutexLocker lock(&m_mutex);
    m_length = seconds;
}

double SongFeed::length() const
{
    const QMutexLocker lock(&m_mutex);
    return m_length;
}

double SongFeed::secondOf(qint64 frame) const
{
    const QMutexLocker lock(&m_mutex);
    if (m_passes.empty()) {
        return 0;
    }
    Pass pass = m_passes.front();
    for (const Pass &later : m_passes) {
        if (later.at <= frame) {
            pass = later;
        }
    }
    return pass.second + static_cast<double>(std::max<qint64>(0, frame - pass.at)) / mixRate;
}

} // namespace ao::audio
