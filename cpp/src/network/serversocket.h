#pragma once

#include "network/proxy.h"
#include "protocol/serverprotocol.h"

#include <QObject>
#include <QTimer>
#include <QUrl>
#include <QWebSocket>

#include <chrono>

namespace ao::network {

// The network thread's half of a ServerConnection: the socket, and reading and writing its packets.
class ServerSocket : public QObject
{
    Q_OBJECT

public:
    ServerSocket(QUrl url, ProxySettings proxySettings);
    Q_DISABLE_COPY_MOVE(ServerSocket)
    ~ServerSocket() override;

    void open(std::chrono::milliseconds handshakeTimeout);
    void close();

    void send(const aolib::Outgoing &packet);

Q_SIGNALS:
    void opened();
    void packetReceived(const ao::protocol::ServerPacket &packet);
    void closed(const QString &error);

private:
    void openThrough(const QNetworkProxy &proxy);
    void readFrame(const QString &frame);
    void finish(const QString &error);
    [[nodiscard]] QString closeError() const;

    QUrl m_url;
    ProxySettings m_proxySettings;
    protocol::ServerProtocol m_protocol;
    QWebSocket m_socket{QString(), QWebSocketProtocol::VersionLatest, this};
    QTimer m_handshakeTimer{this};
    bool m_closeRequested = false;
    bool m_finished = false;
};

} // namespace ao::network
