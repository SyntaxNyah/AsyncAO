// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/mount.h"

#include <QByteArray>
#include <QHash>
#include <QThreadPool>
#include <QUrl>

#include <atomic>

namespace ao::media {

// Keeps downloaded files between sessions, by their whole address. It never waits for the disk; when it holds too much,
// the files that were not used for longest go.
class DiskCache : public QObject
{
    Q_OBJECT

public:
    // Reads the folder's list of files in the background. Without a folder nothing is kept. A limit of 0 is none.
    DiskCache(QString folder, QThreadPool &readers, qint64 limit = 0, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(DiskCache)
    // Waits until everything is written.
    ~DiskCache() override;

    // Unknown until the list of files is there.
    [[nodiscard]] Answer has(const QUrl &url) const;
    [[nodiscard]] QFuture<ReadResult> get(const QUrl &url);
    void put(const QUrl &url, const QByteArray &bytes);
    void remove(const QUrl &url);
    void setLimit(qint64 limit);

    struct Entry
    {
        qint64 size = 0;
        // In seconds since 1970.
        qint64 lastUsed = 0;
    };
    // By the file's name in the cache.
    using Index = QHash<QString, Entry>;

private:
    void add(const QString &name, qint64 size);
    void forget(const QString &name);
    void removeOldest();

    QString m_folder;
    QThreadPool &m_readers;
    // One thread, so that writes and removals of a file keep their order.
    QThreadPool m_writer;
    Index m_index;
    qint64 m_size = 0;
    qint64 m_limit;
    bool m_isListed = false;
    // Told to stop when the cache goes before the list is read.
    QFuture<Index> m_listing;
    // Counted down by the writer.
    std::atomic<int> m_waitingWrites = 0;
};

} // namespace ao::media
