#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QList>
#include <QObject>

namespace ao::app {

// The log of what was said on the stage.
class LogPanel : public QObject
{
    Q_OBJECT

public:
    LogPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(LogPanel)
    ~LogPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void list();
    void relist();
    // Whether the player's search and filter leave it in.
    [[nodiscard]] bool isWanted(const LogLine &line) const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    QString m_search;
    // A kind of line or a color of the text, by the names that themes use; empty for everything.
    QString m_filter;
    // The page builds its model often, so these are only made when the log changes.
    ui::Model m_lists;
};

} // namespace ao::app
