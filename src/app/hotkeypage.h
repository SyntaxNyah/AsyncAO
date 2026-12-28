// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/hotkeys.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Shows the hotkeys on a screen, where the player can change them.
class HotkeyPage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    HotkeyPage(ui::Screen &screen, Hotkeys &hotkeys);
    Q_DISABLE_COPY_MOVE(HotkeyPage)
    ~HotkeyPage() override;

private:
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    Hotkeys &m_hotkeys;
};

} // namespace ao::app
