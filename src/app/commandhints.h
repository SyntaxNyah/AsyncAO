// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QKeyEvent>
#include <QList>
#include <QObject>
#include <QString>

namespace ao::app {

// Help while the player writes a slash command into the OOC chat: what can follow, and how the command is used. There
// is none on servers that do not list their commands.
class CommandHints : public QObject
{
    Q_OBJECT

public:
    // The screen and the courtroom outlive it.
    CommandHints(ui::Screen &screen, Courtroom &courtroom, QObject *parent);
    Q_DISABLE_COPY_MOVE(CommandHints)
    ~CommandHints() override;

    // After every change of the line.
    void updateHints();
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void useKey(QKeyEvent *event);
    void mark(qsizetype hint);
    void insertHint(qsizetype hint);
    void close();

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // The hints that can be inserted, and those that only explain something.
    QList<courtroom::CommandHint> m_hints;
    QList<courtroom::CommandHint> m_usages;
    QString m_line;
    qsizetype m_marked = 0;
    // The player has closed them for this line.
    bool m_isClosed = false;
};

} // namespace ao::app
