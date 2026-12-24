#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Where the player stands, and the list to pick another place from.
class PositionPanel : public QObject
{
    Q_OBJECT

public:
    PositionPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(PositionPanel)
    ~PositionPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    bool m_isListOpen = false;
};

} // namespace ao::app
