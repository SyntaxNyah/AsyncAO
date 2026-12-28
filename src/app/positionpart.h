// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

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
    bool m_wantsNext = false;
};

} // namespace ao::app
