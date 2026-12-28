// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/theme.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QRect>
#include <QString>
#include <QStringList>

namespace ao::app {

class Handlers;

// Where the player has put the panels of the courtroom, by the names that the theme gives them.
class PanelPlaces : public QObject
{
    Q_OBJECT

public:
    using Place = ui::PanelPlace;

    // The panels that the theme has, in its order.
    void setPanels(const QList<ui::PanelInfo> &panels);
    [[nodiscard]] Place of(const QString &panel) const;
    [[nodiscard]] QStringList inWindows() const;
    void put(const QString &panel, Place place);
    // Back into the tabs, or away when the theme does not have it there.
    void close(const QString &panel);
    // Puts it there, or closes it when it is there.
    void toggle(const QString &panel, Place place);

    // Where a window of it was last; empty when it never had one.
    [[nodiscard]] QRect windowOf(const QString &panel) const { return m_windows.value(panel); }
    void keepWindow(const QString &panel, const QRect &place) { m_windows.insert(panel, place); }

    // The tab that is open. While the chosen one is in a window, it is the one beside it.
    [[nodiscard]] QString open() const;
    void choose(const QString &tab);
    // Brings it before the player, wherever it is.
    void show(const QString &panel);
    // Shows the panels that the theme wants to see with this action.
    void showFor(const QString &action);

    // The one the player drags right now, and whether it is where it can be dropped.
    void drag(const QString &panel, bool isOverPlace);
    void endDrag() { drag({}, false); }

    void addTo(ui::Model &model) const;
    // What themes can do with panels, on any page.
    void handleActions(Handlers &handlers);

Q_SIGNALS:
    void changed();

private:
    // A panel that the theme does not name is a tab.
    [[nodiscard]] ui::PanelInfo infoOf(const QString &panel) const;

    QList<ui::PanelInfo> m_panels;
    // Only the panels that the player has moved away from where the theme has them.
    QHash<QString, Place> m_places;
    QHash<QString, QRect> m_windows;
    QString m_chosen;
    QString m_dragged;
    bool m_isOverPlace = false;
};

} // namespace ao::app
