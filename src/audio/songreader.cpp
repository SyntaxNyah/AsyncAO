// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/songreader.h"

#include <chrono>
#include <span>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::chrono::milliseconds refillTime{50};

} // namespace

SongReader::SongReader(std::shared_ptr<media::GrowingFile> file, std::shared_ptr<SongFeed> feed,
                       const SoundOptions &options)
    : m_feed(std::move(feed)), m_reader(std::move(file), m_isCancelled, options, this)
{
    m_timer.setInterval(refillTime);
    connect(&m_timer, &QTimer::timeout, this, &SongReader::feedMore);
    connect(&m_reader, &SoundReader::ready, this, &SongReader::feedMore);
    connect(&m_reader, &SoundReader::failed, this, &SongReader::fail);
    connect(&m_reader, &SoundReader::passBegan, this,
            [this](qint64 frame, double second) { m_feed->addPass(frame, second); });
    connect(&m_reader, &SoundReader::lengthKnown, this, [this](double seconds) { m_feed->setLength(seconds); });
}

void SongReader::start()
{
    m_timer.start();
    m_reader.start();
}

void SongReader::setLoop(const LoopPoints &loop)
{
    m_reader.setLoop(loop);
}

void SongReader::fail(const QString &text)
{
    // What was decoded before is still played.
    if (!m_feed->hasStarted) {
        m_isOver = true;
        m_timer.stop();
    }
    if (!*m_isCancelled) {
        Q_EMIT failed(text);
    }
}

void SongReader::feedMore()
{
    while (!m_isOver && !*m_isCancelled) {
        m_pendingDone += m_feed->frames.write(std::span(m_pending).subspan(m_pendingDone));
        if (m_pendingDone < m_pending.size()) {
            return;
        }
        m_pending = m_reader.read();
        m_pendingDone = 0;
        if (!m_pending.empty()) {
            continue;
        }
        if (!m_isOver && m_reader.isAtEnd()) {
            m_feed->isComplete = true;
            m_isOver = true;
            m_timer.stop();
        }
        return;
    }
}

} // namespace ao::audio

#include "moc_songreader.cpp"
