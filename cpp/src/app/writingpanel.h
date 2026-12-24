#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// How the text of the next message looks and appears: its color, whether it goes on after the last one, and whether it
// waits for the preanimation.
class WritingPanel : public QObject
{
    Q_OBJECT

public:
    WritingPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(WritingPanel)
    ~WritingPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    bool m_isOpen = false;
};

} // namespace ao::app
