// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"

#include <QDateTime>
#include <QList>
#include <QString>
#include <QUrl>

#include <optional>

namespace ao::app {

struct SavedServer
{
    QString name;
    QUrl url;
    QString description;
};

struct ServerVisit
{
    QString name;
    QUrl url;
    QDateTime at;
};

// The servers the player saved, in their order, and the ones they were on. The settings hold both; this reads and
// writes them there.
class SavedServers
{
public:
    // More than this are not kept.
    static constexpr qsizetype mostSaved = 500;
    static constexpr qsizetype mostVisits = 100;

    explicit SavedServers(config::Settings &settings) : m_settings(settings) { }
    ~SavedServers() = default;
    Q_DISABLE_COPY_MOVE(SavedServers)

    [[nodiscard]] QList<SavedServer> saved() const;
    // A server that is saved already gets the new name and text.
    void save(const SavedServer &server);
    void remove(const QUrl &url);
    // False when another saved server has the new address already.
    [[nodiscard]] bool change(const QUrl &url, const SavedServer &server);
    // Towards the end of the list for a positive number of places.
    void move(const QUrl &url, qsizetype steps);

    // To share with others, in the format of AsyncAO 2.
    [[nodiscard]] QByteArray asText() const;
    // Adds the servers of such a text that are not saved yet and says how many; nothing when it is no such text.
    [[nodiscard]] std::optional<qsizetype> addFromText(const QByteArray &text);

    // The last one first.
    [[nodiscard]] QList<ServerVisit> visits() const;
    void visited(const ServerVisit &visit);

private:
    void write(const QList<SavedServer> &servers);

    config::Settings &m_settings;
};

} // namespace ao::app
