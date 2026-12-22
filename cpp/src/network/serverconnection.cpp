#include "network/serverconnection.h"

#include <QCoreApplication>
#include <QLoggingCategory>
#include <QNetworkRequest>
#include <QtConcurrentRun>

#include <utility>

namespace ao::network {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcNetwork, "ao.network", QtInfoMsg)

// Far above the largest real packet, a full music or character list.
constexpr quint64 maximumMessageBytes = 8ULL * 1024 * 1024;

QNetworkRequest handshakeRequest(const QUrl &url)
{
    const QString userAgent = QStringLiteral("%1/%2 (Desktop)")
                                  .arg(QCoreApplication::applicationName(), QCoreApplication::applicationVersion());
    QNetworkRequest request(url);
    request.setHeader(QNetworkRequest::UserAgentHeader, userAgent);
    return request;
}

} // namespace

ServerConnection::ServerConnection(QUrl url, ProxySettings proxySettings, std::chrono::milliseconds handshakeTimeout)
    : m_url(std::move(url)), m_proxySettings(std::move(proxySettings))
{
    m_socket.setMaxAllowedIncomingFrameSize(maximumMessageBytes);
    m_socket.setMaxAllowedIncomingMessageSize(maximumMessageBytes);
    m_handshakeTimer.setSingleShot(true);
    m_handshakeTimer.setInterval(handshakeTimeout);

    connect(&m_proxyWatcher, &QFutureWatcherBase::finished, this, &ServerConnection::openThroughProxy);
    connect(&m_socket, &QWebSocket::connected, this, &ServerConnection::onConnected);
    connect(&m_socket, &QWebSocket::disconnected, this, &ServerConnection::onDisconnected);
    connect(&m_socket, &QWebSocket::errorOccurred, this, &ServerConnection::onSocketError);
    connect(&m_socket, &QWebSocket::textMessageReceived, this, &ServerConnection::readFrame);
    connect(&m_handshakeTimer, &QTimer::timeout, this, &ServerConnection::onHandshakeTimeout);
}

ServerConnection::~ServerConnection()
{
    // The socket reports its own end while it is destroyed, when this object is already half gone.
    m_socket.disconnect(this);
}

void ServerConnection::open()
{
    m_handshakeTimer.start();
    m_proxyWatcher.setFuture(QtConcurrent::run(proxyFor, m_url, m_proxySettings));
}

void ServerConnection::openThroughProxy()
{
    if (m_finished) {
        return;
    }
    const auto proxy = m_proxyWatcher.result();
    if (!proxy) {
        finish(proxy.error());
        return;
    }
    m_socket.setProxy(*proxy);
    m_socket.open(handshakeRequest(m_url));
}

void ServerConnection::onConnected()
{
    m_handshakeTimer.stop();
    Q_EMIT opened();
}

void ServerConnection::onDisconnected()
{
    // During the handshake the error with the real reason still follows.
    const bool handshaking = m_handshakeTimer.isActive();
    if (!handshaking) {
        finish(closeError());
    }
}

void ServerConnection::onSocketError()
{
    finish(m_socket.errorString());
}

void ServerConnection::onHandshakeTimeout()
{
    finish(tr("The server did not answer in time."));
    m_socket.abort();
}

void ServerConnection::close()
{
    m_closeRequested = true;
    if (m_socket.state() == QAbstractSocket::ConnectedState) {
        m_socket.close(QWebSocketProtocol::CloseCodeGoingAway);
        return;
    }
    finish({});
    m_socket.abort();
}

void ServerConnection::send(const protocol::OutgoingPacket &packet)
{
    if (m_socket.state() != QAbstractSocket::ConnectedState) {
        qCWarning(lcNetwork) << "not connected, dropped packet" << QString::fromStdString(packet->header());
        return;
    }
    const auto frame = m_protocol.encode(*packet);
    if (!frame) {
        qCWarning(lcNetwork) << "cannot send packet" << QString::fromStdString(packet->header()) << ':'
                             << QString::fromStdString(frame.error().reason);
        return;
    }
    m_socket.sendTextMessage(QString::fromStdString(*frame));
}

void ServerConnection::readFrame(const QString &frame)
{
    const auto packet = m_protocol.receive(frame.toStdString());
    if (!packet) {
        const protocol::ProtocolError &error = packet.error();
        qCWarning(lcNetwork) << "ignored packet" << QString::fromStdString(error.header) << ':'
                             << QString::fromStdString(error.reason);
        return;
    }
    Q_EMIT packetReceived(*packet);
}

void ServerConnection::finish(const QString &error)
{
    if (m_finished) {
        return;
    }
    m_finished = true;
    m_handshakeTimer.stop();
    Q_EMIT closed(m_closeRequested ? QString() : error);
}

QString ServerConnection::closeError() const
{
    const QString reason = m_socket.closeReason();
    if (reason.isEmpty()) {
        return tr("The server closed the connection.");
    }
    return tr("The server closed the connection: %1").arg(reason);
}

} // namespace ao::network

#include "moc_serverconnection.cpp"
