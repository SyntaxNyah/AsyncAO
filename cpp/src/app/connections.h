#pragma once

#include "courtroom/serversession.h"
#include "network/serverconnection.h"

#include <QObject>
#include <QThread>
#include <QUrl>

#include <memory>
#include <string>

namespace ao::app {

struct ServerAddress
{
    QUrl url;
    network::ProxySettings proxy;
    // How this server recognises a banned player.
    std::string hardwareId;
};

// One socket to a server and everything behind it. It lives on the GUI thread and hands the work to the network and
// the courtroom thread, which talk to each other directly.
class Connection : public QObject
{
    Q_OBJECT

public:
    // Connect to the signals of both sessions before opening it.
    [[nodiscard]] const courtroom::ServerSession *server() const { return m_server; }
    [[nodiscard]] const std::shared_ptr<courtroom::PlayerSession> &firstPlayer() const { return m_firstPlayer; }

    void open() { Q_EMIT openRequested(); }
    void close() { Q_EMIT closeRequested(); }
    // For servers that allow several players on one socket; any other server needs another connection.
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
    // Each is deleted on its own thread.
    network::ServerConnection *m_socket = nullptr;
    courtroom::ServerSession *m_server = nullptr;
};

// The network and the courtroom thread, which all connections share. There can be any number of connections, to
// different servers or to the same one. All of them and their players have to be gone before this is.
class Connections
{
public:
    Connections();
    Q_DISABLE_COPY_MOVE(Connections)
    ~Connections();

    [[nodiscard]] std::unique_ptr<Connection> create(const ServerAddress &address);
    // For Connection::addPlayer().
    [[nodiscard]] std::shared_ptr<courtroom::PlayerSession> createPlayer();

private:
    QThread m_networkThread;
    QThread m_courtroomThread;
};

} // namespace ao::app
