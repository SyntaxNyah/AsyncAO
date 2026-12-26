#pragma once

#include "app/panel.h"

namespace ao::app {

// How the text of the next message looks and appears: its color, whether it goes on after the last one, and whether it
// waits for the preanimation.
class WritingPanel : public Panel
{
    Q_OBJECT

public:
    WritingPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    bool m_isOpen = false;
};

} // namespace ao::app
