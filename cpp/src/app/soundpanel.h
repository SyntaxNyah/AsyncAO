#pragma once

#include "app/handlers.h"
#include "config/settings.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The volumes on the page of a courtroom, by the names they have on the page of the settings.
class SoundPanel : public QObject
{
    Q_OBJECT

public:
    // Belongs to the page.
    SoundPanel(ui::Screen &screen, config::Settings &settings, QObject *page);
    Q_DISABLE_COPY_MOVE(SoundPanel)
    ~SoundPanel() override;

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    // The page has to show itself again.
    void changed();

private:
    config::Settings &m_settings;
    Handlers m_handlers;
};

} // namespace ao::app
