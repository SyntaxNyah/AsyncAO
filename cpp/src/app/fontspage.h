#pragma once

#include "app/fonts.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Lists the fonts on the settings screen. Choosing one is a setting like any other: "text.messageFont".
class FontsPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    FontsPage(ui::Screen &screen, Fonts &fonts, config::Settings &settings);

private:
    void show();

    ui::Screen &m_screen;
    Fonts &m_fonts;
    config::Settings &m_settings;
};

} // namespace ao::app
