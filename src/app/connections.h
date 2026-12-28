// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/serversession.h"
#include "network/serverconnection.h"

#include <QObject>
#include <QString>
#include <QThread>
#include <QUrl>

#include <memory>

namespace ao::app {

struct ServerAddress
{
    QUrl url;
    network::ProxySettings proxy;
    // How this server recognises a banned player.
    QString hardwareId;
};

// One socket to a server and everything behind it. It lives on the GUI thread. The socket has a thread of its own, so
// that a slow or busy server never holds up another one; it talks directly to the courtroom thread.
class Connection : public QObject
{
    Q_OBJECT

public:
    // Connect to the signals of both sessions before opening it.
    [[nodiscard]] const courtroom::ServerSession *server() const { return m_server; }
    [[nodiscard]] const std::shared_ptr<courtroom::PlayerSession> &firstPlayer() const { return m_firstPlayer; }

    void open() { Q_EMIT openRequested(); }
    void close() { Q_EMIT closeRequested(); }
    // For servers that allow several players on one socket; any other server needs another connection. Connect to the
    // player before adding it.
    [[nodiscard]] std::shared_ptr<courtroom::PlayerSession> createPlayer() const
    {
        return courtroom::PlayerSession::create(m_firstPlayer->thread());
    }
    void addPlayer(const std::shared_ptr<courtroom::PlayerSession> &player) { Q_EMIT playerAdded(player); }
    void removePlayer(const std::shared_ptr<courtroom::PlayerSession> &player) { Q_EMIT playerRemoved(player); }

    Q_DISABLE_COPY_MOVE(Connection)
    ~Connection() override;

Q_SIGNALS:
    // Once, after everything the server had sent; the error is empty when the player ended it.
    void closed(const QString &error);

    void openRequested();
    void closeRequested();
    void playerAdded(const std::shared_ptr<ao::courtroom::PlayerSession> &player);
    void playerRemoved(const std::shared_ptr<ao::courtroom::PlayerSession> &player);

private:
    friend class Connections;
    Connection(const ServerAddress &address, QThread *networkThread, QThread *courtroomThread);

    std::shared_ptr<courtroom::PlayerSession> m_firstPlayer;
    // Ends by itself after this connection.
    QThread *m_networkThread = nullptr;
    // Each is deleted on its own thread.
    network::ServerConnection *m_socket = nullptr;
    courtroom::ServerSession *m_server = nullptr;
};

// Makes connections and owns their threads: one for each socket, and the courtroom thread for all of them. There can be
// any number of connections, to different servers or to the same one. All of them and their players have to be gone
// before this is.
class Connections : public QObject
{
    Q_OBJECT

public:
    explicit Connections(QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Connections)
    ~Connections() override;

Q_SIGNALS:
    void openChanged();

public:
    [[nodiscard]] std::unique_ptr<Connection> create(const ServerAddress &address);
    // Whether any connection is still open or being opened.
    [[nodiscard]] bool isAnyOpen() const { return m_openCount > 0; }

private:
    QThread *startThread(const QString &name);

    QThread *m_courtroomThread = nullptr;
    int m_openCount = 0;
};

} // namespace ao::app
