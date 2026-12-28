// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "network/proxy.h"
#include "protocol/serverprotocol.h"

#include <QFutureWatcher>
#include <QObject>
#include <QTimer>
#include <QUrl>
#include <QWebSocket>

#include <chrono>
#include <expected>
#include <memory>

namespace ao::network {

// One WebSocket connection to an AO2 server, used once: reconnecting takes a new object.
// It is moved to the network thread; other threads use it only through queued signals and slots.
class ServerConnection : public QObject
{
    Q_OBJECT

public:
    static constexpr std::chrono::seconds defaultHandshakeTimeout{10};

    ServerConnection(QUrl url, ProxySettings proxySettings,
                     std::chrono::milliseconds handshakeTimeout = defaultHandshakeTimeout);
    Q_DISABLE_COPY_MOVE(ServerConnection)
    ~ServerConnection() override;

public Q_SLOTS:
    void open();
    // A packet sent while there is no connection is logged and dropped.
    void send(const ao::protocol::OutgoingPacket &packet);
    // Packets sent before this still go out.
    void close();

Q_SIGNALS:
    void opened();
    void packetReceived(const ao::protocol::ReceivedPacket &packet);
    // Emitted once per connection; the error is empty when close() ended it.
    void closed(const QString &error);

private Q_SLOTS:
    void openThroughProxy();
    void onConnected();
    void onDisconnected();
    void onSocketError();
    void onHandshakeTimeout();
    void readFrame(const QString &frame);

private:
    void finish(const QString &error);
    [[nodiscard]] QString closeError() const;

    QUrl m_url;
    ProxySettings m_proxySettings;
    protocol::ServerProtocol m_protocol;
    QFutureWatcher<std::expected<QNetworkProxy, QString>> m_proxyWatcher{this};
    QWebSocket m_socket{QString(), QWebSocketProtocol::VersionLatest, this};
    QTimer m_handshakeTimer{this};
    bool m_closeRequested = false;
    bool m_finished = false;
};

} // namespace ao::network
