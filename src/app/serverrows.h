// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/savedservers.h"
#include "app/servertext.h"
#include "network/serverlist.h"
#include "ui/theme.h"
#include "values/search.h"

#include <QHash>
#include <QList>
#include <QString>
#include <QUrl>

#include <optional>

namespace ao::app {

// A server as the list shows it, whether the public lists, the player or both name it.
struct ShownServer
{
    network::ServerListEntry entry;
    // Where it is reached. Empty for one that only takes the old connection type.
    QUrl url;
    // Tells servers apart: the address without its scheme when there is no url.
    QString id;
    // Under which address the player saved it; empty when they did not.
    QUrl savedAs;
    bool isListed = false;
    // The description without extra spaces, and on one line.
    QString about;
    QString line;
    // When the player was there last.
    QString visit;

    [[nodiscard]] bool isJoinable() const { return !url.isEmpty(); }
    // The public lists name their servers themselves, so only the player's own can be changed.
    [[nodiscard]] bool canEdit() const { return !savedAs.isEmpty() && !isListed; }
};

// What the player did to the list, which decides how its rows look.
struct ListState
{
    values::Search search;
    QString marked;
    bool isOpen = false;
    bool showsOld = false;
    bool isLoading = false;
    bool isFailed = false;
    QString edited;
    QString joining;
    bool isByAddress = false;
};

struct ServerCounts
{
    qsizetype servers = 0;
    qsizetype players = 0;
    // The number of servers that only support the old connection type.
    qsizetype old = 0;
};

// The servers of the public lists and those of the player, and the rows that show them.
class ServerRows
{
public:
    void setPublic(const QList<network::ServerListEntry> &servers);
    // Today decides between "yesterday" and "2 days ago".
    void setSaved(const QList<SavedServer> &saved, const QList<ServerVisit> &visits, QDate today);

    [[nodiscard]] bool hasPublic() const { return !m_public.isEmpty(); }
    [[nodiscard]] const ShownServer *find(const QString &id) const;
    [[nodiscard]] ServerCounts counts(bool showsOld) const;
    // The servers that are shown, from top to bottom.
    [[nodiscard]] QStringList ids(const ListState &state) const;
    [[nodiscard]] QList<ui::Model::Entry> rows(const ListState &state) const;

private:
    struct Groups
    {
        QList<const ShownServer *> saved;
        QList<const ShownServer *> open;
        QList<const ShownServer *> visited;
        QList<const ShownServer *> old;
        // Servers with the old connection type that would be found but are not shown.
        qsizetype hidden = 0;
    };

    void merge();
    [[nodiscard]] Groups groups(const ListState &state) const;

    QList<network::ServerListEntry> m_public;
    QList<SavedServer> m_saved;
    QList<ServerVisit> m_visits;
    QDate m_today;
    // Made from the four above. The saved ones are in the player's order, the others as the public list has them.
    QList<ShownServer> m_savedServers;
    QList<ShownServer> m_servers;
    QList<ShownServer> m_visitedServers;
};

} // namespace ao::app
