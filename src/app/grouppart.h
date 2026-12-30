// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"

#include <QTimer>

#include <optional>

namespace ao::app {

// The pair group of the player, and the invitation to one. Everything the player does in it is a command to the server.
class GroupPart : public CourtroomPart
{
    Q_OBJECT

public:
    GroupPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
    // Or accepts, when that player has invited this one.
    void invite(int player);

private:
    void handleInput();
    void onInvitationChanged();
    void onGroupChanged();
    void sendName();

    // What the player types, until their group is called that.
    std::optional<QString> m_typedName;
    // Updates the seconds that are left to answer an invitation.
    QTimer m_countdown{this};
};

} // namespace ao::app
