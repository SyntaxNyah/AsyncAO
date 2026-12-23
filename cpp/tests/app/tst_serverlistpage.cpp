#include "app/connections.h"
#include "app/serverlistpage.h"
#include "stubs.h"
#include "ui/theme.h"

#include <QElapsedTimer>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocketServer>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::Presence;
using ao::app::ServerListPage;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::passwords::PasswordStore;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(1280, 720);
// Nobody listens here.
constexpr quint16 unusedPort = 2;

// Servers that are reached the same way count as one, so each has a port of its own.
QByteArray entry(const QString &name, int players, quint16 webSocketPort, quint16 oldPort,
                 const QString &description = {})
{
    QString json = u"{\"ip\":\"127.0.0.1\",\"port\":%4,\"players\":%1,\"name\":\"%2\",\"description\":\"%3\""_s.arg(
        QString::number(players), name, description, QString::number(oldPort));
    if (webSocketPort != 0) {
        json += u",\"ws_port\":%1"_s.arg(webSocketPort);
    }
    return (json + u"}"_s).toUtf8();
}

QByteArray listOf(const QList<QByteArray> &entries)
{
    return "[" + entries.join(',') + "]";
}

// Everything a server sends until the player is in.
void letIn(QWebSocket &player)
{
    for (const auto *frame : {"decryptor#34#%", "ID#1#akashi#1#%", "PN#2#100#%", "SI#1#0#0#%", "SC#Phoenix#%",
                              "SM#Lobby#a.mp3#%", "DONE#%"}) {
        player.sendTextMessage(QString::fromLatin1(frame));
    }
}

QString shownOnDiscord(const QSignalSpy &activities)
{
    const auto activity = activities.constLast().constFirst().value<std::optional<ao::presence::Activity>>();
    return activity ? activity->details : QString();
}

} // namespace

class ServerListPageTest : public QObject
{
    Q_OBJECT

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void initTestCase();
    void init();
    void cleanup();

    void loadingShowsUntilTheListArrives();
    void rowsShowTheirServer();
    void clickingARowSelectsItAndShowsItsDescription();
    void aServerWithoutWebSocketsCannotBeJoined();
    void searchingFindsNamesAndDescriptionsWithoutCase();
    void searchingWithoutAResultSaysSo();
    void aFailedFetchCanBeTriedAgain();
    void askingAgainStartsFromAnEmptyList();
    void theListWaitsForTheProxyPassword();
    void theTypedAddressIsChecked_data();
    void theTypedAddressIsChecked();
    void joiningShowsEveryStateAndCanBeCancelled();
    void joiningByAddress();
    void aRefusedConnectionShowsItsReason();
    void speed();

private:
    void open(const QByteArray &list);
    void open(const QList<WebStub::Answer> &answers);
    [[nodiscard]] ao::ui::Model model() const { return m_page->model(); }
    [[nodiscard]] QString text(const QString &name) const { return model().texts.value(name); }
    [[nodiscard]] qsizetype rows() const { return model().lists.value(u"servers"_s).size(); }
    void settle();
    void click(const QString &id);
    void type(const QString &id, const QString &text);
    [[nodiscard]] QByteArray serverList() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    PasswordStub *m_backend = nullptr;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<QWebSocketServer> m_game;
    std::unique_ptr<Connections> m_connections;
    std::unique_ptr<Presence> m_presence;
    std::unique_ptr<QQuickWindow> m_window;
    // The screen belongs to the window, and the page to the screen.
    Screen *m_screen = nullptr;
    ServerListPage *m_page = nullptr;
    ao::ui::LoadedTheme m_theme;
};

void ServerListPageTest::initTestCase()
{
    m_theme = ao::ui::loadTheme(u":/themes/default"_s);
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
}

void ServerListPageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Direct);
    auto backend = std::make_unique<PasswordStub>();
    m_backend = backend.get();
    m_passwords = std::make_unique<PasswordStore>(std::move(backend));
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_game = std::make_unique<QWebSocketServer>(u"test"_s, QWebSocketServer::NonSecureMode);
    QVERIFY(m_game->listen(QHostAddress::LocalHost));
    m_connections = std::make_unique<Connections>();
    // Nowhere to find Discord, so that no test shows up on a profile.
    m_presence = std::make_unique<Presence>(*m_settings, QStringList());
}

void ServerListPageTest::cleanup()
{
    m_window.reset();
    m_presence.reset();
    m_connections.reset();
    m_game.reset();
    m_web.reset();
    m_passwords.reset();
    m_settings.reset();
}

// A list of servers, the first of which is on the game server of this test.
QByteArray ServerListPageTest::serverList() const
{
    return listOf({entry(u"Phoenix Court"_s, 12, m_game->serverPort(), 20001, u"Trials every evening"_s),
                   entry(u"Cinder Hall"_s, 3, unusedPort, 20002, u"Roleplay"_s),
                   entry(u"Old Server"_s, 40, 0, 20003, u"Only the old connection"_s)});
}

void ServerListPageTest::open(const QByteArray &list)
{
    open(QList<WebStub::Answer>{{.status = "200 OK", .body = list}});
}

void ServerListPageTest::open(const QList<WebStub::Answer> &answers)
{
    m_window.reset();
    m_web->answerWith(answers);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*m_theme, u"servers"_s, {}, m_window->contentItem());
    m_screen->setSize(windowSize);
    m_page = new ServerListPage(*m_screen, *m_settings, *m_passwords, *m_connections, *m_presence, {m_web->url()});
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    m_screen->ensurePolished();
}

void ServerListPageTest::settle()
{
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
}

void ServerListPageTest::click(const QString &id)
{
    settle();
    const auto *item = m_screen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
    m_screen->ensurePolished();
}

void ServerListPageTest::type(const QString &id, const QString &text)
{
    click(id);
    QTest::keySequence(m_window.get(), QKeySequence::SelectAll);
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLower().toLatin1(),
                        letter.isUpper() ? Qt::ShiftModifier : Qt::NoModifier);
        m_screen->ensurePolished();
    }
}

void ServerListPageTest::loadingShowsUntilTheListArrives()
{
    open(serverList());
    QVERIFY(m_screen->item(u"loading"_s) != nullptr);
    QCOMPARE(rows(), 0);

    QTRY_COMPARE(rows(), 3);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"loading"_s) == nullptr);
    QVERIFY(m_screen->item(u"load-error"_s) == nullptr);
    QVERIFY(m_screen->item(u"server-0"_s) != nullptr);
    QVERIFY(m_screen->item(u"server-2"_s) != nullptr);
}

void ServerListPageTest::rowsShowTheirServer()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    // Joinable servers come first, the busier first.
    const auto list = model().lists.value(u"servers"_s);
    QCOMPARE(list.at(0).value(u"name"_s), u"Phoenix Court"_s);
    QCOMPARE(list.at(0).value(u"players"_s), u"12"_s);
    QCOMPARE(list.at(0).value(u"security"_s), u"Not encrypted"_s);
    QCOMPARE(list.at(1).value(u"name"_s), u"Cinder Hall"_s);
    QCOMPARE(list.at(2).value(u"name"_s), u"Old Server"_s);
    QCOMPARE(list.at(2).value(u"security"_s), u"Not joinable"_s);
}

void ServerListPageTest::clickingARowSelectsItAndShowsItsDescription()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    QVERIFY(m_screen->item(u"selected-description"_s) == nullptr);
    QVERIFY(m_screen->item(u"no-selection"_s) != nullptr);

    click(u"server-1"_s);

    QCOMPARE(text(u"selected.name"_s), u"Cinder Hall"_s);
    QCOMPARE(text(u"selected.description"_s), u"Roleplay"_s);
    QCOMPARE(model().lists.value(u"servers"_s).at(1).value(u"selected"_s), u"true"_s);
    QVERIFY(m_screen->item(u"selected-description"_s) != nullptr);
    QVERIFY(m_screen->item(u"no-selection"_s) == nullptr);

    click(u"server-0"_s);
    QCOMPARE(text(u"selected.name"_s), u"Phoenix Court"_s);
    QVERIFY(model().lists.value(u"servers"_s).at(1).value(u"selected"_s).isEmpty());
}

void ServerListPageTest::aServerWithoutWebSocketsCannotBeJoined()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    click(u"server-2"_s);
    QCOMPARE(model().lists.value(u"servers"_s).at(2).value(u"unjoinable"_s), u"true"_s);
    QVERIFY(m_screen->item(u"selected-unjoinable"_s) != nullptr);
    QCOMPARE(text(u"join.cannot"_s), u"true"_s);
    click(u"join"_s);

    QCOMPARE(text(u"join.status"_s), QString());
    QVERIFY(!m_game->hasPendingConnections());

    click(u"server-0"_s);
    QVERIFY(m_screen->item(u"selected-unjoinable"_s) == nullptr);
    QCOMPARE(text(u"join.cannot"_s), QString());
}

void ServerListPageTest::searchingFindsNamesAndDescriptionsWithoutCase()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    type(u"search"_s, u"CINder"_s);
    QCOMPARE(rows(), 1);
    QCOMPARE(model().lists.value(u"servers"_s).at(0).value(u"name"_s), u"Cinder Hall"_s);

    type(u"search"_s, u"evening"_s);
    QCOMPARE(rows(), 1);
    QCOMPARE(model().lists.value(u"servers"_s).at(0).value(u"name"_s), u"Phoenix Court"_s);

    type(u"search"_s, u"o"_s);
    QCOMPARE(rows(), 3);

    type(u"search"_s, {});
    QCOMPARE(rows(), 3);
}

void ServerListPageTest::searchingWithoutAResultSaysSo()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    QVERIFY(m_screen->item(u"no-match"_s) == nullptr);

    type(u"search"_s, u"zzz"_s);

    QCOMPARE(rows(), 0);
    QVERIFY(m_screen->item(u"no-match"_s) != nullptr);
    QVERIFY(m_screen->item(u"server-0"_s) == nullptr);
    QVERIFY(m_screen->item(u"load-error"_s) == nullptr);
}

void ServerListPageTest::aFailedFetchCanBeTriedAgain()
{
    open(QList<WebStub::Answer>{{.status = "500 Internal Server Error", .body = "no"},
                                {.status = "200 OK", .body = serverList()}});
    QTRY_VERIFY(!text(u"list.error"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"load-error"_s) != nullptr);
    QVERIFY(m_screen->item(u"loading"_s) == nullptr);

    click(u"reload"_s);

    QTRY_COMPARE(rows(), 3);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"load-error"_s) == nullptr);
    QVERIFY(m_screen->item(u"server-0"_s) != nullptr);
}

void ServerListPageTest::askingAgainStartsFromAnEmptyList()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    click(u"server-0"_s);
    m_web->answerWith({{.status = "500 Internal Server Error", .body = "no"}});

    Q_EMIT m_screen->actionRequested(u"reload"_s);

    QCOMPARE(text(u"list.loading"_s), u"true"_s);
    QCOMPARE(rows(), 0);
    QCOMPARE(text(u"selected.any"_s), QString());
    QTRY_VERIFY(!text(u"list.error"_s).isEmpty());
    QCOMPARE(rows(), 0);
}

// The web stub is also the proxy here, so the lists come through it.
void ServerListPageTest::theListWaitsForTheProxyPassword()
{
    m_settings->proxyMode.set(ProxyMode::Manual);
    m_settings->proxyAddress.set(u"127.0.0.1:%1"_s.arg(m_web->port()));
    m_settings->proxyUser.set(u"nick"_s);
    m_web->answerWith({{.status = "200 OK", .body = serverList()}});
    m_window = std::make_unique<QQuickWindow>();
    m_screen = new Screen(*m_theme, u"servers"_s, {}, m_window->contentItem());
    m_screen->setSize(windowSize);
    m_page = new ServerListPage(*m_screen, *m_settings, *m_passwords, *m_connections, *m_presence,
                                {QUrl(u"http://list.test/all"_s)});

    QTRY_VERIFY(m_backend->isWaiting(u"network/proxy/password"_s));
    QTest::qWait(100);
    QCOMPARE(m_web->requests(), 0);
    QCOMPARE(text(u"list.loading"_s), u"true"_s);

    m_backend->answer(u"network/proxy/password"_s, u"secret"_s);

    QTRY_COMPARE(rows(), 3);
    QCOMPARE(m_web->requests(), 1);
}

void ServerListPageTest::theTypedAddressIsChecked_data()
{
    QTest::addColumn<QString>("address");
    QTest::addColumn<bool>("isProblem");
    QTest::newRow("nothing yet") << QString() << false;
    QTest::newRow("no port") << u"example.org"_s << true;
    QTest::newRow("port out of range") << u"example.org:99999"_s << true;
    QTest::newRow("wrong scheme") << u"http://example.org:80"_s << true;
    QTest::newRow("plain") << u"example.org:50001"_s << false;
    QTest::newRow("secure") << u"wss://example.org:443"_s << false;
}

void ServerListPageTest::theTypedAddressIsChecked()
{
    QFETCH(QString, address);
    QFETCH(bool, isProblem);
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    type(u"direct"_s, address);

    QCOMPARE(!text(u"direct.problem"_s).isEmpty(), isProblem);
    QCOMPARE(m_screen->item(u"direct-problem"_s) != nullptr, isProblem);
}

void ServerListPageTest::joiningShowsEveryStateAndCanBeCancelled()
{
    m_settings->discordPresence.set(true);
    const QSignalSpy activities(m_presence.get(), &Presence::activityChanged);
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    click(u"server-0"_s);

    click(u"join"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
    QCOMPARE(text(u"join.status"_s), u"Connecting to Phoenix Court…"_s);
    QCOMPARE(text(u"join.action"_s), u"Cancel"_s);
    QCOMPARE(text(u"join.cannot"_s), u"true"_s);
    QVERIFY(m_screen->item(u"join-status"_s) != nullptr);

    std::unique_ptr<QWebSocket> server(m_game->nextPendingConnection());
    letIn(*server);
    QTRY_VERIFY(text(u"join.status"_s).startsWith(u"Connected to Phoenix Court"_s));
    QCOMPARE(shownOnDiscord(activities), u"Phoenix Court"_s);
    QCOMPARE(text(u"join.action"_s), u"Disconnect"_s);

    QSignalSpy closed(server.get(), &QWebSocket::disconnected);
    click(u"cancel"_s);
    QCOMPARE(shownOnDiscord(activities), u"In the lobby"_s);
    QCOMPARE(text(u"join.status"_s), QString());
    QVERIFY(m_screen->item(u"join-status"_s) == nullptr);
    QTRY_COMPARE(closed.size(), 1);
    QCOMPARE(text(u"join.cannot"_s), QString());
}

void ServerListPageTest::joiningByAddress()
{
    m_settings->discordPresence.set(true);
    const QSignalSpy activities(m_presence.get(), &Presence::activityChanged);
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    type(u"direct"_s, u"ws://127.0.0.1:%1"_s.arg(m_game->serverPort()));
    click(u"join-address"_s);

    QTRY_VERIFY(m_game->hasPendingConnections());
    QVERIFY(text(u"join.status"_s).startsWith(u"Connecting to 127.0.0.1"_s));

    std::unique_ptr<QWebSocket> server(m_game->nextPendingConnection());
    letIn(*server);
    QTRY_VERIFY(text(u"join.status"_s).startsWith(u"Connected to 127.0.0.1"_s));
    // The address is nobody else's business.
    QCOMPARE(shownOnDiscord(activities), u"In court"_s);
}

void ServerListPageTest::aRefusedConnectionShowsItsReason()
{
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    const quint16 closedPort = m_game->serverPort();
    m_game->close();
    click(u"server-0"_s);

    click(u"join"_s);

    QTRY_COMPARE(text(u"join.failed"_s), u"true"_s);
    QVERIFY(!text(u"join.status"_s).isEmpty());
    QVERIFY(!text(u"join.status"_s).startsWith(u"Connecting"));
    QCOMPARE(text(u"join.action"_s), u"Close"_s);
    QVERIFY(closedPort != 0);

    click(u"cancel"_s);
    QCOMPARE(text(u"join.status"_s), QString());
    QCOMPARE(text(u"join.failed"_s), QString());
}

// Prints the GUI thread's time for a page of the size of the public lists.
void ServerListPageTest::speed()
{
    constexpr int serverCount = 500;
    constexpr double nanosecondsPerMillisecond = 1'000'000;
    QList<QByteArray> entries;
    for (int i = 0; i < serverCount; ++i) {
        constexpr quint16 firstPort = 10000;
        entries.append(entry(u"Server number %1"_s.arg(i), i % 40, static_cast<quint16>(firstPort + i),
                             static_cast<quint16>(firstPort + serverCount + i),
                             u"A courtroom for friends, number %1, with its own rules and a long text."_s.arg(i)));
    }
    constexpr int rounds = 11;
    QList<double> openTimes;
    for (int round = 0; round < rounds; ++round) {
        QElapsedTimer timer;
        timer.start();
        open(listOf(entries));
        QTRY_COMPARE_WITH_TIMEOUT(rows(), serverCount, 10'000);
        m_screen->ensurePolished();
        openTimes.append(static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond);
    }

    QList<double> letterTimes;
    click(u"search"_s);
    const QByteArray letters = "serverumbc";
    for (const char letter : letters) {
        // Each letter after the first narrows the list, so the search starts again from nothing now and then.
        QElapsedTimer timer;
        timer.start();
        QTest::keyClick(m_window.get(), letter);
        m_screen->ensurePolished();
        letterTimes.append(static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond);
        QCOMPARE(text(u"search.text"_s), QString(QChar::fromLatin1(letter)));
        QTest::keyClick(m_window.get(), Qt::Key_Backspace);
        m_screen->ensurePolished();
    }
    std::ranges::sort(openTimes);
    std::ranges::sort(letterTimes);
    qInfo().noquote() << u"speed with %1 servers: open the page %2 ms (median of %3, including the wait for the "
                         "answer), one letter in the search %4 ms (median), worst letter %5 ms"_s.arg(serverCount)
                             .arg(openTimes.at(openTimes.size() / 2), 0, 'f', 1)
                             .arg(rounds)
                             .arg(letterTimes.at(letterTimes.size() / 2), 0, 'f', 1)
                             .arg(letterTimes.last(), 0, 'f', 1);
}

QTEST_MAIN(ServerListPageTest)
#include "tst_serverlistpage.moc"
