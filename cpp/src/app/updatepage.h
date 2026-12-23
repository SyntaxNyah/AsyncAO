#pragma once

#include "app/updates.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Fills the parts of a screen that are about updates and does what their buttons ask for.
class UpdatePage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    UpdatePage(ui::Screen &screen, Updates &updates);

private Q_SLOTS:
    void run(const QString &action);

private:
    void show();

    ui::Screen &m_screen;
    Updates &m_updates;
};

} // namespace ao::app
