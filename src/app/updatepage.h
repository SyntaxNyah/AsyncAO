// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/updates.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Fills the parts of a screen that are about updates and does what their buttons ask for.
class UpdatePage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    UpdatePage(ui::Screen &screen, Updates &updates);

private:
    void show();

    ui::Screen &m_screen;
    // Queued, because closing "What's new" takes its screen away.
    Handlers m_handlers{m_screen, this, Qt::QueuedConnection};
    Updates &m_updates;
};

} // namespace ao::app
