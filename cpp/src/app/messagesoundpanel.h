#pragma once

#include "app/menu.h"
#include "app/panel.h"
#include "app/searchfield.h"

#include <QList>
#include <QString>

#include <optional>

namespace ao::app {

// The menu with the sounds for the next message.
class MessageSoundPanel : public Panel
{
    Q_OBJECT

public:
    MessageSoundPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void choose(const std::optional<QString> &sound);
    // Those of the list that have the search text in them.
    [[nodiscard]] QList<ui::Model::Entry> found() const;

    Menu m_menu{m_handlers, QStringLiteral("sounds"), this};
    // Searches the list, and can be a sound itself.
    SearchField m_search{m_handlers, m_screen, QStringLiteral("sounds"), this};
};

} // namespace ao::app
