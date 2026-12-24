#pragma once

#include "app/courtroom.h"
#include "ui/screen.h"

#include <QList>
#include <QObject>

namespace ao::app {

// The log of what was said on the stage.
class LogPanel : public QObject
{
    Q_OBJECT

public:
    LogPanel(Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(LogPanel)
    ~LogPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void list();

    Courtroom &m_courtroom;
    // The page builds its model often, so these are only made when the log changes.
    ui::Model m_lists;
};

} // namespace ao::app
