// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/courtview.h"

namespace ao::app {

// The health of both sides, what a judge can do, and the announcements that everyone sees.
class JudgePart : public CourtroomPart
{
    Q_OBJECT

public:
    JudgePart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    CourtView m_view;
};

} // namespace ao::app
