#pragma once

#include "app/commandhints.h"
#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The out-of-character chat.
class OocPanel : public QObject
{
    Q_OBJECT

public:
    OocPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(OocPanel)
    ~OocPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void list();

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    CommandHints m_hints;
    // The lines and the pieces of their texts.
    QHash<QString, QList<ui::Model::Entry>> m_lists;
};

} // namespace ao::app
