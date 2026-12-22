#include "network/serverconnection.h"

#include "network/serversocket.h"

#include <QThread>

#include <utility>

namespace ao::network {

ServerConnection::ServerConnection(const QUrl &url, const ProxySettings &proxySettings, QThread &networkThread,
                                   QObject *parent)
    : QObject(parent), m_socket(new ServerSocket(url, proxySettings))
{
    m_socket->moveToThread(&networkThread);
    connect(m_socket.get(), &ServerSocket::opened, this, &ServerConnection::opened);
    connect(m_socket.get(), &ServerSocket::packetReceived, this, &ServerConnection::packetReceived);
    connect(m_socket.get(), &ServerSocket::closed, this, &ServerConnection::closed);
}

ServerConnection::~ServerConnection() = default;

void ServerConnection::open(std::chrono::milliseconds handshakeTimeout)
{
    ServerSocket *socket = m_socket.get();
    QMetaObject::invokeMethod(socket, [socket, handshakeTimeout] { socket->open(handshakeTimeout); });
}

void ServerConnection::close()
{
    QMetaObject::invokeMethod(m_socket.get(), &ServerSocket::close);
}

void ServerConnection::post(std::shared_ptr<const aolib::Outgoing> packet)
{
    ServerSocket *socket = m_socket.get();
    QMetaObject::invokeMethod(socket, [socket, packet = std::move(packet)] { socket->send(*packet); });
}

void ServerConnection::DeleteOnItsThread::operator()(ServerSocket *socket) const
{
    socket->deleteLater();
}

} // namespace ao::network

#include "moc_serverconnection.cpp"
