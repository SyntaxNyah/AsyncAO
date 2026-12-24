#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// What the next message does to the scene: flash, shake, slide, and an effect that the character or the server brings.
class EffectPanel : public QObject
{
    Q_OBJECT

public:
    EffectPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(EffectPanel)
    ~EffectPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    bool m_isOpen = false;
};

} // namespace ao::app
