#pragma once

#include "app/clockpanel.h"
#include "app/panel.h"
#include "app/stageview.h"

namespace ao::app {

// What happens in the courtroom: who speaks, what is shown, the clocks, and what the server has to say.
class ScenePanel : public Panel
{
    Q_OBJECT

public:
    // The viewports can only be on one screen; the others get none.
    ScenePanel(ui::Screen &screen, Courtroom &courtroom, stage::Viewports *viewports, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    ClockPanel m_clocks;
    StageView m_view;
};

} // namespace ao::app
