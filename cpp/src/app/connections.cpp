#include "app/connections.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::PlayerSession;
using courtroom::ServerSession;
using network::ServerConnection;

Connection::Connection(const ServerAddress &address, QThread *networkThread, QThread *courtroomThread)
    : m_firstPlayer(PlayerSession::create(courtroomThread)), m_socket(new ServerConnection(address.url, address.proxy)),
      m_server(new ServerSession(address.hardwareId, m_firstPlayer))
{
    m_socket->moveToThread(networkThread);
    m_server->moveToThread(courtroomThread);

    connect(m_socket, &ServerConnection::packetReceived, m_server, &ServerSession::receive, Qt::QueuedConnection);
    connect(m_server, &ServerSession::packetReady, m_socket, &ServerConnection::send, Qt::QueuedConnection);
    connect(m_server, &ServerSession::closeRequested, m_socket, &ServerConnection::close, Qt::QueuedConnection);

    connect(this, &Connection::openRequested, m_socket, &ServerConnection::open, Qt::QueuedConnection);
    connect(this, &Connection::closeRequested, m_socket, &ServerConnection::close, Qt::QueuedConnection);
    connect(this, &Connection::playerAdded, m_server, &ServerSession::addPlayer, Qt::QueuedConnection);
    connect(this, &Connection::playerRemoved, m_server, &ServerSession::removePlayer, Qt::QueuedConnection);
    // By way of the session, so that it does not overtake the last packets, such as the reason for a kick.
    connect(m_socket, &ServerConnection::closed, m_server, &ServerSession::end, Qt::QueuedConnection);
    connect(m_server, &ServerSession::ended, this, &Connection::closed, Qt::QueuedConnection);
}

Connection::~Connection()
{
    m_socket->deleteLater();
    m_server->deleteLater();
}

Connections::Connections()
{
    m_networkThread.setObjectName(u"network"_s);
    m_courtroomThread.setObjectName(u"courtroom"_s);
    m_networkThread.start();
    m_courtroomThread.start();
}

Connections::~Connections()
{
    m_networkThread.quit();
    m_courtroomThread.quit();
    m_networkThread.wait();
    m_courtroomThread.wait();
}

std::unique_ptr<Connection> Connections::create(const ServerAddress &address)
{
    return std::unique_ptr<Connection>(new Connection(address, &m_networkThread, &m_courtroomThread));
}

std::shared_ptr<PlayerSession> Connections::createPlayer()
{
    return PlayerSession::create(&m_courtroomThread);
}

} // namespace ao::app

#include "moc_connections.cpp"
