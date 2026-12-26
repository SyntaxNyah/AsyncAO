#pragma once

#include "ui/theme.h"

#include <QHash>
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
    enum class Place {
        Tab,
        Window,
        // Over the stage.
        Over,
        Closed,
    };

    [[nodiscard]] Place of(const QString &panel) const { return m_places.value(panel, Place::Tab); }
    [[nodiscard]] QStringList inWindows() const;
    void put(const QString &panel, Place place);
    // Back to where it was before the player opened it there.
    void close(const QString &panel);
    // Puts it there, or closes it when it is there.
    void toggle(const QString &panel, Place place);

    // Where a window of it was last; empty when it never had one.
    [[nodiscard]] QRect windowOf(const QString &panel) const { return m_windows.value(panel); }
    void keepWindow(const QString &panel, const QRect &place) { m_windows.insert(panel, place); }

    // The tab that is open. While the chosen one is in a window, it is the one beside it.
    [[nodiscard]] QString open(const QStringList &tabs) const;
    void choose(const QString &tab);
    // Brings it before the player, wherever it is.
    void show(const QString &panel);

    // The one the player drags right now, and whether it is where it can be dropped.
    void drag(const QString &panel, bool isOverPlace);
    void endDrag() { drag({}, false); }

    void addTo(ui::Model &model) const;
    // What themes can do with panels, on any page.
    void handleActions(Handlers &handlers);

Q_SIGNALS:
    void changed();

private:
    QHash<QString, Place> m_places{{QStringLiteral("evidence"), Place::Closed},
                                   {QStringLiteral("pairing"), Place::Closed},
                                   {QStringLiteral("style"), Place::Closed},
                                   {QStringLiteral("commands"), Place::Closed},
                                   {QStringLiteral("server"), Place::Closed}};
    QHash<QString, QRect> m_windows;
    // Those that the player has opened from nothing.
    QStringList m_opened;
    QString m_chosen = QStringLiteral("log");
    QString m_dragged;
    bool m_isOverPlace = false;
};

} // namespace ao::app
