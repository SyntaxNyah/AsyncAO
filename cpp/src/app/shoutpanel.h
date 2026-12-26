#pragma once

#include "app/menu.h"
#include "app/panel.h"

namespace ao::app {

// The shouts that the next message can begin with.
class ShoutPanel : public Panel
{
    Q_OBJECT

public:
    ShoutPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    Menu m_menu{m_handlers, QStringLiteral("shouts"), this};
};

} // namespace ao::app
