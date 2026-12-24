#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

namespace ao::app {

// The areas of the server, and going to another one.
class AreaPanel : public QObject
{
    Q_OBJECT

public:
    AreaPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(AreaPanel)
    ~AreaPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    // The id is the number of the list and the index in it.
    void go(const QString &id);

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    QString m_search;
};

} // namespace ao::app
