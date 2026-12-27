#pragma once

#include "app/menu.h"
#include "app/panel.h"

namespace ao::app {

// The next message: its text and its color, the name above it, whether it goes on after the last one, and how it goes
// with the preanimation.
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
