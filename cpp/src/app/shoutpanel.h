#pragma once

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
    // The list of the custom shouts.
    bool m_isListOpen = false;
};

} // namespace ao::app
