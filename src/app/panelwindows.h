// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/panelplaces.h"
#include "app/panelwindow.h"
#include "app/pictures.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QHash>
#include <QObject>
#include <QPointF>
#include <QPointer>
#include <QQuickWindow>

#include <memory>

namespace ao::app {

// Opens a window for every panel that the player pulls out of the courtroom, and takes it back where it is dropped.
class PanelWindows : public QObject
{
    Q_OBJECT

public:
    PanelWindows(std::shared_ptr<const ui::Theme> theme, std::shared_ptr<Courtroom> courtroom,
                 std::shared_ptr<PanelPlaces> places, Pictures &pictures, Hotkeys &hotkeys, QQuickWindow &mainWindow);
    Q_DISABLE_COPY_MOVE(PanelWindows)
    ~PanelWindows() override;

    // The screen of the main window, where panels come from and go back to.
    void setHome(ui::Screen &screen);

Q_SIGNALS:
    void opened(ao::ui::Screen &screen);

private:
    void updateWindows();
    void add(const QString &panel);
    void connectDrags(ui::Screen &screen);
    void drag(const QString &panel, QPointF pointer);
    void drop(const QString &panel, QPointF pointer);
    [[nodiscard]] bool isOverPlace(const QString &panel, QPointF pointer) const;

    std::shared_ptr<const ui::Theme> m_theme;
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    Pictures &m_pictures;
    Hotkeys &m_hotkeys;
    QQuickWindow &m_mainWindow;
    QPointer<ui::Screen> m_home;
    QHash<QString, PanelWindow *> m_windows;
    // The one that is dragged, and where the pointer holds its window.
    QString m_dragged;
    QPointF m_hold;
};

} // namespace ao::app
