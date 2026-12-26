#pragma once

#include "app/panel.h"

#include <QTimer>

#include <optional>

namespace ao::app {

// The pair group of the player, and the invitation to one. Everything the player does in it is a command to the server.
class GroupPanel : public Panel
{
    Q_OBJECT

public:
    GroupPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
    // Or accepts, when that player has invited this one.
    void invite(int player);

private:
    void handleInput();
    void followInvitation();
    void followGroup();
    void sendName();
    [[nodiscard]] QString nameOf(int player) const;

    // What the player types, until their group is called that.
    std::optional<QString> m_typedName;
    // For the seconds that are left.
    QTimer m_countdown{this};
};

} // namespace ao::app
