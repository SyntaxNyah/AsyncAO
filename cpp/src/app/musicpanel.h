#pragma once

#include "app/panel.h"
#include "values/search.h"

#include <QList>
#include <QSet>
#include <QString>

namespace ao::app {

// The songs of the server, and playing one for everybody.
class MusicPanel : public Panel
{
    Q_OBJECT

public:
    MusicPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void handleInput();
    void list();
    void relist();
    // Nothing for an id of an older list.
    [[nodiscard]] QString entryOf(const QString &id) const;
    void setAllOpen(bool isOpen);
    [[nodiscard]] QStringList favorites() const;
    void toggleFavorite(const QString &song);
    void playAny();
    // The first one with this in its name.
    void playNamed(const QString &name);

    QString m_searchText;
    values::Search m_search;
    // Names of the headings.
    QSet<QString> m_closed;
    bool m_showsFavorites = true;
    // Counts the server's lists, so that an id names a song of one of them.
    int m_revision = 0;
    QList<ui::Model::Entry> m_entries;
};

} // namespace ao::app
