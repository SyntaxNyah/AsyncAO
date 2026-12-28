// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/searchtext.h"

#include <QList>
#include <QSet>
#include <QString>

namespace ao::app {

// The songs of the server, and playing one for everybody.
class MusicPart : public CourtroomPart
{
    Q_OBJECT

public:
    MusicPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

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

    SearchText m_search{m_handlers, m_screen, QStringLiteral("music"), this};
    // Names of the headings.
    QSet<QString> m_closed;
    bool m_showsFavorites = true;
    // Counts the server's lists, so that an id names a song of one of them.
    int m_revision = 0;
    QList<ui::Model::Entry> m_entries;
};

} // namespace ao::app
