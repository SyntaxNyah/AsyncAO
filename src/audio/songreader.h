// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/songfeed.h"
#include "audio/soundreader.h"

#include <QObject>
#include <QTimer>

#include <atomic>
#include <cstddef>
#include <memory>

namespace ao::audio {

// Reads a song into its feed, a few seconds ahead of what is heard. The thread this lives on waits for a file that is
// still arriving, so each song has a thread of its own.
class SongReader : public QObject
{
    Q_OBJECT

public:
    SongReader(std::shared_ptr<media::GrowingFile> file, std::shared_ptr<SongFeed> feed, const SoundOptions &options);
    Q_DISABLE_COPY_MOVE(SongReader)
    ~SongReader() override = default;

    // Setting it, from any thread, ends a wait for the file. It outlives the song.
    [[nodiscard]] const std::shared_ptr<std::atomic<bool>> &isCancelled() const { return m_isCancelled; }

public Q_SLOTS:
    void start();
    // The text file with them can come after the song.
    void setLoop(const ao::audio::LoopPoints &loop);

Q_SIGNALS:
    void failed(const QString &text);

private:
    void feedMore();
    void fail(const QString &text);

    std::shared_ptr<SongFeed> m_feed;
    std::shared_ptr<std::atomic<bool>> m_isCancelled = std::make_shared<std::atomic<bool>>(false);
    SoundReader m_reader;
    // Frames for the feed that it had no room for.
    Frames m_pending;
    std::size_t m_pendingDone = 0;
    bool m_isOver = false;
    QTimer m_timer{this};
};

} // namespace ao::audio
