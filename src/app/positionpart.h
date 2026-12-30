// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

#include <QTimer>

namespace ao::app {

// Where the player stands, and the list to pick another place from.
class PositionPart : public CourtroomPart
{
    Q_OBJECT

public:
    PositionPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    // Once it is known which positions there are.
    void moveOn();

    OpenState m_list{m_handlers, QStringLiteral("position"), this};
    // How many positions the player goes on, or back.
    int m_steps = 0;
    // Servers take only so many messages, so they hear of the last position once the player stops.
    QTimer m_tellServer;
};

} // namespace ao::app
