// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/mediamanager.h"
#include "ui/screen.h"

#include <QCache>
#include <QHash>
#include <QImage>
#include <QObject>
#include <QPointer>
#include <QString>
#include <QThreadPool>
#include <QUrl>

namespace ao::app {

// Finds the pictures that screens name with asset=. Decoded ones are kept for the next screen, up to a limit.
class Pictures : public QObject
{
    Q_OBJECT

public:
    explicit Pictures(media::MediaManager &media);
    Q_DISABLE_COPY_MOVE(Pictures)
    ~Pictures() override;

    // Gives the screen the still picture at an address without a format, now or once it is found.
    void show(ui::Screen &screen, const QString &name, const QUrl &address, media::Group group);
    // One of the courtroom, whose name mostly is its address.
    void showOfCourtroom(ui::Screen &screen, const QString &name, const QString &address);
    // A picture for this screen is not there yet.
    [[nodiscard]] bool isLoading(const ui::Screen &screen) const;

private:
    struct Waiting
    {
        QPointer<ui::Screen> screen;
        QString name;
    };

    struct Wanted
    {
        QUrl address;
        media::Group group = media::Group::Exact;
    };

    void findNext();
    void find(const QUrl &address, media::Group group);
    void decode(const QUrl &address, media::Group group, const media::MediaFile &file);
    void finish(const QUrl &address, const QImage &picture);

    media::MediaManager &m_media;
    QThreadPool m_decoders;
    QCache<QUrl, QImage> m_known;
    QHash<QUrl, QList<Waiting>> m_waiting;
    // Not looked for yet. What was asked for last comes first, because that is what the player sees now.
    QList<Wanted> m_queue;
    // How many at the front were asked for together; these keep their order.
    qsizetype m_together = 0;
    int m_searches = 0;
};

} // namespace ao::app
