#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The shouts that the next message can begin with.
class ShoutPanel : public QObject
{
    Q_OBJECT

public:
    ShoutPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(ShoutPanel)
    ~ShoutPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // The list of the custom shouts.
    bool m_isListOpen = false;
};

} // namespace ao::app
