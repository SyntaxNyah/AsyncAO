// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/courtroompart.h"
#include "app/hotkeybuttons.h"
#include "app/panelplaces.h"
#include "app/pictures.h"
#include "stage/viewports.h"
#include "ui/screen.h"

#include <QList>
#include <QObject>

namespace ao::app {

// What every screen of a courtroom has, be it the one with the stage or a window with one panel: each part that a
// theme can put there, where the panels are, and the pictures and sounds that the theme asks for.
class CourtroomParts : public QObject
{
    Q_OBJECT

public:
    // Everything it is given outlives it. The viewports can only be on one screen; the others get none.
    CourtroomParts(ui::Screen &screen, Courtroom &courtroom, PanelPlaces &places, stage::Viewports *viewports,
                   Pictures &pictures, Hotkeys &hotkeys, QObject *page);
    Q_DISABLE_COPY_MOVE(CourtroomParts)
    ~CourtroomParts() override;

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    PanelPlaces &m_places;
    Handlers m_handlers;
    HotkeyButtons m_buttons;
    // This object is their parent and deletes them.
    QList<const CourtroomPart *> m_parts;
};

} // namespace ao::app
