#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QTimer>

#include <optional>

namespace ao::app {

// The pair group of the player, and the invitation to one. Everything the player does in it is a command to the server.
class GroupPanel : public QObject
{
    Q_OBJECT

public:
    GroupPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(GroupPanel)
    ~GroupPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;
    // Or accepts, when that player has invited this one.
    void invite(int player);

Q_SIGNALS:
    void changed();

private:
    void handleInput();
    void followInvitation();
    void followGroup();
    void sendName();
    [[nodiscard]] QString nameOf(int player) const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // What the player types, until their group is called that.
    std::optional<QString> m_typedName;
    // For the seconds that are left.
    QTimer m_countdown{this};
};

} // namespace ao::app
