// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/placeinput.h"
#include "stage/sprites.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>

#include <optional>

namespace ao::app {

// The player and their partner on the stage, before the next message shows them. The player can be pulled to another
// place there.
class PairPreview : public QObject
{
    Q_OBJECT

public:
    PairPreview(ui::Screen &screen, Courtroom &courtroom, QObject *panel);
    Q_DISABLE_COPY_MOVE(PairPreview)
    ~PairPreview() override;

private:
    void move(ao2::Offset offset);
    void show();
    // Nothing until its picture is known.
    [[nodiscard]] std::optional<viewport::Layer> ghostOf(const PairFigure &figure);
    // The emote that a character begins with, for one who has not been on the stage yet; empty until that is known.
    [[nodiscard]] QString firstEmoteOf(const QString &character);
    [[nodiscard]] stage::SpritePointer pictureOf(const QString &character, const QString &emote);

    Courtroom &m_courtroom;
    viewport::Viewport m_viewport;
    PlaceInput m_input;
    // Where the player was when they were taken.
    ao2::Offset m_start;
    stage::SpritePointer m_own;
    QList<stage::SpritePointer> m_ghosts;
    // By character. Only of those who stand next to the player.
    QHash<QString, QString> m_firstEmotes;
};

} // namespace ao::app
