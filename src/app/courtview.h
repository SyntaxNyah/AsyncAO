// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/announcements.h"
#include "app/courtstate.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>

namespace ao::app {

// Shows the health of both sides and the announcements that everyone sees.
class CourtView : public QObject
{
    Q_OBJECT

public:
    // The announcements and the stage outlive the page.
    CourtView(ui::Screen &screen, const Announcements &announcements, const stage::Stage &stage, QObject *page);
    Q_DISABLE_COPY_MOVE(CourtView)
    ~CourtView() override;

    void addTo(ui::Model &model, const CourtState &state) const;

private:
    void showPictures();

    const Announcements &m_announcements;
    const stage::Stage &m_stage;
    // The background's own ones, over the stage.
    viewport::Viewport m_announcement{nullptr, viewport::Viewport::Ground::Clear, m_stage.time()};
    viewport::Viewport m_testimony{nullptr, viewport::Viewport::Ground::Clear, m_stage.time()};
    int m_shownNumber = 0;
    stage::SpritePointer m_shownTestimony;
};

} // namespace ao::app
