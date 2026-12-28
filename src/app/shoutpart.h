// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

namespace ao::app {

// The shouts that the next message can begin with.
class ShoutPart : public CourtroomPart
{
    Q_OBJECT

public:
    ShoutPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    OpenState m_list{m_handlers, QStringLiteral("shouts"), this};
};

} // namespace ao::app
