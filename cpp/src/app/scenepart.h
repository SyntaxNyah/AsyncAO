#pragma once

#include "app/clocktexts.h"
#include "app/courtroompart.h"
#include "app/stageview.h"

namespace ao::app {

// What happens in the courtroom: who speaks, what is shown, the clocks, and what the server has to say.
class ScenePart : public CourtroomPart
{
    Q_OBJECT

public:
    // The viewports can only be on one screen; the others get none.
    ScenePart(ui::Screen &screen, Courtroom &courtroom, stage::Viewports *viewports, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    ClockTexts m_clocks;
    StageView m_view;
};

} // namespace ao::app
