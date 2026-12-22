#include "network/serversocket.h"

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

ServerSocket::ServerSocket(QUrl url, ProxySettings proxySettings)
    : m_url(std::move(url)), m_proxySettings(std::move(proxySettings))
{
    m_socket.setMaxAllowedIncomingFrameSize(maximumMessageBytes);
    m_socket.setMaxAllowedIncomingMessageSize(maximumMessageBytes);
    m_handshakeTimer.setSingleShot(true);

    connect(&m_socket, &QWebSocket::connected, this, [this] {
        m_handshakeTimer.stop();
        Q_EMIT opened();
    });
    connect(&m_socket, &QWebSocket::textMessageReceived, this, &ServerSocket::readFrame);
    connect(&m_socket, &QWebSocket::errorOccurred, this, [this] { finish(m_socket.errorString()); });
    connect(&m_socket, &QWebSocket::disconnected, this, [this] {
        // During the handshake the error with the real reason still follows.
        const bool handshaking = m_handshakeTimer.isActive();
        if (!handshaking) {
            finish(closeError());
        }
    });
    connect(&m_handshakeTimer, &QTimer::timeout, this, [this] {
        finish(tr("The server did not answer in time."));
        m_socket.abort();
    });
}

ServerSocket::~ServerSocket()
{
    // The socket reports its own end while it is destroyed, when this object is already half gone.
    m_socket.disconnect(this);
}

void ServerSocket::open(std::chrono::milliseconds handshakeTimeout)
{
    m_handshakeTimer.start(handshakeTimeout);
    QtConcurrent::run(proxyFor, m_url, m_proxySettings)
        .then(this, [this](const std::expected<QNetworkProxy, QString> &proxy) {
            if (!proxy) {
                finish(proxy.error());
                return;
            }
            openThrough(*proxy);
        });
}

void ServerSocket::openThrough(const QNetworkProxy &proxy)
{
    if (m_finished) {
        return;
    }
    m_socket.setProxy(proxy);
    m_socket.open(handshakeRequest(m_url));
}

void ServerSocket::close()
{
    m_closeRequested = true;
    if (m_socket.state() == QAbstractSocket::ConnectedState) {
        m_socket.close(QWebSocketProtocol::CloseCodeGoingAway);
        return;
    }
    finish({});
    m_socket.abort();
}

void ServerSocket::send(const aolib::Outgoing &packet)
{
    if (m_socket.state() != QAbstractSocket::ConnectedState) {
        qCWarning(lcNetwork) << "not connected, dropped packet" << QString::fromStdString(packet.header());
        return;
    }
    const auto frame = m_protocol.encode(packet);
    if (!frame) {
        qCWarning(lcNetwork) << "cannot send packet" << QString::fromStdString(packet.header()) << ':'
                             << QString::fromStdString(frame.error().reason);
        return;
    }
    m_socket.sendTextMessage(QString::fromStdString(*frame));
}

void ServerSocket::readFrame(const QString &frame)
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

void ServerSocket::finish(const QString &error)
{
    if (m_finished) {
        return;
    }
    m_finished = true;
    m_handshakeTimer.stop();
    Q_EMIT closed(m_closeRequested ? QString() : error);
}

QString ServerSocket::closeError() const
{
    const QString reason = m_socket.closeReason();
    if (reason.isEmpty()) {
        return tr("The server closed the connection.");
    }
    return tr("The server closed the connection: %1").arg(reason);
}

} // namespace ao::network

#include "moc_serversocket.cpp"
