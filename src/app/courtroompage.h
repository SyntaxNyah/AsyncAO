// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/courtroomparts.h"
#include "app/panelplaces.h"
#include "app/pictures.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

#include <memory>

namespace ao::app {

// The main screen of a courtroom.
class CourtroomPage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom, std::shared_ptr<PanelPlaces> places,
                  Pictures &pictures, Hotkeys &hotkeys);
    Q_DISABLE_COPY_MOVE(CourtroomPage)
    ~CourtroomPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void show();

    ui::Screen &m_screen;
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    CourtroomParts m_parts;
};

} // namespace ao::app
