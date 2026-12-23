#include "app/connections.h"

#include <QSignalSpy>
#include <QTest>
#include <QWebSocket>
#include <QWebSocketServer>

#include <memory>
#include <string>
#include <vector>

using namespace Qt::StringLiterals;
using ao::app::Connection;
using ao::app::Connections;
using ao::app::ServerAddress;
using ao::courtroom::PlayerSession;
using ao::courtroom::ServerSession;

// Real sockets to a real server on this computer, with all threads running.
class ConnectionsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void aServerIsJoined();
    void theSameServerCanBeJoinedTwice();
    void oneConnectionEndsWithoutTheOther();
    void aSecondPlayerSharesTheSocketWhereAllowed();
    void aWaitingPlayerIsRefusedWhenTheConnectionEnds();
    void theReasonForAKickComesBeforeTheEnd();
    void everySocketHasItsOwnThread();
    void connectionsCanGoWhilePacketsArrive();
    void threadsEndWithTheirConnection();

private:
    std::unique_ptr<Connection> connectToServer();
    [[nodiscard]] QWebSocket *serverSide(std::size_t index) const { return m_serverSides.at(index).get(); }

    std::unique_ptr<QWebSocketServer> m_server;
    std::vector<std::unique_ptr<QWebSocket>> m_serverSides;
    std::unique_ptr<Connections> m_connections;
};

void ConnectionsTest::init()
{
    m_connections = std::make_unique<Connections>();
    m_server = std::make_unique<QWebSocketServer>(u"test"_s, QWebSocketServer::NonSecureMode);
    QVERIFY(m_server->listen(QHostAddress::LocalHost));
}

void ConnectionsTest::cleanup()
{
    m_connections.reset();
    m_serverSides.clear();
    m_server.reset();
}

std::unique_ptr<Connection> ConnectionsTest::connectToServer()
{
    const ServerAddress address{.url = m_server->serverUrl(),
                                .proxy
                                = {.mode = ao::network::ProxyMode::Direct, .address = {}, .bypass = {}, .login = {}},
                                .hardwareId = "test-id"};
    auto connection = m_connections->create(address);
    QSignalSpy accepted(m_server.get(), &QWebSocketServer::newConnection);
    connection->open();
    if (accepted.wait()) {
        m_serverSides.emplace_back(m_server->nextPendingConnection());
    }
    return connection;
}

void ConnectionsTest::aServerIsJoined()
{
    const auto connection = connectToServer();
    QCOMPARE(m_serverSides.size(), 1U);
    const QSignalSpy ready(connection->firstPlayer().get(), &PlayerSession::ready);
    QStringList received;
    connect(serverSide(0), &QWebSocket::textMessageReceived, this,
            [&received](const QString &frame) { received.append(frame); });

    for (const auto *frame : {"decryptor#34#%", "ID#1#akashi#1#%", "PN#0#100#%", "SI#1#0#0#%", "SC#Phoenix#%",
                              "SM#Lobby#a.mp3#%", "DONE#%"}) {
        serverSide(0)->sendTextMessage(QString::fromLatin1(frame));
    }

    QTRY_COMPARE(ready.size(), 1);
    const QStringList expected{
        u"HI#test-id#%"_s, u"ID#AsyncAO#2.11.0-asyncao#%"_s, u"askchaa#%"_s, u"RC#%"_s, u"RM#%"_s, u"RD#%"_s};
    QTRY_COMPARE(received, expected);
}

// The way to have several players on servers that know nothing of it: every tab has a socket of its own.
void ConnectionsTest::theSameServerCanBeJoinedTwice()
{
    const auto first = connectToServer();
    const auto second = connectToServer();
    QCOMPARE(m_serverSides.size(), 2U);
    const QSignalSpy firstOoc(first->firstPlayer().get(), &PlayerSession::oocReceived);
    const QSignalSpy secondOoc(second->firstPlayer().get(), &PlayerSession::oocReceived);

    serverSide(0)->sendTextMessage(u"CT#Server#one#1#%"_s);
    serverSide(1)->sendTextMessage(u"CT#Server#two#1#%"_s);

    QTRY_COMPARE(firstOoc.size(), 1);
    QTRY_COMPARE(secondOoc.size(), 1);
    QCOMPARE(firstOoc.constFirst().at(1).value<std::string>(), "one");
    QCOMPARE(secondOoc.constFirst().at(1).value<std::string>(), "two");
}

void ConnectionsTest::oneConnectionEndsWithoutTheOther()
{
    const auto first = connectToServer();
    const auto second = connectToServer();
    QCOMPARE(m_serverSides.size(), 2U);
    const QSignalSpy firstClosed(first.get(), &Connection::closed);
    const QSignalSpy secondClosed(second.get(), &Connection::closed);
    const QSignalSpy secondOoc(second->firstPlayer().get(), &PlayerSession::oocReceived);

    first->close();

    QTRY_COMPARE(firstClosed.size(), 1);
    serverSide(1)->sendTextMessage(u"CT#Server#still here#1#%"_s);
    QTRY_COMPARE(secondOoc.size(), 1);
    QCOMPARE(secondClosed.size(), 0);
}

void ConnectionsTest::aSecondPlayerSharesTheSocketWhereAllowed()
{
    const auto connection = connectToServer();
    QCOMPARE(m_serverSides.size(), 1U);
    const QSignalSpy requests(serverSide(0), &QWebSocket::textMessageReceived);
    serverSide(0)->sendTextMessage(u"FL#several_players#%"_s);
    serverSide(0)->sendTextMessage(u"CT#Server#hello#1#%"_s);
    const QSignalSpy firstOoc(connection->firstPlayer().get(), &PlayerSession::oocReceived);
    QTRY_COMPARE(firstOoc.size(), 1);
    const std::shared_ptr<PlayerSession> player = m_connections->createPlayer();
    const QSignalSpy ready(player.get(), &PlayerSession::ready);

    connection->addPlayer(player);
    QTRY_COMPARE(requests.size(), 1);
    QCOMPARE(requests.constFirst().constFirst().toString(), u"AP#%"_s);
    serverSide(0)->sendTextMessage(u"AP#5#%"_s);
    serverSide(0)->sendTextMessage(u"@5#DONE#%"_s);

    QTRY_COMPARE(ready.size(), 1);
    QVERIFY(!m_server->hasPendingConnections());
}

void ConnectionsTest::aWaitingPlayerIsRefusedWhenTheConnectionEnds()
{
    const auto connection = connectToServer();
    QCOMPARE(m_serverSides.size(), 1U);
    QSignalSpy requests(serverSide(0), &QWebSocket::textMessageReceived);
    serverSide(0)->sendTextMessage(u"FL#several_players#%"_s);
    serverSide(0)->sendTextMessage(u"CT#Server#hello#1#%"_s);
    const QSignalSpy firstOoc(connection->firstPlayer().get(), &PlayerSession::oocReceived);
    QTRY_COMPARE(firstOoc.size(), 1);
    const std::shared_ptr<PlayerSession> player = m_connections->createPlayer();
    const QSignalSpy refused(player.get(), &PlayerSession::refused);
    connection->addPlayer(player);
    QVERIFY(requests.wait());

    serverSide(0)->close();

    QTRY_COMPARE(refused.size(), 1);
}

void ConnectionsTest::theReasonForAKickComesBeforeTheEnd()
{
    const auto connection = connectToServer();
    QCOMPARE(m_serverSides.size(), 1U);
    QStringList events;
    connect(
        connection->server(), &ServerSession::removed, this,
        [&events](ao::courtroom::RemovalKind /*kind*/, const std::string &reason) {
            events.append(QString::fromStdString(reason));
        },
        Qt::QueuedConnection);
    connect(connection.get(), &Connection::closed, this, [&events] { events.append(u"closed"_s); });

    serverSide(0)->sendTextMessage(u"KK#Spam#%"_s);
    serverSide(0)->close();

    QTRY_COMPARE(events, (QStringList{u"Spam"_s, u"closed"_s}));
}

void ConnectionsTest::everySocketHasItsOwnThread()
{
    const auto first = connectToServer();
    const auto second = connectToServer();

    constexpr qsizetype twoNetworksAndTheCourtroom = 3;
    QCOMPARE(m_connections->findChildren<QThread *>().size(), twoNetworksAndTheCourtroom);
}

void ConnectionsTest::threadsEndWithTheirConnection()
{
    connectToServer().reset();

    constexpr qsizetype onlyTheCourtroom = 1;
    QTRY_COMPARE(m_connections->findChildren<QThread *>().size(), onlyTheCourtroom);
}

void ConnectionsTest::connectionsCanGoWhilePacketsArrive()
{
    constexpr int rounds = 20;
    constexpr int packets = 50;
    for (int round = 0; round < rounds; ++round) {
        const auto connection = connectToServer();
        for (int i = 0; i < packets; ++i) {
            m_serverSides.back()->sendTextMessage(u"CT#Server#more#1#%"_s);
        }
        m_serverSides.back()->flush();
    }
    QCOMPARE(m_serverSides.size(), static_cast<std::size_t>(rounds));
}

QTEST_GUILESS_MAIN(ConnectionsTest)
#include "tst_connections.moc"
