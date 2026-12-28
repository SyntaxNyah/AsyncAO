// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"
#include "media/mediamanager.h"

#include <QList>
#include <QObject>
#include <QString>

namespace ao::app {

// The pictures that evidence can have: those the server tells about, and those in the player's own folders.
class EvidencePictures : public QObject
{
    Q_OBJECT

public:
    struct Picture
    {
        QString name;
        // The server does not have it, so nobody else sees it.
        bool isOnlyOwn = false;
    };

    EvidencePictures(const Room &room, media::MediaManager &media);
    Q_DISABLE_COPY_MOVE(EvidencePictures)
    ~EvidencePictures() override;

    // Asks again every time, and keeps what is known until then.
    void find();
    // Sorted by name.
    [[nodiscard]] const QList<Picture> &list() const { return m_list; }
    [[nodiscard]] bool isSearching() const { return m_isSearching; }

Q_SIGNALS:
    void changed();

private:
    void readList(const QStringList &own);
    void finish(const QStringList &ofServer, const QStringList &own);

    const Room &m_room;
    media::MediaManager &m_media;
    QList<Picture> m_list;
    bool m_isSearching = false;
};

} // namespace ao::app
