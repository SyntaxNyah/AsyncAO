#pragma once

#include "app/menu.h"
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

    Menu m_menu{m_handlers, QStringLiteral("position"), this};
    bool m_wantsNext = false;
};

} // namespace ao::app
