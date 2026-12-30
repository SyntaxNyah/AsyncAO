// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "network/serverlist.h"

#include <QHash>
#include <QSignalSpy>
#include <QTcpServer>
#include <QTcpSocket>
#include <QTest>

#include <memory>
#include <tuple>

using namespace Qt::StringLiterals;
using ao::network::ProxyMode;
using ao::network::ProxySettings;
using ao::network::ServerListEntry;
using ao::network::ServerListFetcher;
using ao::network::ServerSecurity;

namespace {

const ProxySettings directConnection{.mode = ProxyMode::Direct, .address = {}, .bypass = {}, .login = {}};
constexpr std::chrono::milliseconds quickTimeout{300};
constexpr std::chrono::seconds patientTimeout{30};

const QByteArray sampleList = R"json([
  {"ip": "securevanilla.aceattorneyonline.com", "port": 27106, "ws_port": 2095, "wss_port": 2096, "players": 13,
   "name": "AO Official Server (Vanilla)",
                 "description" : "The official server.", "hbcounter" : 49208
},
  {"ip": "135.148.43.158", "port": 27016, "ws_port": 50000, "players": 0, "name": "Killing Fever Online"},
  {"ip": "195.133.73.173", "port": 50000, "players": 0, "name": "ENIGMA RP"},
  {"ip": "212.220.202.246", "port": 15000, "players": 7, "name": "Yu Meiren shadowhost 4!"},
  {"ip": "aofoc.ru", "port": 27017, "ws_port": 50001, "players": 3, "name": "Fair of Contradictions[RU]",
   "description": "\u0414\u043e\u0431\u0440\u043e"}
])json"_ba;

QByteArray listOf(const QString &host, int players, const QString &name, int webSocketPort = 50001)
{
    return QStringLiteral(R"([{"ip":"%1","ws_port":%2,"players":%3,"name":"%4"}])")
        .arg(host)
        .arg(webSocketPort)
        .arg(players)
        .arg(name)
        .toUtf8();
}

ServerListEntry serverAt(const QString &host, std::optional<quint16> tcpPort, std::optional<quint16> webSocketPort,
                         std::optional<quint16> secureWebSocketPort = std::nullopt, const QString &name = {})
{
    return {.host = host,
            .tcpPort = tcpPort,
            .webSocketPort = webSocketPort,
            .secureWebSocketPort = secureWebSocketPort,
            .players = 0,
            .name = name,
            .description = {}};
}

// A web server that answers each path with what the test set for it.
class ListStub
{
public:
    struct Answer
    {
        QByteArray status = "200 OK";
        QByteArray headers;
        QByteArray body;
        // The connection stays open and nothing is sent.
        bool silent = false;
    };
    static Answer okWith(const QByteArray &body)
    {
        return {.status = "200 OK", .headers = {}, .body = body, .silent = false};
    }
    static Answer redirectTo(const QByteArray &target)
    {
        return {.status = "302 Found", .headers = "Location: " + target + "\r\n", .body = {}, .silent = false};
    }
    static Answer silence() { return {.status = {}, .headers = {}, .body = {}, .silent = true}; }

    ListStub()
    {
        QObject::connect(&m_server, &QTcpServer::newConnection, &m_server, [this] {
            QTcpSocket *client = m_server.nextPendingConnection();
            QObject::connect(client, &QTcpSocket::readyRead, client, [this, client] { read(*client); });
            QObject::connect(client, &QTcpSocket::disconnected, client, &QObject::deleteLater);
        });
    }

    [[nodiscard]] bool listen() { return m_server.listen(QHostAddress::LocalHost); }
    [[nodiscard]] quint16 port() const { return m_server.serverPort(); }
    [[nodiscard]] QUrl url(const QString &path) const
    {
        return QUrl(QStringLiteral("http://127.0.0.1:%1%2").arg(port()).arg(path));
    }
    void answer(const QString &path, const Answer &answer) { m_answers.insert(path, answer); }
    void answerWithList(const QString &path, const QByteArray &json) { answer(path, okWith(json)); }
    [[nodiscard]] QStringList requestedPaths() const { return m_requestedPaths; }
    [[nodiscard]] QByteArrayList requests() const { return m_requests; }

private:
    void read(QTcpSocket &client)
    {
        const QByteArray request = client.readAll();
        m_requests += request;
        // The target is a path, or a whole address when the stub is used as a proxy.
        const QByteArrayList firstLine = request.left(request.indexOf("\r\n")).split(' ');
        const QString path = QUrl(QString::fromLatin1(firstLine.value(1))).path();
        m_requestedPaths += path;
        const Answer answer
            = m_answers.value(path, {.status = "404 Not Found", .headers = {}, .body = {}, .silent = false});
        if (answer.silent) {
            return;
        }
        client.write("HTTP/1.1 " + answer.status + "\r\nContent-Length: " + QByteArray::number(answer.body.size())
                     + "\r\nConnection: close\r\n" + answer.headers + "\r\n" + answer.body);
        client.disconnectFromHost();
    }

    QTcpServer m_server;
    QHash<QString, Answer> m_answers;
    QStringList m_requestedPaths;
    QByteArrayList m_requests;
};

} // namespace

class ServerListTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void parsingReadsEveryField();
    void securityDecidesWhatCanBeJoined_data();
    void securityDecidesWhatCanBeJoined();
    void unusableRowsAreLeftOut_data();
    void unusableRowsAreLeftOut();
    void aDocumentThatIsNotAListIsAnError_data();
    void aDocumentThatIsNotAListIsAnError();
    void strangeTextIsCleaned();
    void mergingDropsLaterCopies();
    void mergingNothingGivesNothing();
    void sortingPutsJoinableServersFirst();
    void directAddresses_data();
    void directAddresses();
    void theDefaultListsAreSecure();

    void fetchingMergesTheLists();
    void aRedirectIsFollowed();
    void aRedirectToAnotherSchemeIsRefused();
    void anErrorStatusFailsOnlyItsList();
    void anAnswerThatNeverComesFailsOnlyItsList();
    void aDamagedListFailsOnlyItsList();
    void whenEveryListFailsTheErrorsAreReported();
    void withoutAddressesTheFetchFails();
    void aSecondFetchAfterTheFirstWorks();
    void aFetchWhileFetchingIsIgnored();
    void theManualProxyIsUsed();
    void anUnreadableProxyIsReported();

private:
    using Fetched = std::expected<QList<ServerListEntry>, QString>;

    // Runs the fetcher to its end: the servers, or the error when no list could be read.
    [[nodiscard]] static Fetched
    fetchAll(const QList<QUrl> &addresses, const ProxySettings &settings = directConnection,
             std::chrono::milliseconds timeout = ServerListFetcher::defaultTransferTimeout);

    std::unique_ptr<ListStub> m_stub;
};

ServerListTest::Fetched ServerListTest::fetchAll(const QList<QUrl> &addresses, const ProxySettings &settings,
                                                 std::chrono::milliseconds timeout)
{
    ServerListFetcher fetcher(addresses, settings, timeout);
    const QSignalSpy fetched(&fetcher, &ServerListFetcher::fetched);
    const QSignalSpy failed(&fetcher, &ServerListFetcher::failed);
    fetcher.fetch();
    std::ignore = QTest::qWaitFor([&] { return fetched.count() + failed.count() > 0; }, patientTimeout);
    if (fetched.count() > 0) {
        return fetched.first().first().value<QList<ServerListEntry>>();
    }
    if (failed.count() == 0) {
        return std::unexpected(u"The fetcher never finished."_s);
    }
    return std::unexpected(failed.first().first().toString());
}

void ServerListTest::init()
{
    m_stub = std::make_unique<ListStub>();
    QVERIFY(m_stub->listen());
}

void ServerListTest::parsingReadsEveryField()
{
    const auto list = ao::network::parseServerList(sampleList);

    QVERIFY(list.has_value());
    QCOMPARE(list->size(), 5);
    const ServerListEntry official{.host = u"securevanilla.aceattorneyonline.com"_s,
                                   .tcpPort = 27106,
                                   .webSocketPort = 2095,
                                   .secureWebSocketPort = 2096,
                                   .players = 13,
                                   .name = u"AO Official Server (Vanilla)"_s,
                                   .description = u"The official server."_s};
    QCOMPARE(list->constFirst(), official);
    QCOMPARE(list->at(4).description, u"\u0414\u043e\u0431\u0440\u043e"_s);
    QVERIFY(!list->at(1).secureWebSocketPort);
}

void ServerListTest::securityDecidesWhatCanBeJoined_data()
{
    QTest::addColumn<int>("row");
    QTest::addColumn<ServerSecurity>("security");
    QTest::addColumn<bool>("joinable");
    QTest::addColumn<QString>("address");

    QTest::newRow("wss and ws") << 0 << ServerSecurity::SecureWebSocket << true
                                << u"wss://securevanilla.aceattorneyonline.com:2096"_s;
    QTest::newRow("ws only") << 1 << ServerSecurity::WebSocket << true << u"ws://135.148.43.158:50000"_s;
    QTest::newRow("tcp only") << 2 << ServerSecurity::LegacyTcp << false << QString();
    QTest::newRow("tcp only, other") << 3 << ServerSecurity::LegacyTcp << false << QString();
    QTest::newRow("ws, named host") << 4 << ServerSecurity::WebSocket << true << u"ws://aofoc.ru:50001"_s;
}

void ServerListTest::securityDecidesWhatCanBeJoined()
{
    QFETCH(int, row);
    QFETCH(ServerSecurity, security);
    QFETCH(bool, joinable);
    QFETCH(QString, address);
    const auto list = ao::network::parseServerList(sampleList);
    QVERIFY(list.has_value());
    const ServerListEntry &entry = list->at(row);

    QCOMPARE(ao::network::securityOf(entry), security);
    QCOMPARE(ao::network::isJoinable(entry), joinable);
    QCOMPARE(ao::network::webSocketUrl(entry).toString(), address);
}

void ServerListTest::unusableRowsAreLeftOut_data()
{
    QTest::addColumn<QByteArray>("json");
    QTest::addColumn<int>("kept");
    QTest::addColumn<QString>("webSocketAddress");

    QTest::newRow("empty list") << "[]"_ba << 0 << QString();
    QTest::newRow("rows that are no objects") << R"([1, "a", null, [], true])"_ba << 0 << QString();
    QTest::newRow("no host") << R"([{"ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("empty host") << R"([{"ip": "", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host is no text") << R"([{"ip": 5, "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host with a slash") << R"([{"ip": "a/b", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host with a login") << R"([{"ip": "me@a.example", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host with a space") << R"([{"ip": "a b", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host that is no address") << R"([{"ip": "1:2:x", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host with a percent sign") << R"([{"ip": "a%20b", "ws_port": 1}])"_ba << 0 << QString();
    QTest::newRow("host with an underscore")
        << R"([{"ip": "my_server.example", "ws_port": 1}])"_ba << 1 << u"ws://my_server.example:1"_s;
    QTest::newRow("host far too long") << QByteArray(R"([{"ip": ")" + QByteArray(300, 'a') + R"(", "ws_port": 1}])")
                                       << 0 << QString();
    QTest::newRow("only the good row stays")
        << R"([7, {"ip": "a.example", "ws_port": 5}, null])"_ba << 1 << u"ws://a.example:5"_s;
    QTest::newRow("port zero") << R"([{"ip": "a.example", "ws_port": 0}])"_ba << 1 << QString();
    QTest::newRow("port negative") << R"([{"ip": "a.example", "ws_port": -5}])"_ba << 1 << QString();
    QTest::newRow("port too large") << R"([{"ip": "a.example", "ws_port": 65536}])"_ba << 1 << QString();
    QTest::newRow("port huge") << R"([{"ip": "a.example", "ws_port": 1e300}])"_ba << 1 << QString();
    QTest::newRow("port with a fraction") << R"([{"ip": "a.example", "ws_port": 80.5}])"_ba << 1 << QString();
    QTest::newRow("port as text") << R"([{"ip": "a.example", "ws_port": "80"}])"_ba << 1 << QString();
    QTest::newRow("port is null") << R"([{"ip": "a.example", "ws_port": null}])"_ba << 1 << QString();
    QTest::newRow("largest port") << R"([{"ip": "a.example", "ws_port": 65535}])"_ba << 1 << u"ws://a.example:65535"_s;
    QTest::newRow("smallest port") << R"([{"ip": "a.example", "wss_port": 1}])"_ba << 1 << u"wss://a.example:1"_s;
    QTest::newRow("a bad secure port falls back to ws")
        << R"([{"ip": "a.example", "wss_port": 99999, "ws_port": 8}])"_ba << 1 << u"ws://a.example:8"_s;
    QTest::newRow("address of IPv6") << R"([{"ip": "::1", "ws_port": 8}])"_ba << 1 << u"ws://[::1]:8"_s;
    QTest::newRow("players that are no number") << R"([{"ip": "a.example", "players": "many"}])"_ba << 1 << QString();
}

void ServerListTest::unusableRowsAreLeftOut()
{
    QFETCH(QByteArray, json);
    QFETCH(int, kept);
    QFETCH(QString, webSocketAddress);

    const auto list = ao::network::parseServerList(json);

    QVERIFY(list.has_value());
    QCOMPARE(list->size(), kept);
    if (kept == 1) {
        QCOMPARE(ao::network::webSocketUrl(list->constFirst()).toString(), webSocketAddress);
    }
}

void ServerListTest::aDocumentThatIsNotAListIsAnError_data()
{
    QTest::addColumn<QByteArray>("json");

    QTest::newRow("nothing") << QByteArray();
    QTest::newRow("not JSON") << "<html>Maintenance</html>"_ba;
    QTest::newRow("cut off") << sampleList.left(sampleList.size() / 2);
    QTest::newRow("an object") << R"({"servers": []})"_ba;
    QTest::newRow("text") << R"("servers")"_ba;
    QTest::newRow("a number") << "5"_ba;
    QTest::newRow("binary") << QByteArray("\x00\xff\xfe\x01", 4);
    QTest::newRow("nested far too deep") << QByteArray(100000, '[');
}

void ServerListTest::aDocumentThatIsNotAListIsAnError()
{
    QFETCH(QByteArray, json);

    const auto list = ao::network::parseServerList(json);

    QVERIFY(!list.has_value());
    QVERIFY(!list.error().isEmpty());
}

void ServerListTest::strangeTextIsCleaned()
{
    const QByteArray json = QByteArray(R"json([{"ip": "a.example", "ws_port": 5, "name": "  Bell\u0007 \u0000Room\n ",
                                      "description": "one\ntwo\u0001", "players": -4}])json");

    const auto list = ao::network::parseServerList(json);

    QVERIFY(list.has_value());
    QCOMPARE(list->size(), 1);
    QCOMPARE(list->at(0).name, u"Bell Room"_s);
    QCOMPARE(list->at(0).description, u"one\ntwo"_s);
    QCOMPARE(list->at(0).players, 0);
}

void ServerListTest::mergingDropsLaterCopies()
{
    const ServerListEntry shared = serverAt(u"shared.example"_s, {}, {}, 2096, u"Shared"_s);
    const ServerListEntry sharedUpper = serverAt(u"SHARED.example"_s, {}, {}, 2096, u"Again"_s);
    const ServerListEntry onlyA = serverAt(u"a.example"_s, {}, 50001, {}, u"Only A"_s);
    const ServerListEntry onlyB = serverAt(u"b.example"_s, {}, 50002, {}, u"Only B"_s);
    const ServerListEntry legacy = serverAt(u"legacy.example"_s, 27016, {}, {}, u"Legacy"_s);
    const ServerListEntry legacyOtherPort = serverAt(u"legacy.example"_s, 27017, {}, {}, u"Legacy 2"_s);
    const ServerListEntry noHost = serverAt({}, {}, 1, {}, u"Nowhere"_s);

    const auto merged = ao::network::mergeServerLists(
        {{shared, onlyA, legacy, noHost}, {onlyB, sharedUpper, legacy, legacyOtherPort}});

    QCOMPARE(merged, (QList<ServerListEntry>{shared, onlyA, legacy, onlyB, legacyOtherPort}));
}

void ServerListTest::mergingNothingGivesNothing()
{
    QVERIFY(ao::network::mergeServerLists({}).isEmpty());
    QVERIFY(ao::network::mergeServerLists({{}, {}}).isEmpty());
}

void ServerListTest::sortingPutsJoinableServersFirst()
{
    auto list = ao::network::parseServerList(sampleList);
    QVERIFY(list.has_value());

    ao::network::sortServers(*list);

    QStringList names;
    for (const ServerListEntry &entry : std::as_const(*list)) {
        names.append(entry.name);
    }
    QCOMPARE(names,
             (QStringList{u"AO Official Server (Vanilla)"_s, u"Fair of Contradictions[RU]"_s, u"Killing Fever Online"_s,
                          u"Yu Meiren shadowhost 4!"_s, u"ENIGMA RP"_s}));

    QList<ServerListEntry> tied{serverAt(u"b"_s, {}, 1, {}, u"Beta"_s), serverAt(u"a"_s, {}, 1, {}, u"Alpha"_s)};
    ao::network::sortServers(tied);
    QCOMPARE(tied.constFirst().name, u"Alpha"_s);
}

void ServerListTest::directAddresses_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<bool>("secure");
    QTest::addColumn<QString>("address");

    QTest::newRow("ws url") << u"ws://10.0.0.5:50001"_s << false << u"ws://10.0.0.5:50001"_s;
    QTest::newRow("wss url") << u"wss://private.example.com:443"_s << false << u"wss://private.example.com:443"_s;
    QTest::newRow("address") << u"10.0.0.5:50001"_s << false << u"ws://10.0.0.5:50001"_s;
    QTest::newRow("secure address") << u"private.example.com:2096"_s << true << u"wss://private.example.com:2096"_s;
    QTest::newRow("spaces around") << u"  host.example.org:8080  "_s << false << u"ws://host.example.org:8080"_s;
    QTest::newRow("slash at the end") << u"ws://host.example.org:8080/"_s << false << u"ws://host.example.org:8080/"_s;
    QTest::newRow("IPv6") << u"[::1]:8080"_s << false << u"ws://[::1]:8080"_s;
    QTest::newRow("no port") << u"no-port.example.com"_s << false << QString();
    QTest::newRow("url without port") << u"ws://missing-port.example.com"_s << false << QString();
    QTest::newRow("other scheme") << u"http://example.com:80"_s << false << QString();
    QTest::newRow("empty") << QString() << false << QString();
    QTest::newRow("blank") << u"   "_s << false << QString();
    QTest::newRow("port is no number") << u"host:notaport"_s << false << QString();
    QTest::newRow("port zero") << u"host:0"_s << false << QString();
    QTest::newRow("port too large") << u"host:65536"_s << false << QString();
    QTest::newRow("no host") << u":8080"_s << false << QString();
    QTest::newRow("with a path") << u"ws://host:80/room"_s << false << QString();
    QTest::newRow("with a login") << u"ws://me:pw@host:80"_s << false << QString();
    QTest::newRow("with a space inside") << u"ho st:80"_s << false << QString();
}

void ServerListTest::directAddresses()
{
    QFETCH(QString, text);
    QFETCH(bool, secure);
    QFETCH(QString, address);

    const auto url = ao::network::parseDirectAddress(text, secure);

    if (address.isEmpty()) {
        QVERIFY(!url.has_value());
        QVERIFY(!url.error().isEmpty());
    } else {
        QVERIFY(url.has_value());
        QCOMPARE(url->toString(), address);
    }
}

void ServerListTest::theDefaultListsAreSecure()
{
    const QList<QUrl> addresses = ao::network::defaultServerListAddresses();

    QCOMPARE(addresses.size(), 2);
    QCOMPARE(addresses.constFirst().host(), u"servers.aceattorneyonline.com"_s);
    for (const QUrl &address : addresses) {
        QVERIFY(address.isValid());
        QCOMPARE(address.scheme(), u"https"_s);
    }
}

void ServerListTest::fetchingMergesTheLists()
{
    m_stub->answerWithList(u"/a"_s, listOf(u"shared.example"_s, 5, u"Shared"_s));
    m_stub->answerWithList(u"/b"_s, listOf(u"shared.example"_s, 5, u"Shared"_s));
    m_stub->answerWithList(u"/c"_s, listOf(u"c.example"_s, 9, u"Only C"_s));

    const auto servers = fetchAll({m_stub->url(u"/a"_s), m_stub->url(u"/b"_s), m_stub->url(u"/c"_s)});

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 2);
    QCOMPARE(servers->at(0).host, u"shared.example"_s);
    QCOMPARE(servers->at(1).name, u"Only C"_s);
}

void ServerListTest::aRedirectIsFollowed()
{
    m_stub->answer(u"/old"_s, ListStub::redirectTo("/new"));
    m_stub->answerWithList(u"/new"_s, listOf(u"moved.example"_s, 1, u"Moved"_s));

    const auto servers = fetchAll({m_stub->url(u"/old"_s)});

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 1);
    QCOMPARE(servers->constFirst().name, u"Moved"_s);
    QCOMPARE(m_stub->requestedPaths(), (QStringList{u"/old"_s, u"/new"_s}));
}

void ServerListTest::aRedirectToAnotherSchemeIsRefused()
{
    m_stub->answer(u"/old"_s, ListStub::redirectTo("ftp://127.0.0.1/list"));

    const auto servers = fetchAll({m_stub->url(u"/old"_s)});

    QVERIFY(!servers.has_value());
}

void ServerListTest::anErrorStatusFailsOnlyItsList()
{
    m_stub->answer(u"/broken"_s,
                   {.status = "500 Internal Server Error",
                    .headers = {},
                    .body = listOf(u"x.example"_s, 1, u"X"_s),
                    .silent = false});
    m_stub->answerWithList(u"/good"_s, listOf(u"good.example"_s, 1, u"Good"_s));

    const auto servers = fetchAll({m_stub->url(u"/broken"_s), m_stub->url(u"/good"_s), m_stub->url(u"/missing"_s)});

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 1);
    QCOMPARE(servers->constFirst().name, u"Good"_s);
}

void ServerListTest::anAnswerThatNeverComesFailsOnlyItsList()
{
    m_stub->answer(u"/silent"_s, ListStub::silence());
    m_stub->answerWithList(u"/good"_s, listOf(u"good.example"_s, 1, u"Good"_s));

    const auto servers = fetchAll({m_stub->url(u"/silent"_s), m_stub->url(u"/good"_s)}, directConnection, quickTimeout);

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 1);
    QCOMPARE(servers->constFirst().name, u"Good"_s);
}

void ServerListTest::aDamagedListFailsOnlyItsList()
{
    m_stub->answerWithList(u"/damaged"_s, sampleList.left(sampleList.size() / 2));
    m_stub->answerWithList(u"/object"_s, R"({"servers": []})"_ba);
    m_stub->answerWithList(u"/good"_s, listOf(u"good.example"_s, 1, u"Good"_s));

    const auto servers = fetchAll({m_stub->url(u"/damaged"_s), m_stub->url(u"/object"_s), m_stub->url(u"/good"_s)});

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 1);
}

void ServerListTest::whenEveryListFailsTheErrorsAreReported()
{
    m_stub->answerWithList(u"/damaged"_s, "<html>"_ba);
    m_stub->answer(u"/silent"_s, ListStub::silence());

    const auto servers = fetchAll({m_stub->url(u"/damaged"_s), m_stub->url(u"/missing"_s), m_stub->url(u"/silent"_s)},
                                  directConnection, quickTimeout);

    QVERIFY(!servers.has_value());
    QCOMPARE(servers.error().count(u'\n'), 2);
    QVERIFY(servers.error().contains(u"127.0.0.1"_s));
}

void ServerListTest::withoutAddressesTheFetchFails()
{
    const auto servers = fetchAll({});

    QVERIFY(!servers.has_value());
}

void ServerListTest::aSecondFetchAfterTheFirstWorks()
{
    m_stub->answerWithList(u"/a"_s, listOf(u"a.example"_s, 1, u"A"_s));
    ServerListFetcher fetcher({m_stub->url(u"/a"_s)}, directConnection);
    const QSignalSpy fetched(&fetcher, &ServerListFetcher::fetched);

    fetcher.fetch();
    QTRY_COMPARE(fetched.count(), 1);
    fetcher.fetch();

    QTRY_COMPARE(fetched.count(), 2);
}

void ServerListTest::aFetchWhileFetchingIsIgnored()
{
    m_stub->answerWithList(u"/a"_s, listOf(u"a.example"_s, 1, u"A"_s));
    ServerListFetcher fetcher({m_stub->url(u"/a"_s)}, directConnection);
    const QSignalSpy fetched(&fetcher, &ServerListFetcher::fetched);

    fetcher.fetch();
    fetcher.fetch();

    QTRY_COMPARE(fetched.count(), 1);
    QTest::qWait(100);
    QCOMPARE(fetched.count(), 1);
    QCOMPARE(m_stub->requestedPaths().size(), 1);
}

void ServerListTest::theManualProxyIsUsed()
{
    // The stub is the proxy: the address names a host only a proxy can lead to, and the proxy sees all of it.
    m_stub->answerWithList(u"/servers"_s, listOf(u"proxied.example"_s, 1, u"Proxied"_s));
    const ProxySettings settings{.mode = ProxyMode::Manual,
                                 .address = QStringLiteral("http://127.0.0.1:%1").arg(m_stub->port()),
                                 .bypass = {},
                                 .login = {}};

    const auto servers = fetchAll({QUrl(u"http://lists.invalid/servers"_s)}, settings);

    QVERIFY(servers.has_value());
    QCOMPARE(servers->size(), 1);
    QVERIFY(m_stub->requests().constFirst().startsWith("GET http://lists.invalid/servers "));
}

void ServerListTest::anUnreadableProxyIsReported()
{
    const ProxySettings settings{.mode = ProxyMode::Manual, .address = u"ftp://nope"_s, .bypass = {}, .login = {}};

    const auto servers = fetchAll({QUrl(u"http://lists.invalid/a"_s)}, settings);

    QVERIFY(!servers.has_value());
    QVERIFY(servers.error().contains(u"proxy address"_s));
}

QTEST_GUILESS_MAIN(ServerListTest)
#include "tst_serverlist.moc"
