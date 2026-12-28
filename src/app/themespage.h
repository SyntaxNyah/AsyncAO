// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/themes.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Lists the themes on the settings screen. Choosing one is a setting like any other: "theme.name" and "theme.subtheme".
class ThemesPage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    ThemesPage(ui::Screen &screen, config::Settings &settings, Themes &themes);

private:
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    config::Settings &m_settings;
    Themes &m_themes;
};

} // namespace ao::app
