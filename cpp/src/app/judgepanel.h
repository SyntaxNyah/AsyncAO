#pragma once

#include "app/courtview.h"
#include "app/panel.h"

namespace ao::app {

// The health of both sides, what a judge can do, and the announcements that everyone sees.
class JudgePanel : public Panel
{
    Q_OBJECT

public:
    JudgePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    CourtView m_view;
};

} // namespace ao::app
