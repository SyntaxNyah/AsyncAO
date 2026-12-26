#pragma once

#include "app/panel.h"

namespace ao::app {

// Where the player stands, and the list to pick another place from.
class PositionPanel : public Panel
{
    Q_OBJECT

public:
    PositionPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    // Once it is known which positions there are.
    void moveOn();

    bool m_isListOpen = false;
    bool m_wantsNext = false;
};

} // namespace ao::app
