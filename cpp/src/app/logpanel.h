#pragma once

#include "app/panel.h"
#include "app/searchfield.h"

#include <QList>

namespace ao::app {

// The log of what was said on the stage.
class LogPanel : public Panel
{
    Q_OBJECT

public:
    LogPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void list();
    void relist();
    // Whether the player's search and filter leave it in.
    [[nodiscard]] bool isWanted(const LogLine &line) const;

    SearchField m_search{m_handlers, m_screen, QStringLiteral("log"), this};
    // A kind of line or a color of the text, by the names that themes use; empty for everything.
    QString m_filter;
    // The page builds its model often, so these are only made when the log changes.
    ui::Model m_lists;
};

} // namespace ao::app
