// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/hotkeys.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The buttons in the courtroom for hotkeys that have a name. The player puts them where they want.
class HotkeyButtons : public QObject
{
    Q_OBJECT

public:
    HotkeyButtons(ui::Screen &screen, Hotkeys &hotkeys, QObject *page);

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    Hotkeys &m_hotkeys;
    Handlers m_handlers;
};

} // namespace ao::app
