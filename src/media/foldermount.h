// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/mount.h"

#include <QDateTime>
#include <QDeadlineTimer>
#include <QHash>

#include <chrono>

class QThreadPool;

namespace ao::media {

// A folder on this computer, whatever the letters' case. Links inside it are not followed. It lists a folder in it when
// something there is first asked for, and again when that folder has changed.
class FolderMount : public Mount
{
    Q_OBJECT

public:
    // How long a listing answers before the folder's date is looked at again.
    static constexpr std::chrono::seconds defaultTrust{30};

    FolderMount(QString folder, QThreadPool &pool, std::chrono::milliseconds trust = defaultTrust,
                QObject *parent = nullptr);

    [[nodiscard]] Answer has(const QString &path) const override;
    [[nodiscard]] QFuture<ReadResult> get(const QString &path) override;

    // What one folder holds.
    struct Listing
    {
        bool exists = false;
        // The folder as it is written on the disk, relative to the mount.
        QString folder;
        QDateTime changed;
        // The names on the disk by their names in small letters.
        QHash<QString, QString> files;
        QDeadlineTimer trusted;
    };

private:
    QString m_folder;
    QThreadPool &m_pool;
    std::chrono::milliseconds m_trust;
    QHash<QString, Listing> m_listings;
};

} // namespace ao::media
