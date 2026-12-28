// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

namespace ao::app {

// What the next message does to the scene: flash, shake, slide, and an effect that the character or the server brings.
class EffectPart : public CourtroomPart
{
    Q_OBJECT

public:
    EffectPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    OpenState m_list{m_handlers, QStringLiteral("effects"), this};
};

} // namespace ao::app
