// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/connections.h"
#include "app/linkquestion.h"
#include "app/savedservers.h"
#include "app/serverlistpage.h"
#include "input.h"
#include "stubs.h"
#include "ui/theme.h"

#include <QClipboard>
#include <QDesktopServices>
#include <QElapsedTimer>
#include <QGuiApplication>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocketServer>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::Room;
using ao::app::SavedServers;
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

} // namespace

class ServerListPageTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase();
    void init();
    void cleanup();

    void loadingShowsUntilTheListArrives();
    void rowsShowTheirServer();
    void onlyLinksOfTheTextOpen();
    void theSecondClickJoins();
    void incompatibleServersShowOnRequest();
    void searching();
    void theThemeGetsNothingTyped();
    void searchingWithoutAResultSaysSo();
    void aFailedFetchCanBeTriedAgain();
    void loadingAgainKeepsTheList();
    void theListWaitsForTheProxyPassword();
    void anotherMasterServerCanBeUsed();
    void savedServersStayOnTop();
    void aSavedServerCanBeEdited();
    void formsCloseWithoutSaving();
    void savedServersAreSharedAsText();
    void anAddressIsSavedWithItsName();
    void theTypedAddressIsChecked_data();
    void theTypedAddressIsChecked();
    void theKeyboardMovesAndJoins();
    void altAndArrowsMoveASavedServer();
    void typingSearches();
    void joiningShowsEveryStateAndCanBeCancelled();
    void joiningByAddress();
    void aFailedConnectionIsTriedAgain();
    void aRefusedConnectionShowsItsReason();
    void speed();
    void anEmptyThemeWorks();

    Q_INVOKABLE void takePage(const QUrl &page) { m_opened.append(page.toString()); }

private:
    void open(const QByteArray &list);
    void open(const QList<WebStub::Answer> &answers);
    [[nodiscard]] ao::ui::Model model() const { return m_page->model(); }
    [[nodiscard]] QString text(const QString &name) const { return shownIn(model(), name); }
    // Of the servers only, without headings and tools.
    [[nodiscard]] QList<ao::ui::Model::Entry> servers() const;
    [[nodiscard]] qsizetype rows() const { return servers().size(); }
    // From top to bottom, with a star in front of the marked one.
    [[nodiscard]] QString names() const;
    [[nodiscard]] bool shows(const QString &id);
    void press(Qt::Key key, Qt::KeyboardModifiers modifiers = {});
    void settle();
    void click(const QString &id);
    void type(const QString &id, const QString &text);
    [[nodiscard]] QByteArray serverList() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    QStringList m_opened;
    std::unique_ptr<Settings> m_settings;
    PasswordStub *m_backend = nullptr;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<QWebSocketServer> m_game;
    std::unique_ptr<Connections> m_connections;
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
}

void ServerListPageTest::cleanup()
{
    m_window.reset();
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
    m_page = new ServerListPage(*m_screen, *m_settings, *m_passwords, *m_connections, {m_web->url()});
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
        QTest::keyClick(m_window.get(), letter.toLatin1(), letter.isUpper() ? Qt::ShiftModifier : Qt::NoModifier);
        m_screen->ensurePolished();
    }
}

QList<ao::ui::Model::Entry> ServerListPageTest::servers() const
{
    QList<ao::ui::Model::Entry> servers = model().lists.value(u"rows"_s);
    servers.removeIf([](const auto &row) { return row.value(u"kind"_s) != u"server"; });
    return servers;
}

QString ServerListPageTest::names() const
{
    QStringList names;
    for (const auto &row : servers()) {
        names.append((row.value(u"marked"_s).isEmpty() ? QString() : u"*"_s) + row.value(u"name"_s));
    }
    return names.join(u", "_s);
}

bool ServerListPageTest::shows(const QString &id)
{
    m_screen->ensurePolished();
    return m_screen->item(id) != nullptr;
}

void ServerListPageTest::press(Qt::Key key, Qt::KeyboardModifiers modifiers)
{
    settle();
    QTest::keyClick(m_window.get(), key, modifiers);
    settle();
}

void ServerListPageTest::loadingShowsUntilTheListArrives()
{
    open(serverList());
    QVERIFY(shows(u"loading"_s));
    // Joining by address does not need the list.
    QVERIFY(shows(u"by-address"_s));
    QCOMPARE(rows(), 0);

    QTRY_COMPARE(rows(), 2);
    QVERIFY(!shows(u"loading"_s));
    QVERIFY(!shows(u"load-error"_s));
    QVERIFY(shows(u"server-0"_s));
}

void ServerListPageTest::rowsShowTheirServer()
{
    open(serverList());
    // The busier one comes first.
    QTRY_COMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);

    const auto row = servers().at(0);
    QCOMPARE(row.value(u"players"_s), u"12"_s);
    QCOMPARE(row.value(u"about"_s), u"Trials every evening"_s);
    QCOMPARE(row.value(u"security"_s), u"Not encrypted"_s);
    QCOMPARE(text(u"list.count"_s), u"2 servers, 15 players"_s);

    // Nothing in the row makes it taller than its star, which is as tall as a row should be.
    m_screen->ensurePolished();
    const QString element = row.value(u"element"_s);
    const auto place = m_screen->areaOf(element);
    const auto star = m_screen->areaOf(element + u"-star"_s);
    QVERIFY(place.has_value() && star.has_value());
    constexpr double borders = 2;
    QCOMPARE_LE(place->height(), star->height() + borders);
}

void ServerListPageTest::onlyLinksOfTheTextOpen()
{
    QDesktopServices::setUrlHandler(u"https"_s, this, "takePage");
    const auto handlerGoes = qScopeGuard([] { QDesktopServices::unsetUrlHandler(u"https"_s); });
    open(listOf({entry(u"Court"_s, 1, m_game->serverPort(), 20001, u"See https://court.example/rules"_s)}));
    QTRY_COMPARE(rows(), 1);
    click(u"server-0"_s);

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"browse does not take"_s));
    Q_EMIT m_screen->actionRequested(clickedIn(u"rows"_s, u"name"_s, u"browse"_s, u"https://court.example/typed"_s));
    Q_EMIT m_screen->actionRequested(clickedIn(u"words"_s, u"link"_s, u"browse"_s, u"https://court.example/rules"_s));

    // The player is asked first.
    QCOMPARE(m_window->findChildren<ao::app::LinkQuestion *>().size(), 1);
    QVERIFY(m_opened.isEmpty());
}

void ServerListPageTest::theSecondClickJoins()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);

    click(u"server-1"_s);
    QCOMPARE(names(), u"Phoenix Court, *Cinder Hall"_s);
    QCOMPARE(servers().at(1).value(u"open"_s), u"true"_s);
    QCOMPARE(model().lists.value(u"words"_s).constFirst().value(u"text"_s), u"Roleplay"_s);
    QVERIFY(servers().at(1).value(u"joining"_s).isEmpty());

    click(u"server-0"_s);
    QCOMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);
    QVERIFY(!m_game->hasPendingConnections());

    click(u"server-0"_s);
    QCOMPARE(servers().at(0).value(u"joining"_s), u"true"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
}

void ServerListPageTest::incompatibleServersShowOnRequest()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    QCOMPARE(text(u"list.old"_s), u"Show incompatible (1)"_s);

    click(u"show-old"_s);
    QCOMPARE(names(), u"*Phoenix Court, Cinder Hall, Old Server"_s);
    QVERIFY(!shows(u"server-2-join"_s));

    click(u"server-2"_s);
    press(Qt::Key_Return);
    QVERIFY(!m_game->hasPendingConnections());
    QVERIFY(text(u"hint"_s).contains(u"incompatible"));

    click(u"show-old"_s);
    QCOMPARE(rows(), 2);
}

void ServerListPageTest::searching()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);

    type(u"servers-search"_s, u"CINder"_s);
    QCOMPARE(names(), u"*Cinder Hall"_s);
    type(u"servers-search"_s, u"evening"_s);
    QCOMPARE(names(), u"*Phoenix Court"_s);
    type(u"servers-search"_s, u"127"_s);
    QCOMPARE(rows(), 2);

    // A hidden one is mentioned, and shows with a click.
    type(u"servers-search"_s, u"old"_s);
    QCOMPARE(rows(), 0);
    click(u"hidden-servers"_s);
    QCOMPARE(names(), u"Old Server"_s);

    click(u"servers-search-clear"_s);
    QCOMPARE(rows(), 3);
}

void ServerListPageTest::searchingWithoutAResultSaysSo()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    QVERIFY(!shows(u"no-match"_s));

    type(u"servers-search"_s, u"zzz"_s);
    QCOMPARE(rows(), 0);
    QVERIFY(shows(u"no-match"_s));
    QVERIFY(!shows(u"load-error"_s));

    click(u"no-match-clear"_s);
    QCOMPARE(rows(), 2);
}

void ServerListPageTest::aFailedFetchCanBeTriedAgain()
{
    SavedServers(*m_settings).visited({.name = u"Known"_s, .url = QUrl(u"ws://known.test:1"_s), .at = {}});
    open(QList<WebStub::Answer>{{.status = "500 Internal Server Error", .body = "no"},
                                {.status = "200 OK", .body = serverList()}});
    QTRY_VERIFY(!text(u"list.error"_s).isEmpty());
    QVERIFY(shows(u"load-error"_s));
    QVERIFY(!shows(u"loading"_s));
    // Where the player was before helps until the list is back.
    QCOMPARE(names(), u"*Known"_s);

    click(u"load-again"_s);

    QTRY_COMPARE(rows(), 2);
    QVERIFY(!shows(u"load-error"_s));
}

void ServerListPageTest::loadingAgainKeepsTheList()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    m_web->answerWith({{.status = "500 Internal Server Error", .body = "no"}});

    click(u"reload"_s);

    QCOMPARE(text(u"list.busy"_s), u"true"_s);
    QCOMPARE(rows(), 2);
    QTRY_VERIFY(!text(u"list.error"_s).isEmpty());
    QCOMPARE(rows(), 2);
    QVERIFY(!text(u"hint.isnote"_s).isEmpty());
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
    m_page
        = new ServerListPage(*m_screen, *m_settings, *m_passwords, *m_connections, {QUrl(u"http://list.test/all"_s)});

    QTRY_VERIFY(m_backend->isWaiting(u"network/proxy/password"_s));
    QTest::qWait(100);
    QCOMPARE(m_web->requests(), 0);
    QCOMPARE(text(u"list.busy"_s), u"true"_s);

    m_backend->answer(u"network/proxy/password"_s, u"secret"_s);

    QTRY_COMPARE(rows(), 2);
    QCOMPARE(m_web->requests(), 1);
}

void ServerListPageTest::anotherMasterServerCanBeUsed()
{
    m_settings->serverListAddress.set(u"http://127.0.0.1:%1/ours/"_s.arg(m_web->port()));
    m_web->serve(u"/ours/servers"_s, listOf({entry(u"Our Court"_s, 1, m_game->serverPort(), 20001, {})}));

    open(serverList());

    QTRY_COMPARE(names(), u"*Our Court"_s);
    QCOMPARE(m_web->asked(), QStringList{u"/ours/servers"_s});

    // What cannot be used counts as none.
    m_settings->serverListAddress.set(u"our court"_s);
    open(serverList());
    QTRY_COMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);
}

void ServerListPageTest::savedServersStayOnTop()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);

    click(u"server-1-star"_s);
    QCOMPARE(names(), u"Cinder Hall, *Phoenix Court"_s);
    QCOMPARE(servers().at(0).value(u"saved"_s), u"true"_s);
    QCOMPARE(SavedServers(*m_settings).saved().constFirst().description, u"Roleplay"_s);

    open(serverList());
    QTRY_COMPARE(names(), u"*Cinder Hall, Phoenix Court"_s);
    click(u"server-0-star"_s);
    QCOMPARE(names(), u"Phoenix Court, *Cinder Hall"_s);
    QVERIFY(SavedServers(*m_settings).saved().isEmpty());
}

void ServerListPageTest::aSavedServerCanBeEdited()
{
    SavedServers saved(*m_settings);
    saved.save({.name = u"Mine"_s, .url = QUrl(u"ws://mine.test:1"_s), .description = {}});
    open(serverList());
    QTRY_COMPARE(rows(), 3);
    QCOMPARE(servers().at(0).value(u"players"_s), u"–"_s);

    click(u"server-0"_s);
    click(u"edit"_s);
    type(u"edit-name"_s, u"ours"_s);
    type(u"edit-address"_s, u"nowhere"_s);
    click(u"edit-save"_s);
    QVERIFY(shows(u"problem"_s));

    type(u"edit-address"_s, u"wss://ours.test:2"_s);
    click(u"edit-save"_s);
    QVERIFY(!shows(u"problem"_s));
    QCOMPARE(saved.saved().size(), 1);
    QCOMPARE(saved.saved().constFirst().name, u"ours"_s);
    QCOMPARE(saved.saved().constFirst().url, QUrl(u"wss://ours.test:2"_s));

    click(u"server-0"_s);
    click(u"edit"_s);
    click(u"edit-remove"_s);
    QVERIFY(saved.saved().isEmpty());

    // The public lists name their servers themselves.
    click(u"server-0-star"_s);
    click(u"server-0"_s);
    QVERIFY(!shows(u"edit"_s));
}

void ServerListPageTest::formsCloseWithoutSaving()
{
    SavedServers saved(*m_settings);
    saved.save({.name = u"Mine"_s, .url = QUrl(u"ws://mine.test:1"_s), .description = {}});
    open(serverList());
    QTRY_COMPARE(rows(), 3);

    click(u"server-0"_s);
    click(u"edit"_s);
    type(u"edit-name"_s, u"ours"_s);
    Q_EMIT m_screen->actionRequested(written(u"edit-cancel"_s));
    QVERIFY(!shows(u"edit-name"_s));
    QCOMPARE(saved.saved().constFirst().name, u"Mine"_s);

    click(u"by-address"_s);
    QVERIFY(shows(u"address"_s));
    Q_EMIT m_screen->actionRequested(written(u"address-close"_s));
    QVERIFY(!shows(u"address"_s));
    QCOMPARE(saved.saved().size(), 1);
}

void ServerListPageTest::savedServersAreSharedAsText()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    QVERIFY(!shows(u"export"_s));
    click(u"server-1-star"_s);
    click(u"export"_s);
    click(u"server-0-star"_s);
    QCOMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);

    click(u"import"_s);
    QCOMPARE(names(), u"Cinder Hall, *Phoenix Court"_s);
    QGuiApplication::clipboard()->setText(u"nothing"_s);
    click(u"import"_s);
    QVERIFY(text(u"hint"_s).contains(u"no servers"));
}

void ServerListPageTest::anAddressIsSavedWithItsName()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    click(u"by-address"_s);
    type(u"address"_s, u"example.org:50001"_s);
    Q_EMIT m_screen->valueEdited(u"address.name"_s, typed(u"Ours"_s));
    Q_EMIT m_screen->valueEdited(u"address.secure"_s, typed(u"true"_s));
    click(u"address-save"_s);

    const auto saved = SavedServers(*m_settings).saved();
    QCOMPARE(saved.size(), 1);
    QCOMPARE(saved.constFirst().name, u"Ours"_s);
    QCOMPARE(saved.constFirst().url, QUrl(u"wss://example.org:50001"_s));
}

void ServerListPageTest::theTypedAddressIsChecked_data()
{
    QTest::addColumn<QString>("address");
    QTest::addColumn<bool>("isWrong");
    QTest::newRow("nothing yet") << QString() << true;
    QTest::newRow("no port") << u"example.org"_s << true;
    QTest::newRow("port out of range") << u"example.org:99999"_s << true;
    QTest::newRow("wrong scheme") << u"http://example.org:80"_s << true;
    QTest::newRow("plain") << u"example.org:50001"_s << false;
    QTest::newRow("secure") << u"wss://example.org:443"_s << false;
}

void ServerListPageTest::theTypedAddressIsChecked()
{
    QFETCH(QString, address);
    QFETCH(bool, isWrong);
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    click(u"by-address"_s);

    type(u"address"_s, address);
    QCOMPARE(text(u"address.secure"_s), address.startsWith(u"wss") ? u"true"_s : QString());
    QVERIFY(!shows(u"problem"_s));
    click(u"address-save"_s);

    QCOMPARE(shows(u"problem"_s), isWrong);
    QCOMPARE(SavedServers(*m_settings).saved().size(), isWrong ? 0 : 1);
    // The form closes with a saved server.
    QCOMPARE(shows(u"address"_s), isWrong);
}

void ServerListPageTest::theKeyboardMovesAndJoins()
{
    open(serverList());
    QTRY_COMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);

    press(Qt::Key_Down);
    press(Qt::Key_Down);
    QCOMPARE(names(), u"Phoenix Court, *Cinder Hall"_s);
    press(Qt::Key_Right);
    QCOMPARE(servers().at(1).value(u"open"_s), u"true"_s);
    press(Qt::Key_Escape);
    QCOMPARE(servers().at(1).value(u"open"_s), QString());
    press(Qt::Key_PageUp);
    QCOMPARE(names(), u"*Phoenix Court, Cinder Hall"_s);

    press(Qt::Key_Return);
    QCOMPARE(servers().at(0).value(u"joining"_s), u"true"_s);
    press(Qt::Key_Escape);
    QCOMPARE(servers().at(0).value(u"joining"_s), QString());
}

void ServerListPageTest::altAndArrowsMoveASavedServer()
{
    SavedServers saved(*m_settings);
    saved.save({.name = u"A"_s, .url = QUrl(u"ws://a.test:1"_s), .description = {}});
    saved.save({.name = u"B"_s, .url = QUrl(u"ws://b.test:1"_s), .description = {}});
    open(serverList());
    QTRY_COMPARE(names(), u"*A, B, Phoenix Court, Cinder Hall"_s);

    press(Qt::Key_Down, Qt::AltModifier);
    QCOMPARE(names(), u"B, *A, Phoenix Court, Cinder Hall"_s);
    QCOMPARE(saved.saved().constFirst().name, u"B"_s);
}

void ServerListPageTest::typingSearches()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);

    press(Qt::Key_C);
    press(Qt::Key_I);
    QCOMPARE(text(u"servers.search"_s), u"ci"_s);
    QCOMPARE(names(), u"*Cinder Hall"_s);
    press(Qt::Key_Escape);
    QCOMPARE(text(u"servers.search"_s), QString());
    QCOMPARE(rows(), 2);
}

void ServerListPageTest::joiningShowsEveryStateAndCanBeCancelled()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    QSignalSpy joined(m_page, &ServerListPage::joined);

    click(u"server-0-join"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
    QCOMPARE(text(u"hint"_s), u"Connecting to Phoenix Court…"_s);
    QCOMPARE(servers().at(0).value(u"label"_s), u"Joining…"_s);
    // The second click of a double click does not stop it again.
    click(u"server-0-join"_s);
    QCOMPARE(servers().at(0).value(u"label"_s), u"Joining…"_s);

    std::unique_ptr<QWebSocket> server(m_game->nextPendingConnection());
    letIn(*server);
    QTRY_COMPARE(joined.size(), 1);
    auto room = joined.takeFirst().constFirst().value<std::shared_ptr<Room>>();
    QCOMPARE(room->server().listedName, u"Phoenix Court"_s);
    QCOMPARE(room->characters(), QStringList{u"Phoenix"_s});
    QCOMPARE(servers().at(0).value(u"label"_s), u"Join"_s);
    QCOMPARE(servers().at(0).value(u"visit"_s), u"Last visit: today"_s);

    // Only the room keeps the connection now.
    const QSignalSpy closed(server.get(), &QWebSocket::disconnected);
    room.reset();
    QTRY_COMPARE(closed.size(), 1);
    QCOMPARE(text(u"last.name"_s), u"Phoenix Court"_s);

    click(u"join-last"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
    QCOMPARE(text(u"hint"_s), u"Connecting to Phoenix Court…"_s);
    press(Qt::Key_Escape);
    QCOMPARE(text(u"hint"_s), u"Stopped connecting."_s);
}

void ServerListPageTest::joiningByAddress()
{
    open(listOf({entry(u"Cinder Hall"_s, 3, unusedPort, 20002)}));
    QTRY_COMPARE(rows(), 1);

    QSignalSpy joined(m_page, &ServerListPage::joined);
    click(u"by-address"_s);
    type(u"address"_s, u"ws://127.0.0.1:%1"_s.arg(m_game->serverPort()));
    click(u"address-join"_s);

    QTRY_VERIFY(m_game->hasPendingConnections());
    QVERIFY(text(u"hint"_s).startsWith(u"Connecting to 127.0.0.1"_s));

    std::unique_ptr<QWebSocket> server(m_game->nextPendingConnection());
    letIn(*server);
    QTRY_COMPARE(joined.size(), 1);
    const auto room = joined.takeFirst().constFirst().value<std::shared_ptr<Room>>();
    QVERIFY(room->server().name.startsWith(u"127.0.0.1"_s));
    // The address is nobody else's business.
    QCOMPARE(room->server().listedName, QString());
    QVERIFY(SavedServers(*m_settings).saved().isEmpty());
}

void ServerListPageTest::aFailedConnectionIsTriedAgain()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    const quint16 port = m_game->serverPort();
    m_game->close();
    click(u"server-0-join"_s);
    QTRY_VERIFY(shows(u"join-again"_s));

    QVERIFY(m_game->listen(QHostAddress::LocalHost, port));
    click(u"join-again"_s);

    QVERIFY(!shows(u"problem"_s));
    QTRY_VERIFY(m_game->hasPendingConnections());
}

void ServerListPageTest::aRefusedConnectionShowsItsReason()
{
    open(serverList());
    QTRY_COMPARE(rows(), 2);
    m_game->close();

    click(u"server-0-join"_s);

    QTRY_VERIFY(text(u"problem.text"_s).startsWith(u"Phoenix Court: "_s));
    QVERIFY(shows(u"join-again"_s));
    QCOMPARE(servers().at(0).value(u"label"_s), u"Join"_s);
    QVERIFY(SavedServers(*m_settings).visits().isEmpty());

    click(u"problem-close"_s);
    QVERIFY(!shows(u"problem"_s));
}

// Prints the GUI thread's time for a page of the size of the public lists.
void ServerListPageTest::speed()
{
#ifdef QT_DEBUG
    // Times say nothing in such a build, and with more it takes minutes.
    constexpr int serverCount = 60;
#else
    constexpr int serverCount = 500;
#endif
    constexpr double nanosecondsPerMillisecond = 1'000'000;
    QList<QByteArray> entries;
    for (int i = 0; i < serverCount; ++i) {
        constexpr quint16 firstPort = 10000;
        entries.append(entry(u"Server number %1"_s.arg(i), i % 40, static_cast<quint16>(firstPort + i),
                             static_cast<quint16>(firstPort + serverCount + i),
                             u"A courtroom for friends, number %1, with its own rules and a long text."_s.arg(i)));
    }
    constexpr int rounds = 5;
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
    click(u"servers-search"_s);
    const QByteArray letters = "serverumbc";
    for (const char letter : letters) {
        // Each letter after the first narrows the list, so the search starts again from nothing now and then.
        QElapsedTimer timer;
        timer.start();
        QTest::keyClick(m_window.get(), letter);
        m_screen->ensurePolished();
        letterTimes.append(static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond);
        QCOMPARE(text(u"servers.search"_s), QString(QChar::fromLatin1(letter)));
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

void ServerListPageTest::anEmptyThemeWorks()
{
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"servers"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_window = std::make_unique<QQuickWindow>();
    auto *screen = new Screen(*theme, u"servers"_s, {}, m_window->contentItem());
    new ServerListPage(*screen, *m_settings, *m_passwords, *m_connections, {});
    screen->setSize({800, 600});
    screen->ensurePolished();
    m_window->show();
    screen->forceActiveFocus();
    for (const Qt::Key key : {Qt::Key_Down, Qt::Key_Return, Qt::Key_Escape}) {
        QTest::keyClick(m_window.get(), key);
        screen->ensurePolished();
    }
    (void)m_window->grabWindow();
}

// Not in anything that a theme can show, or give to an action.
void ServerListPageTest::theThemeGetsNothingTyped()
{
    open(listOf({entry(u"Court"_s, 1, m_game->serverPort(), 20001, u"See https://court.example/rules"_s)}));
    QTRY_COMPARE(rows(), 1);
    QVERIFY(typeEverywhere(*m_screen).contains(u"servers.search"_s));
    QCOMPARE(readableIn(m_screen->model()), QStringList());
}

QTEST_MAIN(ServerListPageTest)
#include "tst_serverlistpage.moc"
