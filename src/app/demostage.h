// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/clocktexts.h"
#include "app/courtview.h"
#include "app/demoplayer.h"
#include "app/pictures.h"
#include "app/stageview.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The scene of a demo on a screen: the stage with its chatbox, and what else everyone in the courtroom saw.
class DemoStage : public QObject
{
    Q_OBJECT

public:
    // All of them outlive it. The player's stage can only be on one screen.
    DemoStage(ui::Screen &screen, DemoPlayer &player, Pictures &pictures, QObject *parent);
    Q_DISABLE_COPY_MOVE(DemoStage)
    ~DemoStage() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    DemoPlayer &m_player;
    CourtView m_court;
    ClockTexts m_clocks;
    StageView m_view;
};

} // namespace ao::app
