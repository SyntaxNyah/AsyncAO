#include "network/serverconnection.h"

#include <QSemaphore>
#include <QSignalSpy>
#include <QTcpServer>
#include <QTcpSocket>
#include <QTest>
#include <QThread>
#include <QWebSocket>
#include <QWebSocketServer>

#include <memory>

using namespace Qt::StringLiterals;
using ao::network::ProxyMode;
using ao::network::ProxySettings;
using ao::network::ServerConnection;
using ao::protocol::ServerPacket;

namespace {

// Windows retries a refused connection for a few seconds.
constexpr std::chrono::seconds refusalTimeout{30};

aolib::CTToServer chatPacket(const std::string &message)
{
    aolib::CTToServer chat;
    chat.name = "Phoenix";
    chat.message = message;
    return chat;
}

QUrl addressOf(const QTcpServer &server)
{
    return QUrl(QStringLiteral("ws://127.0.0.1:%1").arg(server.serverPort()));
}

// An HTTP proxy that tunnels every request to one server, whatever host was asked for.
class TunnelProxy
{
public:
    explicit TunnelProxy(quint16 targetPort) : m_targetPort(targetPort)
    {
        QObject::connect(&m_server, &QTcpServer::newConnection, &m_server, [this] {
            QTcpSocket *client = m_server.nextPendingConnection();
            QObject::connect(client, &QTcpSocket::readyRead, client, [this, client] { read(*client); });
        });
    }

    [[nodiscard]] bool listen() { return m_server.listen(QHostAddress::LocalHost); }
    void stop() { m_server.close(); }
    [[nodiscard]] quint16 port() const { return m_server.serverPort(); }
    void requireLogin(const QByteArray &login) { m_login = login; }
    void refuse() { m_refuse = true; }
    [[nodiscard]] QByteArrayList requests() const { return m_requests; }

private:
    void read(QTcpSocket &client)
    {
        if (auto *target = client.findChild<QTcpSocket *>()) {
            target->write(client.readAll());
            return;
        }
        const QByteArray request = client.readAll();
        m_requests += request;
        if (m_refuse) {
            client.write("HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n");
            client.disconnectFromHost();
            return;
        }
        if (!m_login.isEmpty() && !request.contains(m_login.toBase64())) {
            client.write("HTTP/1.1 407 Proxy Authentication Required\r\n"
                         "Proxy-Authenticate: Basic realm=\"test\"\r\nContent-Length: 0\r\n\r\n");
            return;
        }
        auto *target = new QTcpSocket(&client);
        QObject::connect(target, &QTcpSocket::readyRead, &client,
                         [&client, target] { client.write(target->readAll()); });
        target->connectToHost(QHostAddress::LocalHost, m_targetPort);
        client.write("HTTP/1.1 200 Connection established\r\n\r\n");
    }

    QTcpServer m_server;
    quint16 m_targetPort;
    QByteArray m_login;
    QByteArrayList m_requests;
    bool m_refuse = false;
};

// A name that does not exist, so only a proxy can lead to a server.
QUrl hostOnlyTheProxyKnows()
{
    return QUrl(QStringLiteral("ws://courtroom.invalid:27016"));
}

ProxySettings settingsFor(const TunnelProxy &proxy, const QString &login = {})
{
    return {.mode = ProxyMode::Manual,
            .address = u"http://"_s + login + u"127.0.0.1:"_s + QString::number(proxy.port()),
            .bypass = {}};
}

} // namespace

class ServerConnectionTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase();
    void cleanupTestCase();
    void init();
    void cleanup();

    void packetsArriveInOrder();
    void badAndBinaryFramesAreSkipped();
    void sentPacketsReachTheServer();
    void aJsonServerGetsJsonBack();
    void packetsSentBeforeCloseStillArrive();
    void closingReportsNoError();
    void aKickArrivesBeforeTheEnd();
    void aDroppedConnectionReportsAnError();
    void packetsWithoutAConnectionAreDropped();
    void anUnreachableServerReportsAnError();
    void aRefusedHandshakeReportsTheStatus();
    void aSilentServerTimesOut();
    void closingDuringTheHandshakeReportsNoError();
    void anOversizedMessageEndsTheConnection();
    void destroyingAnOpenConnectionEmitsNothing();
    void theHandshakeNamesTheClientAndSendsNoOrigin();
    void aBusyMainThreadDoesNotStopTheConnection();
    void aProxyTunnelsTheConnection();
    void aProxyLoginIsSent();
    void aRefusingProxyIsNamedInTheError();
    void anUnreachableProxyIsNamedInTheError();
    void anUnreadableProxyAddressIsReported();

private:
    void connectToServer();

    QThread m_networkThread;
    std::unique_ptr<QWebSocketServer> m_server;
    std::unique_ptr<QWebSocket> m_serverSide;
    std::unique_ptr<ServerConnection> m_connection;
};

void ServerConnectionTest::initTestCase()
{
    m_networkThread.start();
}

void ServerConnectionTest::cleanupTestCase()
{
    m_networkThread.quit();
    QVERIFY(m_networkThread.wait());
}

void ServerConnectionTest::init()
{
    m_server = std::make_unique<QWebSocketServer>(QStringLiteral("test"), QWebSocketServer::NonSecureMode);
    QVERIFY(m_server->listen(QHostAddress::LocalHost));
    m_connection = std::make_unique<ServerConnection>(m_server->serverUrl(), ProxySettings{}, m_networkThread);
}

void ServerConnectionTest::cleanup()
{
    m_connection.reset();
    m_serverSide.reset();
    m_server.reset();
}

void ServerConnectionTest::connectToServer()
{
    const QSignalSpy opened(m_connection.get(), &ServerConnection::opened);
    m_connection->open();
    QTRY_COMPARE(opened.count(), 1);
    QTRY_VERIFY(m_server->hasPendingConnections());
    m_serverSide.reset(m_server->nextPendingConnection());
}

void ServerConnectionTest::packetsArriveInOrder()
{
    connectToServer();
    std::vector<std::string> messages;
    connect(m_connection.get(), &ServerConnection::packetReceived, this, [&messages](const ServerPacket &packet) {
        messages.push_back(std::get<aolib::CTToClient>(packet).message);
    });

    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#first#%"));
    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#zweite \u00fc#%"));
    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#third#%"));

    QTRY_COMPARE(messages.size(), 3U);
    QCOMPARE(messages, (std::vector<std::string>{"first", "zweite \xc3\xbc", "third"}));
}

void ServerConnectionTest::badAndBinaryFramesAreSkipped()
{
    connectToServer();
    const QSignalSpy packets(m_connection.get(), &ServerConnection::packetReceived);

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(QStringLiteral("ignored packet.*NOTAPACKET")));
    m_serverSide->sendTextMessage(QStringLiteral("NOTAPACKET#1#%"));
    m_serverSide->sendBinaryMessage("CT#Judge#binary#%");
    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#text#%"));

    QTRY_COMPARE(packets.count(), 1);
}

void ServerConnectionTest::sentPacketsReachTheServer()
{
    connectToServer();
    const QSignalSpy frames(m_serverSide.get(), &QWebSocket::textMessageReceived);

    m_connection->send(chatPacket("100%"));

    QTRY_COMPARE(frames.count(), 1);
    QCOMPARE(frames.first().first().toString(), QStringLiteral("CT#Phoenix#100<percent>#%"));
}

void ServerConnectionTest::aJsonServerGetsJsonBack()
{
    connectToServer();
    const QSignalSpy packets(m_connection.get(), &ServerConnection::packetReceived);
    const QSignalSpy frames(m_serverSide.get(), &QWebSocket::textMessageReceived);

    m_serverSide->sendTextMessage(QStringLiteral("decryptor#JSON#%"));
    QTRY_COMPARE(packets.count(), 1);
    m_connection->send(chatPacket("hello"));

    QTRY_COMPARE(frames.count(), 1);
    QVERIFY(frames.first().first().toString().startsWith(u'{'));
}

void ServerConnectionTest::packetsSentBeforeCloseStillArrive()
{
    connectToServer();
    const QSignalSpy frames(m_serverSide.get(), &QWebSocket::textMessageReceived);
    constexpr int packetCount = 100;
    constexpr int messageLength = 10'000;

    for (int i = 0; i < packetCount; ++i) {
        m_connection->send(chatPacket(std::string(messageLength, 'x')));
    }
    m_connection->close();

    QTRY_COMPARE(frames.count(), packetCount);
}

void ServerConnectionTest::closingReportsNoError()
{
    connectToServer();
    const QSignalSpy closed(m_connection.get(), &ServerConnection::closed);

    m_connection->close();

    QTRY_COMPARE(closed.count(), 1);
    QCOMPARE(closed.first().first().toString(), QString());
}

void ServerConnectionTest::aKickArrivesBeforeTheEnd()
{
    connectToServer();
    QStringList events;
    connect(m_connection.get(), &ServerConnection::packetReceived, this, [&events](const ServerPacket &packet) {
        events += QString::fromStdString(std::get<aolib::KK>(packet).header());
    });
    connect(m_connection.get(), &ServerConnection::closed, this, [&events](const QString &error) { events += error; });

    m_serverSide->sendTextMessage(QStringLiteral("KK#Spamming#%"));
    m_serverSide->close(QWebSocketProtocol::CloseCodeNormal, QStringLiteral("kicked"));

    QTRY_COMPARE(events.size(), 2);
    QCOMPARE(events.first(), QStringLiteral("KK"));
    QVERIFY(events.last().contains(QStringLiteral("kicked")));
}

void ServerConnectionTest::aDroppedConnectionReportsAnError()
{
    connectToServer();
    const QSignalSpy closed(m_connection.get(), &ServerConnection::closed);

    m_serverSide->abort();

    QTRY_COMPARE(closed.count(), 1);
    QVERIFY(!closed.first().first().toString().isEmpty());
}

void ServerConnectionTest::packetsWithoutAConnectionAreDropped()
{
    const QRegularExpression warning(QStringLiteral("not connected, dropped packet.*CT"));
    QTest::ignoreMessage(QtWarningMsg, warning);
    m_connection->send(chatPacket("too early"));

    connectToServer();
    const QSignalSpy frames(m_serverSide.get(), &QWebSocket::textMessageReceived);
    m_connection->send(chatPacket("in time"));

    QTRY_COMPARE(frames.count(), 1);
    QVERIFY(frames.first().first().toString().contains(QStringLiteral("in time")));
}

void ServerConnectionTest::anUnreachableServerReportsAnError()
{
    m_server->close();
    const QSignalSpy closed(m_connection.get(), &ServerConnection::closed);

    m_connection->open();

    QTRY_COMPARE_WITH_TIMEOUT(closed.count(), 1, refusalTimeout);
    QVERIFY(!closed.first().first().toString().isEmpty());
}

void ServerConnectionTest::aRefusedHandshakeReportsTheStatus()
{
    QTcpServer server;
    QVERIFY(server.listen(QHostAddress::LocalHost));
    connect(&server, &QTcpServer::newConnection, &server, [&server] {
        QTcpSocket *socket = server.nextPendingConnection();
        connect(socket, &QTcpSocket::readyRead, socket, [socket] {
            socket->write("HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n");
            socket->disconnectFromHost();
        });
    });
    ServerConnection connection(addressOf(server), ProxySettings{}, m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);

    connection.open();

    QTRY_COMPARE(closed.count(), 1);
    QVERIFY2(closed.first().first().toString().contains(QStringLiteral("403")),
             qPrintable(closed.first().first().toString()));
}

void ServerConnectionTest::aSilentServerTimesOut()
{
    QTcpServer server;
    QVERIFY(server.listen(QHostAddress::LocalHost));
    ServerConnection connection(addressOf(server), ProxySettings{}, m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);
    constexpr std::chrono::milliseconds shortTimeout{50};

    connection.open(shortTimeout);

    QTRY_COMPARE(closed.count(), 1);
    QVERIFY(closed.first().first().toString().contains(QStringLiteral("in time")));
}

void ServerConnectionTest::closingDuringTheHandshakeReportsNoError()
{
    QTcpServer server;
    QVERIFY(server.listen(QHostAddress::LocalHost));
    ServerConnection connection(addressOf(server), ProxySettings{}, m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);

    connection.open();
    QTRY_VERIFY(server.hasPendingConnections());
    connection.close();

    QTRY_COMPARE(closed.count(), 1);
    QCOMPARE(closed.first().first().toString(), QString());
}

void ServerConnectionTest::anOversizedMessageEndsTheConnection()
{
    connectToServer();
    const QSignalSpy packets(m_connection.get(), &ServerConnection::packetReceived);
    const QSignalSpy closed(m_connection.get(), &ServerConnection::closed);
    constexpr int tooManyCharacters = 9 * 1024 * 1024;

    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#%1#%").arg(QString(tooManyCharacters, u'x')));

    QTRY_COMPARE(closed.count(), 1);
    QVERIFY(!closed.first().first().toString().isEmpty());
    QCOMPARE(packets.count(), 0);
}

void ServerConnectionTest::destroyingAnOpenConnectionEmitsNothing()
{
    connectToServer();
    const QSignalSpy closed(m_connection.get(), &ServerConnection::closed);
    const QSignalSpy serverSideClosed(m_serverSide.get(), &QWebSocket::disconnected);

    m_connection.reset();

    QTRY_COMPARE(serverSideClosed.count(), 1);
    QCOMPARE(closed.count(), 0);
}

void ServerConnectionTest::theHandshakeNamesTheClientAndSendsNoOrigin()
{
    QCoreApplication::setApplicationName(QStringLiteral("AsyncAO"));
    QCoreApplication::setApplicationVersion(QStringLiteral("1.2.3"));

    connectToServer();

    const QNetworkRequest request = m_serverSide->request();
    QCOMPARE(request.header(QNetworkRequest::UserAgentHeader).toString(), QStringLiteral("AsyncAO/1.2.3 (Desktop)"));
    QVERIFY(!request.hasRawHeader("Origin"));
}

void ServerConnectionTest::aBusyMainThreadDoesNotStopTheConnection()
{
    QThread serverThread;
    serverThread.start();
    auto *server = new QWebSocketServer(QStringLiteral("test"), QWebSocketServer::NonSecureMode);
    server->moveToThread(&serverThread);
    connect(&serverThread, &QThread::finished, server, &QObject::deleteLater);
    QSemaphore pongs;
    connect(server, &QWebSocketServer::newConnection, server, [server, &pongs] {
        QWebSocket *socket = server->nextPendingConnection();
        connect(socket, &QWebSocket::pong, socket, [&pongs] { pongs.release(); });
        socket->sendTextMessage(QStringLiteral("CT#Judge#hello#%"));
        socket->ping();
    });
    QMetaObject::invokeMethod(
        server, [server] { server->listen(QHostAddress::LocalHost); }, Qt::BlockingQueuedConnection);

    ServerConnection connection(server->serverUrl(), ProxySettings{}, m_networkThread);
    const QSignalSpy packets(&connection, &ServerConnection::packetReceived);
    connection.open();
    // Waiting here runs no events on this thread, so only the network thread can answer.
    constexpr std::chrono::seconds pongTimeout{5};
    const bool answered = pongs.try_acquire_for(pongTimeout);
    const auto packetsWhileBusy = packets.count();
    const bool delivered = QTest::qWaitFor([&packets] { return packets.count() == 1; });
    serverThread.quit();
    serverThread.wait();

    QVERIFY(answered);
    QCOMPARE(packetsWhileBusy, 0);
    QVERIFY(delivered);
}

void ServerConnectionTest::aProxyTunnelsTheConnection()
{
    TunnelProxy proxy(m_server->serverPort());
    QVERIFY(proxy.listen());
    m_connection = std::make_unique<ServerConnection>(hostOnlyTheProxyKnows(), settingsFor(proxy), m_networkThread);

    connectToServer();
    const QSignalSpy packets(m_connection.get(), &ServerConnection::packetReceived);
    m_serverSide->sendTextMessage(QStringLiteral("CT#Judge#hello#%"));

    QTRY_COMPARE(packets.count(), 1);
    QVERIFY(proxy.requests().constFirst().startsWith("CONNECT courtroom.invalid:27016 "));
}

void ServerConnectionTest::aProxyLoginIsSent()
{
    TunnelProxy proxy(m_server->serverPort());
    proxy.requireLogin("me:secret");
    QVERIFY(proxy.listen());
    m_connection = std::make_unique<ServerConnection>(
        hostOnlyTheProxyKnows(), settingsFor(proxy, QStringLiteral("me:secret@")), m_networkThread);

    connectToServer();
}

void ServerConnectionTest::aRefusingProxyIsNamedInTheError()
{
    TunnelProxy proxy(m_server->serverPort());
    proxy.refuse();
    QVERIFY(proxy.listen());
    ServerConnection connection(hostOnlyTheProxyKnows(), settingsFor(proxy), m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);

    connection.open();

    QTRY_COMPARE(closed.count(), 1);
    const QString error = closed.first().first().toString();
    QVERIFY2(error.contains(QStringLiteral("proxy"), Qt::CaseInsensitive), qPrintable(error));
}

void ServerConnectionTest::anUnreachableProxyIsNamedInTheError()
{
    TunnelProxy proxy(m_server->serverPort());
    QVERIFY(proxy.listen());
    const ProxySettings settings = settingsFor(proxy);
    proxy.stop();
    ServerConnection connection(hostOnlyTheProxyKnows(), settings, m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);

    connection.open();

    QTRY_COMPARE_WITH_TIMEOUT(closed.count(), 1, refusalTimeout);
    const QString error = closed.first().first().toString();
    QVERIFY2(error.contains(QStringLiteral("proxy"), Qt::CaseInsensitive), qPrintable(error));
}

void ServerConnectionTest::anUnreadableProxyAddressIsReported()
{
    const ProxySettings settings{.mode = ProxyMode::Manual, .address = QStringLiteral("ftp://nope"), .bypass = {}};
    ServerConnection connection(hostOnlyTheProxyKnows(), settings, m_networkThread);
    const QSignalSpy closed(&connection, &ServerConnection::closed);

    connection.open();

    QTRY_COMPARE(closed.count(), 1);
    QVERIFY(closed.first().first().toString().contains(QStringLiteral("proxy address")));
}

QTEST_GUILESS_MAIN(ServerConnectionTest)
#include "tst_serverconnection.moc"
