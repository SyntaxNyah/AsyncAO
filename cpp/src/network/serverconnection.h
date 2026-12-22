#pragma once

#include "network/proxy.h"
#include "protocol/serverprotocol.h"

#include <QObject>
#include <QUrl>

#include <chrono>
#include <concepts>
#include <memory>

class QThread;

namespace ao::network {

class ServerSocket;

// One WebSocket connection to an AO2 server, used once: reconnecting takes a new object.
// It is used on the thread that made it; the socket and all packet parsing are on the network thread.
class ServerConnection : public QObject
{
    Q_OBJECT

public:
    static constexpr std::chrono::seconds defaultHandshakeTimeout{10};

    // The network thread must be running, and must keep running until this is destroyed.
    ServerConnection(const QUrl &url, const ProxySettings &proxySettings, QThread &networkThread,
                     QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(ServerConnection)
    ~ServerConnection() override;

    void open(std::chrono::milliseconds handshakeTimeout = defaultHandshakeTimeout);
    // Packets sent before this still go out.
    void close();

    // A packet sent while there is no connection is logged and dropped.
    template<std::derived_from<aolib::Outgoing> Packet> void send(Packet packet)
    {
        post(std::make_shared<const Packet>(std::move(packet)));
    }

Q_SIGNALS:
    void opened();
    void packetReceived(const ao::protocol::ServerPacket &packet);
    // Emitted once per connection; the error is empty when close() ended it.
    void closed(const QString &error);

private:
    struct DeleteOnItsThread
    {
        void operator()(ServerSocket *socket) const;
    };

    void post(std::shared_ptr<const aolib::Outgoing> packet);

    std::unique_ptr<ServerSocket, DeleteOnItsThread> m_socket;
};

} // namespace ao::network
