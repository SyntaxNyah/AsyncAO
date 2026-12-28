// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QIODevice>
#include <QMutex>
#include <QWaitCondition>

#include <atomic>
#include <memory>

namespace ao::media {

// A file that can be read while it is still being downloaded. Safe to use from every thread.
class GrowingFile
{
public:
    static constexpr qint64 unknownSize = -1;

    // The size the server names, if it does.
    explicit GrowingFile(qint64 size = unknownSize);
    // A file that is all there.
    explicit GrowingFile(const QByteArray &bytes);
    Q_DISABLE_COPY_MOVE(GrowingFile)
    ~GrowingFile() = default;

    void append(const QByteArray &bytes);
    // To be called when the download is complete.
    void finish();
    // Nothing more comes, although there is more: the download failed. Readers that wait end.
    void abort();

    [[nodiscard]] bool isAborted() const;
    [[nodiscard]] qint64 size() const;
    // Waits for bytes that are not there yet. Less than asked for only at the end, -1 after abort() and when it is
    // cancelled.
    [[nodiscard]] qint64 read(qint64 position, char *data, qint64 length, const std::atomic<bool> &isCancelled);
    [[nodiscard]] qint64 available() const;
    // What is there by now.
    [[nodiscard]] QByteArray bytes() const;

    // Reads from the beginning, also when others read already. Setting isCancelled ends a read that waits.
    [[nodiscard]] static std::unique_ptr<QIODevice> open(const std::shared_ptr<GrowingFile> &file,
                                                         const std::shared_ptr<const std::atomic<bool>> &isCancelled);

private:
    enum class State { Growing, Complete, Aborted };

    mutable QMutex m_mutex;
    QWaitCondition m_grown;
    QByteArray m_bytes;
    qint64 m_size;
    State m_state = State::Growing;
};

} // namespace ao::media
