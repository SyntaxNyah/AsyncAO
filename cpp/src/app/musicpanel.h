#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"
#include "values/search.h"

#include <QList>
#include <QObject>
#include <QSet>
#include <QString>

namespace ao::app {

// The songs of the server, and playing one for everybody.
class MusicPanel : public QObject
{
    Q_OBJECT

public:
    MusicPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(MusicPanel)
    ~MusicPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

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

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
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
