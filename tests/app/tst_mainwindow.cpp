// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/connections.h"
#include "app/linkquestion.h"
#include "app/mainwindow.h"
#include "app/panelwindow.h"
#include "app/pathdialog.h"
#include "input.h"
#include "stubs.h"
#include "ui/screen.h"
#include "videosupport.h"

#include <QDesktopServices>
#include <QDir>
#include <QFile>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocketServer>

#include <algorithm>
#include <cstdlib>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::MainWindow;
using ao::app::Media;
using ao::app::Pictures;
using ao::app::Presence;
using ao::app::Services;
using ao::app::Themes;
using ao::app::Updates;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::passwords::PasswordStore;
using ao::ui::Screen;
using ao::wardrobe::Wardrobe;

class MainWindowTest : public QObject
{
    Q_OBJECT

public:
    static void initMain()
    {
        // Videos need the graphics card, which Qt would not use without a screen.
        qputenv("QT_QUICK_BACKEND", "rhi");
    }

private Q_SLOTS:
    void init();
    void cleanup();

    void everyScreenOpens_data();
    void everyScreenOpens();
    void aScreenThatDoesNotExistChangesNothing();
    void theWindowOpensWithTheFirstScreen();
    void buttonsLeadToTheOtherScreens();
    void hotkeysAreMadeInTheSettings();
    void aRecordedVisitPlaysOnItsOwnScreen();
    void anEditedDemoIsNotLost();
    void aLoadedThemeIsNotLoadedAgain();
    void aNewScreenIsReadyBeforeItShows();
    void leavingTheServerListEndsItsConnection();
    void backLeadsToTheServerList();
    void joiningOpensTheWardrobe();
    void aLostConnectionLeadsBackToTheServerList();
    void severalServersAreOpenAtOnce();
    void aServerCanHaveSeveralPlayers();
    void aServerCanRefuseAnotherPlayer();
    void addedPlayersReturnAfterALostConnection();
    void edgesFollowTheMouse_data();
    void edgesFollowTheMouse();
    void sizesAreKept();
    void theLayoutCanBeLocked();
    void theInterfaceHasTheSizeOfThePlayer();
    void theStyleSizesTheChatbox();
    void panelsKeepTheirWindowsPerServer();
    void aServerLostInTheBackgroundWaits();
    void panelsArePulledOutAndDroppedBack();
    void whatAThemeDoesNotHaveIsNotThere();
    void aThemeWithAMistakeWaitsForItsMaker();
    void whatIsSavedShowsAtOnce();
    void anotherThemeCanBeChosen();
    void aCopyOfAThemeIsThePlayers_data();
    void aCopyOfAThemeIsThePlayers();
    void theFontOfTheThemeIsNamed();
    void theServerCanAskForASubtheme();
    void namesThatDoNothingAreReported();
    void onlyKnownPagesOpen();

    Q_INVOKABLE void takePage(const QUrl &page) { m_opened.append(page.toString()); }

private:
    void makeWindow(const QString &theme = {});
    // What is said about the theme; null for nothing.
    [[nodiscard]] Screen *notice() const;
    // A theme with these screens, in the test's folder.
    [[nodiscard]] QString writeTheme(const QString &screens) const;
    void openAndWait(const QString &screenName);
    // Joins the server of the list, and waits until the Wardrobe is open.
    void join();
    // The same from any screen that shows it, as the player does with "+".
    [[nodiscard]] std::unique_ptr<QWebSocket> joinListed();
    // Joins a server that takes several players and has given the first one Phoenix, and asks for another one.
    void askForAnother();
    // The characters of all tabs, with a star at the one in front.
    [[nodiscard]] QString tabs() const;
    void click(const QString &id);
    [[nodiscard]] QList<Screen *> screens() const;
    // The one that is shown.
    [[nodiscard]] Screen *current() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    QStringList m_opened;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<QWebSocketServer> m_game;
    std::unique_ptr<QWebSocket> m_player;
    std::unique_ptr<Connections> m_connections;
    std::unique_ptr<Presence> m_presence;
    std::unique_ptr<ao::app::Notifications> m_notifications;
    QStringList m_notified;
    std::unique_ptr<Updates> m_updates;
    std::unique_ptr<Media> m_media;
    std::unique_ptr<Pictures> m_pictures;
    std::unique_ptr<Wardrobe> m_wardrobe;
    std::unique_ptr<ao::app::Inventory> m_inventory;
    std::unique_ptr<ao::app::ChatLogs> m_chatLogs;
    std::unique_ptr<Themes> m_themes;
    std::unique_ptr<MainWindow> m_window;
};

void MainWindowTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Direct);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_game = std::make_unique<QWebSocketServer>(u"test"_s, QWebSocketServer::NonSecureMode);
    QVERIFY(m_game->listen(QHostAddress::LocalHost));
    const QString list
        = u"[{\"ip\":\"127.0.0.1\",\"port\":27016,\"ws_port\":%1,\"players\":2,\"name\":\"Court\"}]"_s.arg(
            m_game->serverPort());
    m_web->answerWith({{.status = "200 OK", .body = list.toUtf8()}});
    m_connections = std::make_unique<Connections>();
    // Nowhere to find Discord, so that no test shows up on a profile.
    m_presence = std::make_unique<Presence>(*m_settings, QStringList());
    m_notified.clear();
    m_notifications = std::make_unique<ao::app::Notifications>(
        *m_settings, [this](const QString &title, const QString &text) { m_notified.append(title + u": "_s + text); });
    // A development build, which never looks for updates.
    m_updates = std::make_unique<Updates>(*m_settings, *m_passwords, ao::update::UpdaterOptions(), u"0.1.0"_s,
                                          [](const QUrl &) { });
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(), QString());
    m_pictures = std::make_unique<Pictures>(m_media->manager());
    m_wardrobe = std::make_unique<Wardrobe>(m_folder->filePath(u"wardrobe.json"_s));
    m_inventory = std::make_unique<ao::app::Inventory>(m_folder->filePath(u"inventories"_s));
    m_chatLogs = std::make_unique<ao::app::ChatLogs>(m_folder->filePath(u"logs"_s));
    QTest::failOnWarning(QRegularExpression(u"names that do nothing"_s));
    makeWindow();
}

void MainWindowTest::makeWindow(const QString &theme)
{
    m_window.reset();
    m_themes.reset();
    m_themes = std::make_unique<Themes>(*m_settings, m_folder->filePath(u"themes"_s), theme);
    m_window = std::make_unique<MainWindow>(Services{.settings = m_settings.get(),
                                                     .passwords = m_passwords.get(),
                                                     .connections = m_connections.get(),
                                                     .presence = m_presence.get(),
                                                     .notifications = m_notifications.get(),
                                                     .updates = m_updates.get(),
                                                     .media = m_media.get(),
                                                     .pictures = m_pictures.get(),
                                                     .wardrobe = m_wardrobe.get(),
                                                     .inventory = m_inventory.get(),
                                                     .chatLogs = m_chatLogs.get(),
                                                     .themes = m_themes.get(),
                                                     .sound = ao::audio::AudioPlayer::Device::None},
                                            QList<QUrl>{m_web->url()});
}

void MainWindowTest::cleanup()
{
    m_window.reset();
    m_themes.reset();
    m_inventory.reset();
    m_chatLogs.reset();
    m_wardrobe.reset();
    m_pictures.reset();
    m_media.reset();
    m_updates.reset();
    m_notifications.reset();
    m_presence.reset();
    m_connections.reset();
    m_player.reset();
    m_game.reset();
    m_web.reset();
    m_passwords.reset();
    m_settings.reset();
}

QList<Screen *> MainWindowTest::screens() const
{
    return m_window->contentItem()->findChildren<Screen *>(Qt::FindDirectChildrenOnly);
}

Screen *MainWindowTest::current() const
{
    const QList<Screen *> all = screens();
    const auto shown = std::ranges::find_if(
        all, [](const Screen *screen) { return screen->isVisible() && screen->item(u"notice-title"_s) == nullptr; });
    return shown != all.end() ? *shown : nullptr;
}

Screen *MainWindowTest::notice() const
{
    const QList<Screen *> all = screens();
    const auto shown = std::ranges::find_if(
        all, [](const Screen *screen) { return screen->isVisible() && screen->item(u"notice-title"_s) != nullptr; });
    return shown != all.end() ? *shown : nullptr;
}

void MainWindowTest::openAndWait(const QString &screenName)
{
    m_window->open(screenName);
    // Sanitizers make themes slow.
    QTRY_VERIFY_WITH_TIMEOUT(current() != nullptr, 20000);
    QTRY_VERIFY(m_window->isVisible());
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
}

void MainWindowTest::click(const QString &id)
{
    current()->ensurePolished();
    const auto *item = current()->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
}

void MainWindowTest::everyScreenOpens_data()
{
    QTest::addColumn<QString>("screenName");
    QTest::addColumn<QString>("idOnIt");
    QTest::newRow("servers") << u"servers"_s << u"servers-search"_s;
    QTest::newRow("settings") << u"settings"_s << u"settings-showname"_s;
    QTest::newRow("logs") << u"logs"_s << u"logs-search"_s;
    QTest::newRow("about") << u"about"_s << u"mayo"_s;
}

void MainWindowTest::everyScreenOpens()
{
    QFETCH(QString, screenName);
    QFETCH(QString, idOnIt);

    openAndWait(screenName);

    QVERIFY(current()->item(idOnIt) != nullptr);
    QCOMPARE(screens().size(), 1);
}

void MainWindowTest::aScreenThatDoesNotExistChangesNothing()
{
    openAndWait(u"settings"_s);
    QTest::ignoreMessage(QtWarningMsg, "there is no screen courtroom");

    m_window->open(u"courtroom"_s);

    QCOMPARE(screens().size(), 1);
    QVERIFY(current()->item(u"settings-showname"_s) != nullptr);
}

void MainWindowTest::theWindowOpensWithTheFirstScreen()
{
    QVERIFY(!m_window->isVisible());

    m_window->open(QString(MainWindow::firstScreen));

    QTRY_VERIFY(m_window->isVisible());
    QVERIFY(current() != nullptr);
    QVERIFY(current()->item(u"servers-search"_s) != nullptr);
}

// The button removes the screen it was clicked on.
void MainWindowTest::buttonsLeadToTheOtherScreens()
{
    openAndWait(u"servers"_s);

    click(u"open-settings"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"settings-showname"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);

    click(u"back"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"servers-search"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);

    click(u"show-logs"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"logs-search"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);

    click(u"show-servers"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"servers-search"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);

    click(u"open-about"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"mayo"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);
}

void MainWindowTest::hotkeysAreMadeInTheSettings()
{
    m_settings->settingsTab.set(u"hotkeys"_s);
    openAndWait(u"settings"_s);
    click(u"hotkey-add"_s);
    QTRY_VERIFY(current()->item(u"hotkey-0-0"_s) != nullptr);
    QTest::keyClick(m_window.get(), Qt::Key_F2);
    QCOMPARE(current()->model().lists.value(u"hotkeys"_s).constFirst().value(u"key"_s), u"F2"_s);

    QVERIFY(current()->item(u"hotkey-0-0-text"_s) == nullptr);
    Q_EMIT current()->valueEdited(u"hotkey.0.0.do"_s, typed(u"say"_s));
    QTRY_VERIFY(current()->item(u"hotkey-0-0-text"_s) != nullptr);
    click(u"hotkey-0-0-text"_s);
    for (const char letter : QByteArray("Hi")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QCOMPARE(shownIn(current()->model(), u"hotkey.0.0.text"_s), u"Hi"_s);

    Q_EMIT current()->valueEdited(u"hotkey.0.name"_s, typed(u"Greet"_s));
    QCOMPARE(shownIn(current()->model(), u"hotkey.0.name"_s), u"Greet"_s);
    click(u"hotkey-0-add"_s);
    QTRY_VERIFY(current()->item(u"hotkey-0-1"_s) != nullptr);
    Q_EMIT current()->valueEdited(u"hotkey.0.1.do"_s, typed(u"music.any"_s));
    const auto doneAt
        = [this](const QString &step) { return current()->model().texts.value(u"hotkey.0.%1.do"_s.arg(step)); };
    Q_EMIT current()->actionRequested(written(u"hotkey.step.up(0.1)"_s));
    QTRY_COMPARE(doneAt(u"0"_s), u"music.any"_s);
    QCOMPARE(doneAt(u"1"_s), u"say"_s);
    click(u"hotkey-0-0-remove"_s);
    QTRY_VERIFY(current()->item(u"hotkey-0-1"_s) == nullptr);
    QCOMPARE(doneAt(u"0"_s), u"say"_s);

    Q_EMIT current()->valueEdited(u"hotkey.0.0.do"_s, typed(u"open(servers)"_s));
    // No theme can make up an action.
    QCOMPARE(doneAt(u"0"_s), u"say"_s);
    Q_EMIT current()->valueEdited(u"hotkey.0.0.do"_s, typed(u"open(wardrobe)"_s));
    QCOMPARE(doneAt(u"0"_s), u"open(wardrobe)"_s);
    Q_EMIT current()->valueEdited(u"hotkey.0.0.do"_s, typed(u"open(settings)"_s));
    openAndWait(u"servers"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"servers-search"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);
    QTest::keyClick(m_window.get(), Qt::Key_F2);
    QTRY_VERIFY(current() != nullptr && current()->item(u"hotkey-add"_s) != nullptr);
    QTRY_COMPARE(screens().size(), 1);

    Q_EMIT current()->actionRequested(written(u"hotkey.change(0)"_s));
    QTest::qWait(50);
    QTest::keyClick(m_window.get(), Qt::Key_F3);
    QCOMPARE(current()->model().lists.value(u"hotkeys"_s).constFirst().value(u"key"_s), u"F3"_s);
    Q_EMIT current()->actionRequested(written(u"hotkey.remove(0)"_s));
    QTRY_VERIFY(current()->model().lists.value(u"hotkeys"_s).isEmpty());
}

void MainWindowTest::backLeadsToTheServerList()
{
    openAndWait(u"about"_s);

    click(u"back"_s);

    QTRY_VERIFY(current() != nullptr && current()->item(u"servers-search"_s) != nullptr);
}

// Opening a screen of a loaded theme needs no event loop, so no file is read again.
void MainWindowTest::aRecordedVisitPlaysOnItsOwnScreen()
{
    // Without a demo there is no such screen.
    openAndWait(u"servers"_s);
    m_window->open(u"demo"_s);
    QVERIFY(current()->item(u"servers-search"_s) != nullptr);

    const auto visit = ao::app::ChatLogs::start(u"Court"_s);
    for (const QString &record : {u"SC#Phoenix#%"_s, u"MS#1#-#Phoenix#normal#Hello#def#1#0#0#0#0#0#0#0#0#%"_s,
                                  u"wait#600000#%"_s, u"MS#1#-#Phoenix#normal#Bye#def#1#0#0#0#0#0#0#0#0#%"_s}) {
        m_chatLogs->append(visit, record, ao::app::ChatLogs::Kind::Demo);
    }
    openAndWait(u"logs"_s);
    QTRY_VERIFY(current()->item(u"logs-server-0"_s) != nullptr);
    click(u"logs-server-0"_s);
    QTRY_VERIFY(current()->item(u"logs-demo-0"_s) != nullptr);
    click(u"logs-demo-0"_s);
    QTRY_VERIFY(current()->item(u"demo-line-0"_s) != nullptr);

    // Another screen would end an export, which needs a computer that can make videos.
    if (ao::app::stubs::canMakeVideos()) {
        const QTemporaryDir videos;
        Q_EMIT m_window->findChild<ao::app::PathDialog *>()->chosen(videos.filePath(u"court.mp4"_s));
        QTRY_VERIFY(current()->item(u"demo-video-cancel"_s) != nullptr);
        Q_EMIT current()->actionRequested(written(u"open(logs)"_s));
        QCoreApplication::processEvents();
        QVERIFY(current()->item(u"demo-video-cancel"_s) != nullptr);
        click(u"demo-video-cancel"_s);
        QTRY_VERIFY(current()->item(u"demo-video-cancel"_s) == nullptr);
    }

    click(u"back"_s);
    QTRY_VERIFY(current()->item(u"logs-search"_s) != nullptr);
    m_window->open(u"demo"_s);
    QVERIFY(current()->item(u"logs-search"_s) != nullptr);
}

void MainWindowTest::anEditedDemoIsNotLost()
{
    openAndWait(u"servers"_s);
    const auto visit = ao::app::ChatLogs::start(u"Court"_s);
    for (const QString &record : {u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s, u"CT#Maya#Bye#0#%"_s}) {
        m_chatLogs->append(visit, record, ao::app::ChatLogs::Kind::Demo);
    }
    openAndWait(u"logs"_s);
    QTRY_VERIFY(current()->item(u"logs-server-0"_s) != nullptr);
    click(u"logs-server-0"_s);
    QTRY_VERIFY(current()->item(u"logs-demo-0"_s) != nullptr);
    click(u"logs-demo-0"_s);
    QTRY_VERIFY(current()->item(u"demo-line-0"_s) != nullptr);
    click(u"demo-edit"_s);
    click(u"demo-line-0"_s);
    Q_EMIT current()->valueEdited(u"demo.edit.text"_s, typed(u"Hey"_s));

    // Whatever the way out is.
    click(u"back"_s);
    QTRY_VERIFY(current()->item(u"demo-stay"_s) != nullptr);
    click(u"demo-stay"_s);
    QTRY_VERIFY(current()->item(u"demo-stay"_s) == nullptr);
    QVERIFY(!m_window->close());
    QVERIFY(m_window->isVisible());
    QTRY_VERIFY(current()->item(u"demo-stay"_s) != nullptr);
    click(u"demo-leave"_s);
    QTRY_VERIFY(!m_window->isVisible());
}

void MainWindowTest::aLoadedThemeIsNotLoadedAgain()
{
    openAndWait(u"servers"_s);

    m_window->open(u"settings"_s);
    QVERIFY(current()->item(u"settings-showname"_s) != nullptr);
    m_window->open(u"servers"_s);
    QVERIFY(current()->item(u"servers-search"_s) != nullptr);
}

void MainWindowTest::aNewScreenIsReadyBeforeItShows()
{
    openAndWait(u"servers"_s);
    const Screen *before = current();
    QVERIFY(before != nullptr);

    m_window->open(u"settings"_s);

    // Without a frame or an event in between, the new screen is the only one in view and has its places.
    const Screen *after = current();
    QVERIFY(after != nullptr);
    QVERIFY(after != before);
    QVERIFY(before != nullptr && !before->isVisible());
    const auto *field = after->item(u"settings-showname"_s);
    QVERIFY(field != nullptr && field->width() > 0 && field->height() > 0);
    QCOMPARE(after->size(), m_window->size());
}

void MainWindowTest::leavingTheServerListEndsItsConnection()
{
    openAndWait(u"servers"_s);
    QTRY_VERIFY((current()->ensurePolished(), current()->item(u"server-0"_s) != nullptr));
    click(u"server-0-join"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
    std::unique_ptr<QWebSocket> server(m_game->nextPendingConnection());
    QSignalSpy closed(server.get(), &QWebSocket::disconnected);

    click(u"open-settings"_s);

    QTRY_COMPARE(closed.size(), 1);
}

void MainWindowTest::join()
{
    openAndWait(u"servers"_s);
    m_player = joinListed();
    QVERIFY(m_player != nullptr);
}

std::unique_ptr<QWebSocket> MainWindowTest::joinListed()
{
    const auto isThere = [this](const QString &id) {
        return QTest::qWaitFor([&] {
            current()->ensurePolished();
            return current()->item(id) != nullptr;
        });
    };
    if (!isThere(u"server-0-join"_s)) {
        return nullptr;
    }
    click(u"server-0-join"_s);
    if (!QTest::qWaitFor([this] { return m_game->hasPendingConnections(); })) {
        return nullptr;
    }
    std::unique_ptr<QWebSocket> player(m_game->nextPendingConnection());
    for (const auto *frame : {"decryptor#34#%", "ID#1#akashi#1#%", "PN#2#100#%", "SI#1#0#0#%", "SC#Phoenix#%",
                              "SM#Lobby#a.mp3#%", "DONE#%"}) {
        player->sendTextMessage(QString::fromLatin1(frame));
    }
    return isThere(u"cards"_s) ? std::move(player) : nullptr;
}

void MainWindowTest::joiningOpensTheWardrobe()
{
    m_settings->discordPresence.set(true);
    const QSignalSpy activities(m_presence.get(), &Presence::activityChanged);
    const auto shownOnDiscord = [&activities] {
        const auto activity = activities.constLast().constFirst().value<std::optional<ao::presence::Activity>>();
        return activity ? activity->details : QString();
    };
    join();
    QCOMPARE(shownOnDiscord(), u"Court"_s);
    QSignalSpy closed(m_player.get(), &QWebSocket::disconnected);

    // The settings do not end the connection, and lead back.
    click(u"open-settings"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"settings-showname"_s) != nullptr);
    click(u"back"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"cards"_s) != nullptr);
    QCOMPARE(closed.size(), 0);

    click(u"tab-1-leave"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"by-address"_s) != nullptr);
    QTRY_COMPARE(closed.size(), 1);
    QCOMPARE(shownOnDiscord(), u"In the lobby"_s);
}

void MainWindowTest::panelsArePulledOutAndDroppedBack()
{
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"open-pairing"_s) != nullptr);
    const auto panels = [] {
        QList<ao::app::PanelWindow *> found;
        for (QWindow *window : QGuiApplication::allWindows()) {
            if (auto *panel = qobject_cast<ao::app::PanelWindow *>(window); panel != nullptr && panel->isVisible()) {
                found.append(panel);
            }
        }
        return found;
    };
    const auto isShown = [this](const QString &id) {
        current()->ensurePolished();
        return current()->item(id) != nullptr;
    };
    const auto middleOf = [](const Screen &screen, const QString &id) {
        const auto *item = screen.item(id);
        return item != nullptr ? item->mapToScene(item->boundingRect().center()).toPoint() : QPoint();
    };
    // From the middle of an element over several places in the window it is in, which can be outside of it.
    const auto drag = [&middleOf](const Screen &screen, const QString &id, const QList<QPoint> &path) {
        QQuickWindow *window = screen.window();
        QTest::mousePress(window, Qt::LeftButton, {}, middleOf(screen, id));
        for (const QPoint &position : path) {
            QTest::mouseMove(window, position);
        }
        QTest::mouseRelease(window, Qt::LeftButton, {}, path.constLast());
    };
    const QPoint outside(-300, 200);
    const QPoint onTheStage(200, 200);

    // A hand that slips a little still clicks.
    drag(*current(), u"panel-ooc"_s, {middleOf(*current(), u"panel-ooc"_s) + QPoint(3, 3)});
    QTRY_VERIFY(isShown(u"ooc-text"_s));
    QCOMPARE(panels().size(), 0);

    // The tab goes with its window, and the next one opens.
    drag(*current(), u"panel-ooc"_s, {onTheStage, outside});
    QCOMPARE(panels().size(), 1);
    ao::app::PanelWindow *ooc = panels().constFirst();
    QCOMPARE(ooc->transientParent(), m_window.get());
    QVERIFY(!ooc->flags().testFlag(Qt::WindowMinimizeButtonHint));
    QVERIFY(ooc->frameGeometry().contains(m_window->mapToGlobal(outside)));
    QVERIFY(ooc->page().item(u"ooc-text"_s) != nullptr);
    QTRY_VERIFY(!isShown(u"panel-ooc"_s) && isShown(u"areas-search"_s));

    // One that is dropped where it was stays there.
    drag(*current(), u"panel-log"_s, {onTheStage, middleOf(*current(), u"panel-areas"_s)});
    QCOMPARE(panels().size(), 1);
    QTRY_VERIFY(isShown(u"panel-log"_s) && isShown(u"log"_s));

    // The windows stay while another screen is open.
    m_window->open(u"wardrobe"_s);
    QCOMPARE(panels().size(), 1);
    m_window->open(u"courtroom"_s);
    QVERIFY(!isShown(u"panel-ooc"_s));

    // A theme can have something in the window to drag it by.
    const QPoint held = ooc->framePosition() + QPoint(20, 50);
    const QPoint further = m_window->mapToGlobal(onTheStage);
    Q_EMIT ooc->page().dragged(u"ooc"_s, held);
    Q_EMIT ooc->page().dragged(u"ooc"_s, further);
    QCOMPARE(ooc->framePosition(), further - QPoint(20, 50));
    Q_EMIT ooc->page().dropped(u"ooc"_s, further);
    QCOMPARE(panels().size(), 1);

    // Back by its title bar.
    const QPoint onTheTabs = m_window->mapToGlobal(middleOf(*current(), u"panel-areas"_s));
    Q_EMIT ooc->titleDragged(further);
    QVERIFY(current()->model().texts.value(u"dropping.ooc"_s).isEmpty());
    Q_EMIT ooc->titleDragged(onTheTabs);
    QCOMPARE(current()->model().texts.value(u"dropping.ooc"_s), u"true"_s);
    Q_EMIT ooc->titleDropped(u"ooc"_s, onTheTabs);
    QCOMPARE(panels().size(), 0);
    QTRY_VERIFY(isShown(u"panel-ooc"_s) && isShown(u"ooc-text"_s));

    // The evidence lies over the stage, and can be pulled out of there.
    Q_EMIT current()->actionRequested(written(u"over(evidence)"_s));
    QTRY_VERIFY(isShown(u"evidence-heading"_s));
    QVERIFY(!isShown(u"panel-evidence"_s));
    QCOMPARE(panels().size(), 0);
    drag(*current(), u"evidence-heading"_s, {outside});
    QCOMPARE(panels().size(), 1);
    QTRY_VERIFY(!isShown(u"evidence-heading"_s));
    Q_EMIT current()->actionRequested(written(u"over(evidence)"_s));
    QCOMPARE(panels().size(), 0);
    QTRY_VERIFY(isShown(u"evidence-put-away"_s));
    Q_EMIT current()->actionRequested(written(u"over(evidence)"_s));
    QTRY_VERIFY(!isShown(u"evidence-put-away"_s) && !isShown(u"panel-evidence"_s));

    // The pairing panel begins with a window.
    QVERIFY(!isShown(u"panel-pairing"_s));
    click(u"open-pairing"_s);
    QCOMPARE(panels().size(), 1);
    QVERIFY(panels().constFirst()->page().model().texts.contains(u"panel.pairing"_s));
    click(u"open-pairing"_s);
    QCOMPARE(panels().size(), 0);
    click(u"open-pairing"_s);
    Q_EMIT panels().constFirst()->titleDropped(u"pairing"_s, onTheTabs);
    QCOMPARE(panels().size(), 0);
    QTRY_VERIFY(isShown(u"panel-pairing"_s) && current()->model().texts.contains(u"panel.pairing"_s));
    // Closing its window leaves nothing behind.
    drag(*current(), u"panel-pairing"_s, {outside});
    panels().constFirst()->close();
    QTRY_COMPARE(panels().size(), 0);
    QTRY_VERIFY(!isShown(u"panel-pairing"_s) && isShown(u"volume-music"_s));
    // A window that is closed gives its panel back.
    drag(*current(), u"panel-music"_s, {outside});
    panels().constFirst()->close();
    QTRY_VERIFY(isShown(u"panel-music"_s));

    // They belong to the server.
    drag(*current(), u"panel-log"_s, {outside});
    QCOMPARE(panels().size(), 1);
    Q_EMIT current()->actionRequested(written(u"leave"_s));
    QTRY_COMPARE(panels().size(), 0);
}

void MainWindowTest::aLostConnectionLeadsBackToTheServerList()
{
    m_settings->reconnects.set(false);
    join();

    m_player->close();

    QTRY_VERIFY(current() != nullptr && current()->item(u"by-address"_s) != nullptr);
    current()->ensurePolished();
    QVERIFY(current()->item(u"join-again"_s) != nullptr);
}

void MainWindowTest::severalServersAreOpenAtOnce()
{
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    const auto tab = [this](qsizetype index, const QString &value) {
        return current()->model().lists.value(u"servers.open"_s).value(index).value(value);
    };
    QCOMPARE(tab(0, u"name"_s), u"Court"_s);
    QCOMPARE(tab(0, u"character"_s), u"Phoenix"_s);

    click(u"tab-add"_s);
    QTRY_VERIFY(current()->item(u"by-address"_s) != nullptr);
    const std::unique_ptr<QWebSocket> second = joinListed();
    QVERIFY(second != nullptr);
    QCOMPARE(current()->model().lists.value(u"servers.open"_s).size(), 2);
    QVERIFY(tab(0, u"on"_s).isEmpty() && !tab(1, u"on"_s).isEmpty());

    // The first one goes on, and does not take the screen.
    m_player->sendTextMessage(u"MS#0#-#Phoenix#normal#Hello#wit#1#0#0#0#0#0#0#0#0#%"_s);
    QTRY_COMPARE(tab(0, u"unread"_s), u"1"_s);
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTest::qWait(100);
    QVERIFY(current()->item(u"cards"_s) != nullptr);

    click(u"tab-1"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    QVERIFY(tab(0, u"unread"_s).isEmpty());
    QVERIFY(current()->item(u"cards"_s) == nullptr);
    QSignalSpy closed(m_player.get(), &QWebSocket::disconnected);
    click(u"tab-1-leave"_s);
    QTRY_VERIFY(current()->item(u"cards"_s) != nullptr);
    QTRY_COMPARE(closed.size(), 1);
    QCOMPARE(current()->model().lists.value(u"servers.open"_s).size(), 1);
    QCOMPARE(second->state(), QAbstractSocket::ConnectedState);
}

QString MainWindowTest::tabs() const
{
    QStringList shown;
    for (const auto &tab : current()->model().lists.value(u"servers.open"_s)) {
        shown.append((tab.value(u"on"_s).isEmpty() ? QString() : u"*"_s) + tab.value(u"character"_s));
    }
    return shown.join(u'|');
}

void MainWindowTest::askForAnother()
{
    join();
    current()->ensurePolished();
    QVERIFY(current()->item(u"tab-add-player"_s) == nullptr);
    m_player->sendTextMessage(u"FL#several_players#%"_s);
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    QTRY_VERIFY(current()->item(u"tab-add-player"_s) != nullptr);
    QSignalSpy requests(m_player.get(), &QWebSocket::textMessageReceived);
    click(u"tab-add-player"_s);
    QTRY_VERIFY(std::ranges::contains(requests, QList<QVariant>{u"AP#%"_s}));
    QVERIFY(!current()->model().texts.value(u"server.players.waiting"_s).isEmpty());
}

void MainWindowTest::aServerCanHaveSeveralPlayers()
{
    askForAnother();
    for (const auto *frame : {"@1#AP#7#%", "@7#CharsCheck#0#%", "@7#DONE#%"}) {
        m_player->sendTextMessage(QString::fromLatin1(frame));
    }
    QTRY_VERIFY(current() != nullptr && current()->item(u"cards"_s) != nullptr);
    QCOMPARE(tabs(), u"Phoenix|*"_s);
    m_player->sendTextMessage(u"@7#PV#7#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    QVERIFY(!m_game->hasPendingConnections());

    // Each hears only what is for them.
    m_player->sendTextMessage(u"@1#MS#0#-#Phoenix#normal#Hello#wit#1#0#0#0#0#0#0#0#0#%"_s);
    const auto unread = [this](qsizetype index) {
        return current()->model().lists.value(u"servers.open"_s).value(index).value(u"unread"_s);
    };
    QTRY_COMPARE(unread(0), u"1"_s);
    QVERIFY(unread(1).isEmpty());

    // The first one takes the other along, so the player is asked.
    click(u"tab-1-leave"_s);
    QTRY_VERIFY(current()->item(u"leave-cancel"_s) != nullptr);
    QCOMPARE(current()->model().texts.value(u"server.leaving.too"_s), u"Phoenix"_s);
    click(u"leave-cancel"_s);
    QCOMPARE(tabs(), u"Phoenix|*Phoenix"_s);

    // The other one just goes.
    QSignalSpy requests(m_player.get(), &QWebSocket::textMessageReceived);
    click(u"tab-2-leave"_s);
    QTRY_COMPARE(tabs(), u"*Phoenix"_s);
    QTRY_VERIFY(std::ranges::contains(requests, QList<QVariant>{u"@7#RP#%"_s}));
    QCOMPARE(m_player->state(), QAbstractSocket::ConnectedState);

    click(u"tab-add-player"_s);
    for (const auto *frame : {"@1#AP#8#%", "@8#CharsCheck#0#%", "@8#DONE#%"}) {
        m_player->sendTextMessage(QString::fromLatin1(frame));
    }
    QTRY_VERIFY(current() != nullptr && current()->item(u"cards"_s) != nullptr);
    QSignalSpy closed(m_player.get(), &QWebSocket::disconnected);
    click(u"tab-1-leave"_s);
    QTRY_VERIFY(current()->item(u"leave-sure"_s) != nullptr);
    click(u"leave-sure"_s);
    QTRY_VERIFY(current() != nullptr && current()->item(u"by-address"_s) != nullptr);
    QVERIFY(tabs().isEmpty());
    QTRY_COMPARE(closed.size(), 1);
}

void MainWindowTest::aServerCanRefuseAnotherPlayer()
{
    askForAnother();

    m_player->sendTextMessage(u"AP#-1#The server is full.#%"_s);

    const auto text = [this](const QString &name) { return current()->model().texts.value(name); };
    QTRY_VERIFY(text(u"server.players.problem"_s).contains(u"The server is full."_s));
    QVERIFY(text(u"server.players.waiting"_s).isEmpty());
    QCOMPARE(tabs(), u"*Phoenix"_s);
    QVERIFY(current()->item(u"say"_s) != nullptr);
}

void MainWindowTest::addedPlayersReturnAfterALostConnection()
{
    askForAnother();
    for (const auto *frame : {"@1#AP#7#%", "@7#CharsCheck#0#%", "@7#DONE#%", "@7#PV#7#CID#0#%"}) {
        m_player->sendTextMessage(QString::fromLatin1(frame));
    }
    QTRY_COMPARE(tabs(), u"Phoenix|*Phoenix"_s);

    m_player->close();
    QTRY_VERIFY(current()->item(u"connection-now"_s) != nullptr);
    click(u"connection-now"_s);
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_player.reset(m_game->nextPendingConnection());
    QSignalSpy requests(m_player.get(), &QWebSocket::textMessageReceived);
    for (const auto *frame : {"decryptor#34#%", "ID#3#akashi#1#%", "PN#2#100#%", "FL#several_players#%", "SI#1#0#0#%",
                              "SC#Phoenix#%", "CharsCheck#0#%", "SM#Lobby#a.mp3#%", "DONE#%"}) {
        m_player->sendTextMessage(QString::fromLatin1(frame));
    }
    QTRY_VERIFY(std::ranges::contains(requests, QList<QVariant>{u"AP#%"_s}));
    for (const auto *frame : {"@3#AP#9#%", "@9#CharsCheck#0#%", "@9#DONE#%"}) {
        m_player->sendTextMessage(QString::fromLatin1(frame));
    }

    // With their character of before.
    QTRY_VERIFY(std::ranges::any_of(
        requests, [](const auto &request) { return request.constFirst().toString().startsWith(u"@9#CC#9#0#"); }));
    QTRY_VERIFY(current()->item(u"connection-now"_s) == nullptr);
    QCOMPARE(tabs(), u"Phoenix|*Phoenix"_s);
    QVERIFY(current()->item(u"say"_s) != nullptr);
}

void MainWindowTest::edgesFollowTheMouse_data()
{
    QTest::addColumn<QString>("id");
    QTest::addColumn<QPoint>("way");
    QTest::newRow("side") << u"size-side"_s << QPoint(-50, 0);
    QTest::newRow("emotes") << u"size-emotes"_s << QPoint(0, 50);
    QTest::newRow("court record, smaller") << u"size-record"_s << QPoint(0, -50);
    QTest::newRow("court record, larger") << u"size-record"_s << QPoint(0, 50);
}

void MainWindowTest::edgesFollowTheMouse()
{
    QFETCH(const QString, id);
    QFETCH(const QPoint, way);
    m_window->resize(1280, 800);
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    Q_EMIT current()->actionRequested(written(u"over(evidence)"_s));
    QTRY_VERIFY(current()->item(id) != nullptr);
    current()->ensurePolished();
    // Where the layout has it. The court record slides in, up to there.
    const auto place = [this, &id] { return current()->areaOf(id).value_or(QRectF()).center(); };
    const auto shownPlace = [this, &id] {
        const auto *grip = current()->item(id);
        return grip->mapToScene(grip->boundingRect().center());
    };
    QTRY_COMPARE_LE((shownPlace() - place()).manhattanLength(), 1);
    const QPointF before = place();
    const QPoint start = shownPlace().toPoint();

    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, start);
    QTest::mouseMove(m_window.get(), start + way);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, start + way);
    current()->ensurePolished();

    const QPointF moved = place() - before;
    QTRY_COMPARE_LE((shownPlace() - place()).manhattanLength(), 1);
    const double along = way.x() != 0 ? moved.x() - way.x() : moved.y() - way.y();
    QVERIFY2(std::abs(along) <= 1, qPrintable(u"it moved by %1, %2"_s.arg(moved.x()).arg(moved.y())));
}

void MainWindowTest::sizesAreKept()
{
    const auto widthOfSide = [this] {
        current()->ensurePolished();
        return current()->areaOf(u"tabbed"_s).value_or(QRectF()).width();
    };
    const auto openCourtroom = [this] {
        join();
        m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
        QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    };
    openCourtroom();
    const double before = widthOfSide();
    const auto *grip = current()->item(u"size-side"_s);
    const QPoint hold = grip->mapToScene(grip->boundingRect().center()).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, hold);
    QTest::mouseMove(m_window.get(), hold - QPoint(64, 0));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, hold - QPoint(64, 0));
    QTRY_COMPARE_GT(widthOfSide(), before + 60);
    const double after = widthOfSide();

    // On another screen and back, and after the program was closed.
    m_window->open(u"settings"_s);
    m_window->open(u"courtroom"_s);
    QCOMPARE(widthOfSide(), after);
    makeWindow();
    openCourtroom();
    QCOMPARE(widthOfSide(), after);

    // The size comes from the file now, and is taken out of it again.
    m_window->open(u"settings"_s);
    current()->ensurePolished();
    click(u"tab-theme"_s);
    // High enough for the whole page.
    const QSize usual = m_window->size();
    m_window->resize(usual.width(), 2 * usual.height());
    QTRY_COMPARE(current()->height(), m_window->height());
    click(u"reset-sizes"_s);
    m_window->resize(usual);
    m_window->open(u"courtroom"_s);
    QTRY_COMPARE(widthOfSide(), before);
    makeWindow();
    openCourtroom();
    QCOMPARE(widthOfSide(), before);
}

void MainWindowTest::theLayoutCanBeLocked()
{
    openAndWait(u"settings"_s);
    click(u"tab-theme"_s);
    click(u"theme-locked"_s);
    QVERIFY(m_themes->isLayoutLocked());
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"size-side"_s) != nullptr);
    current()->ensurePolished();
    const auto *grip = current()->item(u"size-side"_s);
    QVERIFY(!grip->isEnabled());

    // The open screen follows, and so does each theme its own lock.
    m_themes->setLayoutLocked(false);
    QVERIFY(grip->isEnabled());
    m_themes->setLayoutLocked(true);
    QVERIFY(!grip->isEnabled());
    m_settings->themeName.set(u"square"_s);
    QTRY_COMPARE(m_themes->theme()->info.title, u"Square"_s);
    QVERIFY(!m_themes->isLayoutLocked());
    QTRY_VERIFY(current()->item(u"size-side"_s) != nullptr);
    QVERIFY(current()->item(u"size-side"_s)->isEnabled());
    m_settings->themeName.set(u"default"_s);
    QVERIFY(m_themes->isLayoutLocked());
}

void MainWindowTest::theInterfaceHasTheSizeOfThePlayer()
{
    openAndWait(u"settings"_s);
    m_settings->settingsTab.set(u"theme"_s);
    current()->ensurePolished();
    const auto height = [this] {
        current()->ensurePolished();
        return current()->areaOf(u"text-interface-size"_s)->height();
    };
    const double before = height();
    m_settings->interfaceSize.set(150);
    QCOMPARE(height(), before * 1.5);
    // The other screens have it as well.
    openAndWait(u"about"_s);
    openAndWait(u"settings"_s);
    QCOMPARE(height(), before * 1.5);
}

void MainWindowTest::theStyleSizesTheChatbox()
{
    const auto partOfStage = [this] {
        join();
        m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
        if (!QTest::qWaitFor([this] { return current()->item(u"chatbox"_s) != nullptr; })) {
            return 0.0;
        }
        current()->ensurePolished();
        const QQuickItem *chatbox = current()->item(u"chatbox"_s);
        return chatbox->height() / chatbox->parentItem()->height();
    };
    QCOMPARE_LT(std::abs(partOfStage() - 0.3), 0.01);

    const QString folder = m_folder->filePath(u"themes/default"_s);
    QVERIFY(QDir().mkpath(folder));
    QFile file(folder + u"/user.css"_s);
    QVERIFY(file.open(QIODevice::WriteOnly));
    file.write(":root { --chatbox-height: 40%; }");
    file.close();
    makeWindow();
    QCOMPARE_LT(std::abs(partOfStage() - 0.4), 0.01);
}

void MainWindowTest::panelsKeepTheirWindowsPerServer()
{
    const auto panel = []() -> ao::app::PanelWindow * {
        for (QWindow *window : QGuiApplication::allWindows()) {
            if (auto *found = qobject_cast<ao::app::PanelWindow *>(window); found != nullptr && found->isVisible()) {
                return found;
            }
        }
        return nullptr;
    };
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    click(u"open-pairing"_s);
    QVERIFY(panel() != nullptr);
    constexpr QRect place(150, 160, 400, 300);
    panel()->setGeometry(place);
    click(u"tab-add"_s);
    QTRY_VERIFY(current()->item(u"by-address"_s) != nullptr);
    QVERIFY(panel() != nullptr);
    const std::unique_ptr<QWebSocket> second = joinListed();
    QVERIFY(second != nullptr);
    QVERIFY(panel() == nullptr);
    click(u"tab-1"_s);
    QTRY_VERIFY(panel() != nullptr);
    QCOMPARE(panel()->geometry(), place);
}

void MainWindowTest::aServerLostInTheBackgroundWaits()
{
    m_settings->reconnects.set(false);
    join();
    click(u"tab-add"_s);
    QTRY_VERIFY(current()->item(u"by-address"_s) != nullptr);
    const std::unique_ptr<QWebSocket> second = joinListed();
    QVERIFY(second != nullptr);

    m_player->close();
    const auto servers = [this] { return current()->model().lists.value(u"servers.open"_s); };
    QTRY_VERIFY(!servers().constFirst().value(u"lost"_s).isEmpty());
    QVERIFY(current()->item(u"cards"_s) != nullptr);
    click(u"tab-1"_s);
    QTRY_VERIFY(current()->item(u"by-address"_s) != nullptr);
    current()->ensurePolished();
    QVERIFY(current()->item(u"join-again"_s) != nullptr);
    QCOMPARE(servers().size(), 1);
}

QString MainWindowTest::writeTheme(const QString &screens) const
{
    const QString folder = m_folder->filePath(u"themes/mine"_s);
    QFile file(folder + u"/layout.html"_s);
    const bool isWritten = QDir().mkpath(folder) && file.open(QIODevice::WriteOnly)
        && file.write(u"<html><head></head><body>%1</body></html>"_s.arg(screens).toUtf8()) > 0;
    return isWritten ? folder : QString();
}

void MainWindowTest::whatAThemeDoesNotHaveIsNotThere()
{
    makeWindow(writeTheme(u"<screen name=\"settings\"><div id=\"mine\" on-click=\"back\">Back</div></screen>"_s));
    openAndWait(u"settings"_s);
    QVERIFY(current()->item(u"mine"_s) != nullptr);
    QVERIFY(notice() == nullptr);

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"has no screen servers$"_s));
    click(u"mine"_s);

    QTRY_VERIFY(notice() != nullptr);
    QVERIFY(current()->item(u"mine"_s) != nullptr);
    Q_EMIT notice()->actionRequested(written(u"theme.default"_s));
    QTRY_VERIFY(notice() == nullptr);
    QTRY_VERIFY(current()->item(u"by-address"_s) != nullptr);
}

void MainWindowTest::aThemeWithAMistakeWaitsForItsMaker()
{
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"layout.html:1: "_s));
    makeWindow(writeTheme(u"<screen name=\"settings\"><div></screen>"_s));
    m_window->open(u"settings"_s);
    QTRY_VERIFY(notice() != nullptr);
    QVERIFY(m_window->isVisible());
    QVERIFY(current() == nullptr);
    QVERIFY(notice()->model().texts.value(u"notice.file"_s).endsWith(u"layout.html, line 1"));

    (void)writeTheme(u"<screen name=\"settings\"><div id=\"mine\"></div></screen>"_s);

    QTRY_VERIFY(current() != nullptr && current()->item(u"mine"_s) != nullptr);
    QVERIFY(notice() == nullptr);
}

void MainWindowTest::whatIsSavedShowsAtOnce()
{
    makeWindow(writeTheme(u"<screen name=\"settings\"><div id=\"before\"></div></screen>"_s));
    openAndWait(u"settings"_s);

    (void)writeTheme(u"<screen name=\"settings\"><div id=\"after\"></div></screen>"_s);
    QTRY_VERIFY(current()->item(u"after"_s) != nullptr);

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"layout.html:1: "_s));
    (void)writeTheme(u"<screen name=\"settings\"><div id=\"broken\"></screen>"_s);
    QTRY_VERIFY(notice() != nullptr);
    QVERIFY(current()->item(u"after"_s) != nullptr);
    Q_EMIT notice()->actionRequested(written(u"notice.close"_s));
    QTRY_VERIFY(notice() == nullptr);

    // A file that the theme did not have before, too.
    (void)writeTheme(u"<screen name=\"settings\"><module src=\"more.html\"></module></screen>"_s);
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"layout.html:1: there is no file more.html"_s));
    QTRY_VERIFY(notice() != nullptr);
    QFile more(m_folder->filePath(u"themes/mine/more.html"_s));
    QVERIFY(more.open(QIODevice::WriteOnly));
    more.write("<div id=\"more\"></div>");
    more.close();
    QTRY_VERIFY(current()->item(u"more"_s) != nullptr);
}

void MainWindowTest::anotherThemeCanBeChosen()
{
    (void)writeTheme(u"<screen name=\"settings\"><div id=\"mine\"></div></screen>"_s);
    openAndWait(u"settings"_s);
    const auto choices = [this] { return current()->model().lists.value(u"themes"_s); };
    constexpr qsizetype shippedAndMine = 4;
    QTRY_COMPARE(choices().size(), shippedAndMine);
    QCOMPARE(choices().constLast().value(u"id"_s), u"folder/mine"_s);

    Q_EMIT current()->valueEdited(u"theme.name"_s, typed(u"folder/mine"_s));
    QTRY_VERIFY(current()->item(u"mine"_s) != nullptr);
    m_settings->settingsTab.set(u"theme"_s);
    m_settings->themeName.set(u"square"_s);
    QTRY_VERIFY(current()->item(u"theme-name"_s) != nullptr);
    QCOMPARE(m_themes->theme()->info.title, u"Square"_s);
}

void MainWindowTest::aCopyOfAThemeIsThePlayers_data()
{
    QTest::addColumn<QString>("title");
    QTest::newRow("default") << u"Default"_s;
    QTest::newRow("square") << u"Square"_s;
    QTest::newRow("starter") << u"Starter"_s;
}

void MainWindowTest::aCopyOfAThemeIsThePlayers()
{
    QFETCH(const QString, title);
    openAndWait(u"settings"_s);
    m_settings->themeName.set(title.toLower());
    QTRY_COMPARE(m_themes->theme()->info.title, title);
    const QSignalSpy shown(m_themes.get(), &Themes::folderWanted);

    click(u"tab-theme"_s);
    click(u"theme-copy"_s);

    QTRY_COMPARE(m_themes->theme()->info.title, u"My "_s + title);
    const QString folder = m_folder->filePath(u"themes/my-"_s + title.toLower());
    QCOMPARE(shown.size(), 1);
    QCOMPARE(shown.constFirst().constFirst().toString(), folder);
    QCOMPARE(m_settings->themeName(), u"folder/my-"_s + title.toLower());
    QFile changes(folder + u"/my/changes.css"_s);
    // The guide begins with this file.
    QVERIFY(changes.exists());
    QVERIFY(changes.open(QIODevice::WriteOnly));
    changes.write("#theme-copy { width: 321px; }");
    changes.close();
    constexpr int written = 321;
    const auto width = [this] {
        current()->ensurePolished();
        return qRound(current()->item(u"theme-copy"_s)->width());
    };
    QTRY_COMPARE(width(), written);

    m_themes->copy();
    QTRY_COMPARE(m_themes->theme()->info.title, u"My "_s + title + u" 2"_s);
}

void MainWindowTest::theFontOfTheThemeIsNamed()
{
    openAndWait(u"settings"_s);
    m_settings->settingsTab.set(u"theme"_s);
    const auto shown = [this] { return current()->model().texts.value(u"theme.font"_s); };
    QTRY_COMPARE(shown(), u"Inter"_s);
    m_settings->themeSubtheme.set(u"opendyslexic"_s);
    QTRY_COMPARE(shown(), u"OpenDyslexic"_s);
    m_settings->themeSubtheme.set(QString());
    QTRY_COMPARE(shown(), u"Inter"_s);
}

void MainWindowTest::theServerCanAskForASubtheme()
{
    m_settings->themeName.set(u"starter"_s);
    join();
    m_player->sendTextMessage(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(current()->item(u"say"_s) != nullptr);
    const auto shown = [this] { return m_themes->theme()->subtheme; };
    QTRY_COMPARE(m_themes->theme()->info.title, u"Starter"_s);

    m_player->sendTextMessage(u"ST#light#1#%"_s);
    QTRY_COMPARE(shown(), u"light"_s);
    QVERIFY(current()->item(u"say"_s) != nullptr);

    // The player's own choice wins.
    m_player->sendTextMessage(u"ST##1#%"_s);
    QTRY_COMPARE(shown(), QString());
    m_settings->themeSubtheme.set(u"light"_s);
    QTRY_COMPARE(shown(), u"light"_s);
}

void MainWindowTest::namesThatDoNothingAreReported()
{
    makeWindow(writeTheme(u"<screen name=\"settings\"><div on-click=\"bakc\">Back</div>"
                          "<input bind=\"network.proxy.user\"><input bind=\"network.proxy.usr\"></screen>"_s));
    QTest::ignoreMessage(
        QtWarningMsg,
        QRegularExpression(u"the screen settings uses names that do nothing: bakc, network.proxy.usr$"_s));

    openAndWait(u"settings"_s);
}

void MainWindowTest::onlyKnownPagesOpen()
{
    QDesktopServices::setUrlHandler(u"https"_s, this, "takePage");
    const auto handlerGoes = qScopeGuard([] { QDesktopServices::unsetUrlHandler(u"https"_s); });
    makeWindow(writeTheme(u"<screen name=\"settings\"><div on-click=\"about.open(https://maker.example/)\">Maker</div>"
                          "</screen>"_s));
    openAndWait(u"settings"_s);

    const auto page = [](const QString &address) { return u"about.open(%1)"_s.arg(address); };
    // Its own ones open at once, and the player is asked about those of a theme.
    Q_EMIT current()->actionRequested(written(page(u"https://github.com/SyntaxNyah/AsyncAO"_s)));
    QTRY_COMPARE(m_opened, QStringList{u"https://github.com/SyntaxNyah/AsyncAO"_s});
    Q_EMIT current()->actionRequested(written(page(u"https://maker.example/"_s)));
    QTRY_COMPARE(m_window->findChildren<ao::app::LinkQuestion *>().size(), 1);
    QCOMPARE(m_opened.size(), 1);
}

QTEST_MAIN(MainWindowTest)
#include "tst_mainwindow.moc"
