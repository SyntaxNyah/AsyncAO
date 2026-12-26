#pragma once

#include "app/panel.h"

namespace ao::app {

// What the next message does to the scene: flash, shake, slide, and an effect that the character or the server brings.
class EffectPanel : public Panel
{
    Q_OBJECT

public:
    EffectPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    bool m_isOpen = false;
};

} // namespace ao::app
