#pragma once

#include "app/courtroom.h"
#include "app/courtview.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The health of both sides, what a judge can do, and the announcements that everyone sees.
class JudgePanel : public QObject
{
    Q_OBJECT

public:
    JudgePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(JudgePanel)
    ~JudgePanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

private:
    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    CourtView m_view;
};

} // namespace ao::app
