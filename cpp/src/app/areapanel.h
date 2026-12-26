#pragma once

#include "app/panel.h"
#include "app/searchfield.h"

#include <QString>

namespace ao::app {

// The areas of the server, and going to another one.
class AreaPanel : public Panel
{
    Q_OBJECT

public:
    AreaPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    // The id is the number of the list and the index in it.
    void go(const QString &id);

    SearchField m_search{m_handlers, m_screen, QStringLiteral("areas"), this};
};

} // namespace ao::app
