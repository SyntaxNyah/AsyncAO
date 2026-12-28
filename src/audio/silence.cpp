// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/silence.h"

#include "audio/frame.h"

#include <algorithm>
#include <chrono>
#include <span>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::chrono::milliseconds stepTime{20};
// The computer slept when more is missing.
constexpr std::chrono::seconds longestStep{1};

using FrameTime = std::chrono::duration<qint64, std::ratio<1, mixRate>>;

} // namespace

Silence::Silence(std::shared_ptr<Mixer> mixer, QObject *parent)
    : QObject(parent), m_mixer(std::move(mixer)), m_samples(2 * std::size_t{mixRate} * longestStep.count())
{
    m_timer.setInterval(stepTime);
    connect(&m_timer, &QTimer::timeout, this, &Silence::mix);
}

void Silence::start()
{
    if (!m_timer.isActive()) {
        m_mixer->restartClock();
        m_mixedUntil = Clock::now();
        m_timer.start();
    }
}

void Silence::stop()
{
    m_timer.stop();
}

void Silence::mix()
{
    const Clock::time_point now = Clock::now();
    m_mixedUntil = std::max(m_mixedUntil, now - longestStep);
    const auto missing = std::chrono::floor<FrameTime>(now - m_mixedUntil);
    m_mixer->mix(std::span(m_samples).first(2 * static_cast<std::size_t>(missing.count())), m_mixedUntil);
    m_mixedUntil += std::chrono::ceil<Clock::duration>(missing);
}

} // namespace ao::audio

#include "moc_silence.cpp"
