#include "app/connections.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::PlayerSession;
using courtroom::ServerSession;
using network::ServerConnection;

Connection::Connection(const ServerAddress &address, QThread *networkThread, QThread *courtroomThread)
    : m_firstPlayer(PlayerSession::create(courtroomThread)), m_networkThread(networkThread),
      m_socket(new ServerConnection(address.url, address.proxy)),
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
    m_server->deleteLater();
    // The thread still deletes the socket before it ends, and nobody has to wait for that.
    m_socket->deleteLater();
    m_networkThread->quit();
}

Connections::Connections(QObject *parent) : QObject(parent), m_courtroomThread(startThread(u"courtroom"_s)) { }

Connections::~Connections()
{
    const QList<QThread *> threads = findChildren<QThread *>(Qt::FindDirectChildrenOnly);
    for (QThread *thread : threads) {
        thread->quit();
    }
    for (QThread *thread : threads) {
        thread->wait();
    }
}

QThread *Connections::startThread(const QString &name)
{
    auto *thread = new QThread(this);
    thread->setObjectName(name);
    connect(thread, &QThread::finished, thread, &QObject::deleteLater);
    thread->start();
    return thread;
}

std::unique_ptr<Connection> Connections::create(const ServerAddress &address)
{
    QThread *networkThread = startThread(u"network "_s + address.url.host());
    std::unique_ptr<Connection> connection(new Connection(address, networkThread, m_courtroomThread));
    // It is over when it closed or is gone, whichever comes first.
    const auto isOpen = std::make_shared<bool>(true);
    const auto end = [this, isOpen] {
        if (std::exchange(*isOpen, false)) {
            --m_openCount;
            Q_EMIT openChanged();
        }
    };
    connect(connection.get(), &Connection::closed, this, end);
    connect(connection.get(), &QObject::destroyed, this, end);
    ++m_openCount;
    Q_EMIT openChanged();
    return connection;
}

std::shared_ptr<PlayerSession> Connections::createPlayer()
{
    return PlayerSession::create(m_courtroomThread);
}

} // namespace ao::app

#include "moc_connections.cpp"
