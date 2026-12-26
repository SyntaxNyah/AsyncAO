#pragma once

#include "app/menu.h"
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
    Menu m_menu{m_handlers, QStringLiteral("color"), this};
};

} // namespace ao::app
