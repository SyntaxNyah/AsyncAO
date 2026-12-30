// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"
#include "media/mediamanager.h"
#include "stage/stage.h"

#include <QList>
#include <QObject>
#include <QString>

#include <vector>

namespace ao::app {

struct Position
{
    QString name;
    // The address of its picture without the format; empty for one of the server's that has none.
    QString picture;
};

// Where the player can stand in this courtroom: what the server says, or else what the background has pictures for.
class Positions : public QObject
{
    Q_OBJECT

public:
    Positions(const Room &room, const stage::Stage &stage, media::MediaManager &media);
    Q_DISABLE_COPY_MOVE(Positions)
    ~Positions() override;

    // Looks for the pictures, once for each background.
    void find();
    // The positions that are known so far.
    [[nodiscard]] QList<Position> list() const;
    [[nodiscard]] bool isComplete() const { return m_missing == 0; }

Q_SIGNALS:
    void changed();

private:
    void forget();

    struct Candidate
    {
        Position position;
        // It is there without a picture too.
        bool isGiven = false;
    };

    const Room &m_room;
    const stage::Stage &m_stage;
    media::MediaManager &m_media;
    std::vector<Candidate> m_candidates;
    qsizetype m_missing = 0;
    // Another one after every change, so that answers for the last background are not taken.
    int m_background = 0;
};

} // namespace ao::app
