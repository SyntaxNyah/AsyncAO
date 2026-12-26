#pragma once

#include "app/panel.h"

namespace ao::app {

// The volumes on the page of a courtroom, by the names they have on the page of the settings.
class SoundPanel : public Panel
{
    Q_OBJECT

public:
    SoundPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
};

} // namespace ao::app
