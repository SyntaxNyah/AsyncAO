#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QList>
#include <QObject>
#include <QString>

#include <optional>

namespace ao::app {

// The menu with the sounds for the next message.
class MessageSoundPanel : public QObject
{
    Q_OBJECT

public:
    MessageSoundPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(MessageSoundPanel)
    ~MessageSoundPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void choose(const std::optional<QString> &sound);
    // Those of the list that have the search text in them.
    [[nodiscard]] QList<ui::Model::Entry> found() const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    bool m_isOpen = false;
    // Searches the list, and can be a sound itself.
    QString m_text;
};

} // namespace ao::app
