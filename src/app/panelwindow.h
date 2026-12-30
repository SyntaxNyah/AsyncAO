// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/courtroomparts.h"
#include "app/panelplaces.h"
#include "app/pictures.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QQuickWindow>
#include <QString>

#include <memory>

namespace ao::app {

// A panel of the courtroom in a window of its own, which the player can put anywhere.
class PanelWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView screenName{"panel"};

    // The panel has the name that the theme gives it.
    PanelWindow(const std::shared_ptr<const ui::Theme> &theme, const QString &panel,
                std::shared_ptr<Courtroom> courtroom, std::shared_ptr<PanelPlaces> places, Pictures &pictures,
                Hotkeys &hotkeys);
    Q_DISABLE_COPY_MOVE(PanelWindow)
    ~PanelWindow() override;

    [[nodiscard]] ui::Screen &page() const { return *m_screen; }

Q_SIGNALS:
    // The player moves the window by its title bar.
    void titleDragged(QPointF pointer);
    void titleDropped(const QString &panel, QPointF pointer);

protected:
    bool nativeEvent(const QByteArray &type, void *message, qintptr *result) override;
    void resizeEvent(QResizeEvent *event) override;

private:
    void showPanel();

    QString m_panel;
    bool m_isMoved = false;
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    // Belongs to the window, and the parts to it.
    ui::Screen *m_screen = nullptr;
    CourtroomParts *m_parts = nullptr;
};

} // namespace ao::app
