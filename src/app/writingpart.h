// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

namespace ao::app {

// The next message: its text and its color, the name above it, whether it goes on after the last one, and how it goes
// with the preanimation.
class WritingPart : public CourtroomPart
{
    Q_OBJECT

public:
    WritingPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    OpenState m_list{m_handlers, QStringLiteral("color"), this};
};

} // namespace ao::app
