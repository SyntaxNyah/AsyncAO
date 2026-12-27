#pragma once

#include "app/panel.h"

namespace ao::app {

// The emotes of the character, and choosing one.
class EmotePanel : public Panel
{
    Q_OBJECT

public:
    EmotePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
};

} // namespace ao::app
