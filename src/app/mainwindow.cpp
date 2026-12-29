// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/mainwindow.h"

#include "app/aboutmodel.h"
#include "app/accountspage.h"
#include "app/courtroompage.h"
#include "app/demopage.h"
#include "app/extrahosts.h"
#include "app/handlers.h"
#include "app/hotkeypage.h"
#include "app/linkquestion.h"
#include "app/links.h"
#include "app/logspage.h"
#include "app/serverlistpage.h"
#include "app/settingspage.h"
#include "app/themespage.h"
#include "app/updatepage.h"
#include "app/wardrobepage.h"
#include "ui/flag.h"
#include "ui/screen.h"

#include <QCloseEvent>
#include <QDesktopServices>
#include <QDir>
#include <QFileInfo>
#include <QGuiApplication>
#include <QLoggingCategory>
#include <QtConcurrentRun>

#include <algorithm>
#include <array>
#include <iterator>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcWindow, "ao.app.window", QtInfoMsg)

constexpr int defaultWidth = 1280;
constexpr int defaultHeight = 720;

// Not a screen to open: it lies over the others.
constexpr QLatin1StringView updateScreen{"update"};

// The variables that the player can change by dragging.
void addSizes(const ui::Element &element, QSet<QString> &names)
{
    if (const QString name = element.attributes.value(u"resize"_s); !name.isEmpty()) {
        names.insert(name);
    }
    for (const auto &child : element.children) {
        addSizes(*child, names);
    }
}

} // namespace

MainWindow::MainWindow(Services services, QList<QUrl> serverListAddresses)
    : m_services(services), m_serverListAddresses(std::move(serverListAddresses)), m_notice(*m_services.themes, *this)
{
    setTitle(QGuiApplication::applicationName());
    resize(defaultWidth, defaultHeight);
    m_windowPlace = std::make_unique<WindowPlace>(*this, *m_services.settings);
    connect(m_services.themes, &Themes::changed, this, &MainWindow::onThemeChanged);
    connect(m_services.updates, &Updates::changed, this, &MainWindow::showUpdate);
    connect(&m_hotkeys, &Hotkeys::requested, this, [this](const ui::Request &request) {
        if (m_screen != nullptr && m_overlay == nullptr) {
            Q_EMIT m_screen->actionRequested(request);
        }
    });
    connect(&m_note, &Note::ended, this, &MainWindow::showSessions);
    // Queued, because a connection can end while its screen goes.
    connect(m_services.connections, &Connections::openChanged, this, &MainWindow::showUpdate, Qt::QueuedConnection);
}

MainWindow::~MainWindow()
{
    // Their pages use what the window has.
    qDeleteAll(contentItem()->findChildren<ui::Screen *>(Qt::FindDirectChildrenOnly));
}

void MainWindow::enter(const std::shared_ptr<Room> &room)
{
    m_services.media->useServer(room->assets().base(), room->server().name);
    // Beside the others on the same connection.
    const auto last = std::ranges::find_if(m_sessions.rbegin(), m_sessions.rend(),
                                           [&room](const auto &each) { return each->room()->isConnectedWith(*room); });
    Session *session
        = m_sessions
              .insert(last != m_sessions.rend() ? last.base() : m_sessions.end(),
                      std::make_unique<Session>(++m_lastSession, room, *m_services.settings, *m_services.passwords,
                                                *m_services.inventory, *m_services.chatLogs,
                                                m_services.media->manager(), m_services.sound))
              ->get();
    connect(session, &Session::changed, this, &MainWindow::showSessions);
    const auto showPlaceInFront = [this, session] {
        if (session == m_session) {
            updatePresence();
        }
    };
    connect(session->courtroom().get(), &Courtroom::changed, session, showPlaceInFront);
    connect(room.get(), &Room::playersChanged, session, showPlaceInFront);
    connect(room.get(), &Room::areasChanged, session, showPlaceInFront);
    // Until the player comes back to it; a window in use does not blink.
    connect(session->courtroom().get(), &Courtroom::playerCalled, session, [this, session](const QString &text) {
        alert(0);
        m_services.notifications->notify(session->room()->server().name, text);
    });
    connect(room.get(), &Room::entered, session, [this, session] {
        if (session == m_session && !isDemoInUse()) {
            openScreenOf(session);
        }
    });
    connect(room.get(), &Room::changed, session, [this, session] {
        m_services.media->useServer(session->room()->assets().base(), session->room()->server().name);
    });
    connect(room.get(), &Room::subthemeChanged, session, [this, session] {
        if (session == m_session) {
            m_services.themes->setServerSubtheme(session->room()->subtheme());
        }
    });
    // Queued, because the room goes with it.
    connect(
        room.get(), &Room::ended, session,
        [this, session](const QString &reason) {
            session->lose(reason);
            // Otherwise the player gets to see it when they go back there.
            if (session == m_session && !isDemoInUse()) {
                showLost(*session);
            }
        },
        Qt::QueuedConnection);
    bringToFront(session);
}

void MainWindow::updatePresence() const
{
    const Courtroom &courtroom = *m_session->courtroom();
    PlayerLocation place{.character = courtroom.character(), .showname = {}, .area = room()->areaName()};
    if (!place.character.isEmpty()) {
        place.showname = courtroom.showname().isEmpty() ? courtroom.usualShowname() : courtroom.showname();
    }
    m_services.presence->setLocation(place);
}

void MainWindow::openScreenOf(const Session *session)
{
    open(session == nullptr ? QString(firstScreen) : session->room()->hasEntered() ? u"courtroom"_s : u"wardrobe"_s);
}

void MainWindow::bringToFront(Session *session)
{
    if (session != m_session) {
        // The rest of it was meant for the other server.
        m_hotkeys.stop();
        if (m_session != nullptr) {
            m_session->setInFront(false);
        }
        m_session = session;
        if (session != nullptr) {
            session->setInFront(true);
            m_services.presence->enterServer(room()->server().listedName);
            updatePresence();
        } else {
            m_services.presence->leaveServer();
        }
        m_services.themes->setServerSubtheme(session != nullptr ? room()->subtheme() : QString());
    }
    openScreenOf(session);
}

bool MainWindow::canAddPlayer() const
{
    return m_session != nullptr && !m_session->isLost() && !room()->isAway()
        && room()->features().has(courtroom::feature::severalPlayers);
}

void MainWindow::addPlayer()
{
    if (!canAddPlayer() || m_newPlayer != nullptr) {
        return;
    }
    m_note.clear();
    m_newPlayer = room()->createAnotherPlayer();
    connect(m_newPlayer.get(), &Room::ready, this, [this] {
        const std::shared_ptr<Room> added = std::exchange(m_newPlayer, nullptr);
        added->disconnect(this);
        enter(added);
    });
    // Queued, because the room goes with it.
    connect(
        m_newPlayer.get(), &Room::ended, this,
        [this](const QString &reason) {
            m_newPlayer.reset();
            m_note.say(reason);
            showSessions();
        },
        Qt::QueuedConnection);
    m_newPlayer->open();
    showSessions();
}

std::function<bool(const std::unique_ptr<Session> &)> MainWindow::endsWith(const Session &session)
{
    return [&session](const std::unique_ptr<Session> &other) {
        return other.get() == &session
            || (session.room()->isFirstPlayer() && other->room()->isConnectedWith(*session.room()));
    };
}

void MainWindow::closeSession(const Session &session)
{
    const auto isLeaving = endsWith(session);
    if (m_newPlayer != nullptr && session.room()->isFirstPlayer() && m_newPlayer->isConnectedWith(*session.room())) {
        m_newPlayer->disconnect(this);
        m_newPlayer.reset();
    }
    const auto index = std::distance(m_sessions.begin(), std::ranges::find_if(m_sessions, isLeaving));
    std::vector<std::unique_ptr<Session>> staying;
    // The Wardrobe screen keeps the room for a moment longer.
    std::vector<std::unique_ptr<Session>> ended;
    for (std::unique_ptr<Session> &each : m_sessions) {
        (isLeaving(each) ? ended : staying).push_back(std::move(each));
    }
    m_sessions = std::move(staying);
    for (const auto &each : ended) {
        each->room()->disconnect(this);
        each->disconnect(this);
    }
    if (std::ranges::contains(ended, m_session, &std::unique_ptr<Session>::get)) {
        const auto last = std::ssize(m_sessions) - 1;
        bringToFront(m_sessions.empty() ? nullptr
                                        : m_sessions.at(static_cast<std::size_t>(std::min(index, last))).get());
    }
    showSessions();
}

void MainWindow::askToCloseSession(const Session &session)
{
    const bool endsOthers = std::ranges::count_if(m_sessions, endsWith(session)) > 1;
    // A theme that cannot ask does not keep the player here.
    if (endsOthers && !session.isLost() && hasAction(*theme()->screen(m_screenName), u"server.leave.sure"_s)) {
        m_leaving = session.number();
        showSessions();
    } else {
        closeSession(session);
    }
}

void MainWindow::showLost(const Session &session)
{
    // Copies, because the session goes.
    const auto [server, reason] = std::pair(session.room()->server(), session.lostReason());
    // When the whole connection is gone, the others have nothing else to say.
    const auto first = std::ranges::find_if(m_sessions, [&session](const auto &each) {
        return each->isLost() && each->room()->isFirstPlayer() && each->room()->isConnectedWith(*session.room());
    });
    closeSession(first != m_sessions.end() ? **first : session);
    open(QString(firstScreen));
    if (auto *page = m_screen->findChild<ServerListPage *>(Qt::FindDirectChildrenOnly)) {
        page->showLost(server, reason);
    }
}

Session *MainWindow::sessionOf(const QString &number) const
{
    const auto session = std::ranges::find(m_sessions, number.toInt(), [](const auto &each) { return each->number(); });
    return session != m_sessions.end() ? session->get() : nullptr;
}

void MainWindow::showSessions()
{
    if (m_screen != nullptr) {
        m_screen->setCommonModel(sessionsModel());
    }
}

ui::Model MainWindow::sessionsModel() const
{
    QList<ui::Model::Entry> entries;
    for (const auto &session : m_sessions) {
        entries.append(session->entry());
    }
    const bool isAway = m_session != nullptr && room()->isAway();
    const Session *leaving = m_leaving ? sessionOf(QString::number(*m_leaving)) : nullptr;
    QStringList leavingToo;
    if (leaving != nullptr) {
        for (const auto &session : m_sessions) {
            if (session.get() != leaving && endsWith(*leaving)(session)) {
                const QString character = session->entry().value(u"character"_s);
                leavingToo.append(character.isEmpty() ? tr("one without a character") : character);
            }
        }
    }
    return {.texts = {{u"servers.any"_s, ui::flag(!m_sessions.empty())},
                      {u"server.players.can"_s, ui::flag(canAddPlayer())},
                      {u"server.players.waiting"_s, ui::flag(m_newPlayer != nullptr)},
                      {u"server.players.problem"_s, m_note.text()},
                      {u"server.leaving"_s, leaving != nullptr ? leaving->room()->server().name : QString()},
                      {u"server.leaving.too"_s, leavingToo.join(u", "_s)},
                      {u"server.away"_s, ui::flag(isAway)},
                      {u"server.problem"_s, isAway ? room()->problem() : QString()}},
            .lists = {{u"servers.open"_s, entries}}};
}

const MainWindow::ScreenKind *MainWindow::kindOf(const QString &screenName)
{
    static constexpr std::array kinds{
        ScreenKind{.name = firstScreen, .addPages = &MainWindow::addServerList},
        ScreenKind{.name = QLatin1StringView("settings"), .addPages = &MainWindow::addSettings},
        ScreenKind{.name = QLatin1StringView("about"), .addPages = &MainWindow::addAbout},
        ScreenKind{.name = QLatin1StringView("logs"), .addPages = &MainWindow::addLogs},
        ScreenKind{.name = QLatin1StringView("demo"), .needsDemo = true, .addPages = &MainWindow::addDemo},
        ScreenKind{.name = QLatin1StringView("wardrobe"), .needsRoom = true, .addPages = &MainWindow::addWardrobe},
        ScreenKind{.name = QLatin1StringView("courtroom"), .needsRoom = true, .addPages = &MainWindow::addCourtroom}};
    const auto kind = std::ranges::find_if(kinds, [&](const ScreenKind &each) { return each.name == screenName; });
    return kind != kinds.end() ? &*kind : nullptr;
}

bool MainWindow::hasScreen(const QString &screenName) const
{
    return theme() != nullptr && theme()->screen(screenName) != nullptr;
}

void MainWindow::open(const QString &screenName)
{
    const ScreenKind *kind = kindOf(screenName);
    if (kind == nullptr || !canOpen(*kind)) {
        qCWarning(lcWindow).noquote() << u"there is no screen %1"_s.arg(screenName);
        return;
    }
    m_wanted = screenName;
    if (theme() == nullptr) {
        // Comes back here through onThemeChanged().
        return;
    }
    if (!hasScreen(screenName)) {
        qCWarning(lcWindow).noquote() << u"%1 has no screen %2"_s.arg(m_services.themes->folder(), screenName);
        m_notice.setMissingScreen(screenName);
        return;
    }
    m_notice.setMissingScreen({});
    showScreen(*kind);
}

void MainWindow::onThemeChanged()
{
    m_checked.clear();
    if (m_overlay != nullptr) {
        m_overlay->setVisible(false);
        m_overlay->deleteLater();
        m_overlay = nullptr;
    }
    if (m_session != nullptr) {
        m_session->setPanels(nullptr);
    }
    if (const ScreenKind *kind = kindOf(m_wanted); kind != nullptr && canOpen(*kind)) {
        open(m_wanted);
    } else {
        openScreenOf(m_session);
    }
    if (!isVisible()) {
        // Not show(), which would forget that it is maximised.
        setVisible(true);
    }
}

void MainWindow::connectUserStyle(ui::Screen &screen) const
{
    const auto show = [this, &screen] {
        // The screen of a theme that was just left has none any more.
        if (const UserStyle *style = m_services.themes->userStyle()) {
            screen.setVariables(style->changes());
        }
        constexpr double wholePercent = 100;
        screen.setZoom(m_services.settings->interfaceSize() / wholePercent);
        screen.setLayoutLocked(m_services.themes->isLayoutLocked());
    };
    connect(m_services.settings, &config::Settings::valueChanged, &screen, [this, show](const QString &key) {
        if (key == m_services.settings->interfaceSize.key() || key == m_services.settings->lockedLayouts.key()) {
            show();
        }
    });
    if (const UserStyle *style = m_services.themes->userStyle()) {
        connect(&screen, &ui::Screen::variableEdited, style, &UserStyle::setVariable);
        connect(style, &UserStyle::changed, &screen, show);
    }
    show();
}

void MainWindow::resetSizes()
{
    UserStyle *style = m_services.themes->userStyle();
    if (style == nullptr) {
        return;
    }
    QSet<QString> names;
    addSizes(*theme()->layout, names);
    for (const QString &name : std::as_const(names)) {
        style->setVariable(name, {});
    }
}

void MainWindow::addServerList(ui::Screen &screen)
{
    const auto *page = new ServerListPage(screen, *m_services.settings, *m_services.passwords, *m_services.connections,
                                          m_serverListAddresses);
    connect(page, &ServerListPage::joined, this, &MainWindow::enter);
}

void MainWindow::addSettings(ui::Screen &screen)
{
    new SettingsPage(screen, *m_services.settings, *m_services.passwords);
    new AccountsPage(screen, *m_services.settings, *m_services.passwords);
    new ExtraHosts(screen, *m_services.settings, *m_services.media);
    new UpdatePage(screen, *m_services.updates);
    new HotkeyPage(screen, m_hotkeys);
    new ThemesPage(screen, *m_services.settings, *m_services.themes);
}

void MainWindow::addAbout(ui::Screen &screen) // NOLINT(readability-convert-member-functions-to-static)
{
    screen.setModel(aboutModel());
}

void MainWindow::addLogs(ui::Screen &screen)
{
    const auto *page = new LogsPage(screen, *m_services.chatLogs);
    connect(page, &LogsPage::folderWanted, this, [](const QString &folder) {
        QDir().mkpath(folder);
        QDesktopServices::openUrl(QUrl::fromLocalFile(folder));
    });
    // Queued, because the page goes with it.
    connect(page, &LogsPage::demoWanted, this, &MainWindow::playDemo, Qt::QueuedConnection);
}

void MainWindow::playDemo(const QString &path)
{
    const QString assets = m_session != nullptr ? room()->assets().base().toString() : QString();
    m_demo = std::make_shared<DemoPlayer>(path, *m_services.settings, *m_services.media, assets, m_services.sound);
    m_demoEditor = std::make_shared<DemoEditor>(path, m_demo);
    m_demoExport
        = std::make_shared<DemoExport>(path, *m_services.settings, *m_services.media, *m_services.pictures, assets);
    open(u"demo"_s);
}

void MainWindow::addDemo(ui::Screen &screen)
{
    new DemoPage(screen, m_demo, m_demoEditor, m_demoExport, *m_services.settings, *m_services.pictures, theme());
}

void MainWindow::addWardrobe(ui::Screen &screen)
{
    new WardrobePage(screen, room(), *m_services.wardrobe, m_services.media->manager(), *m_services.pictures);
}

void MainWindow::addCourtroom(ui::Screen &screen)
{
    new CourtroomPage(screen, m_session->courtroom(), m_session->places(), *m_services.pictures, m_hotkeys);
}

Handlers &MainWindow::handlersFor(ui::Screen &screen) const
{
    // Queued, because the screen an action comes from can go with it.
    auto *actions = new Handlers(screen, &screen, Qt::QueuedConnection);
    actions->lockWhile([this] { return isExporting(); });
    return *actions;
}

void MainWindow::addActions(ui::Screen &screen)
{
    Handlers &actions = handlersFor(screen);
    // For those that lead to another screen.
    const auto onLeaving = [this, &actions](const QString &name, const Handlers::Handler &handler) {
        // Those with a number are about one of the servers.
        actions.onAction(name, {{u"servers.open"_s}}, [this, handler](const QString &argument) {
            askBeforeLeavingDemo([handler, argument] { handler(argument); });
        });
    };
    onLeaving(u"open"_s, [this](const QString &screenName) { open(screenName); });
    onLeaving(u"back"_s, [this](const QString &) {
        if (m_session != nullptr && m_session->isLost()) {
            showLost(*m_session);
        } else {
            openScreenOf(m_session);
        }
    });
    onLeaving(u"leave"_s, [this](const QString &) {
        if (m_session != nullptr) {
            askToCloseSession(*m_session);
        }
    });
    onLeaving(u"server"_s, [this](const QString &number) {
        if (Session *session = sessionOf(number); session != nullptr && session->isLost()) {
            showLost(*session);
        } else if (session != nullptr) {
            bringToFront(session);
        }
    });
    onLeaving(u"server.leave"_s, [this](const QString &number) {
        if (const Session *session = sessionOf(number)) {
            askToCloseSession(*session);
        }
    });
    onLeaving(u"server.leave.sure"_s, [this](const QString &) {
        const auto number = std::exchange(m_leaving, std::nullopt);
        if (const Session *session = number ? sessionOf(QString::number(*number)) : nullptr) {
            closeSession(*session);
        }
    });
    actions.onAction(u"server.leave.cancel"_s, [this](const QString &) {
        m_leaving.reset();
        showSessions();
    });
    onLeaving(u"server.add-player"_s, [this](const QString &) { addPlayer(); });
    actions.onAction(u"server.reconnect"_s, [this](const QString &) {
        if (m_session != nullptr) {
            room()->reconnect();
        }
    });
    actions.onAction(u"sizes.reset"_s, [this](const QString &) { resetSizes(); });
    actions.onAction(u"about.open"_s, {{u"about.links."_s, u"url"_s}}, [&screen](const QString &page) {
        if (isAboutLink(page)) {
            openWebPage(QUrl(page));
        } else if (screen.window() != nullptr) {
            // One of the theme's.
            LinkQuestion::ask(*screen.window(), QUrl(page));
        }
    });
}

void MainWindow::reportUnknownNames(const ui::Screen &screen, const QString &screenName)
{
    const ui::Element *markup = theme()->screen(screenName);
    if (m_checked.contains(markup)) {
        return;
    }
    m_checked.insert(markup);
    const QStringList unknown = unknownNames(*markup, screen.findChildren<const Handlers *>());
    if (!unknown.isEmpty()) {
        qCWarning(lcWindow).noquote() << u"%1: the screen %2 uses names that do nothing: %3"_s.arg(
            m_services.themes->folder(), screenName, unknown.join(u", "));
    }
    if (theme()->info.panels.isEmpty() && hasAction(*markup, u"panel"_s)) {
        qCWarning(lcWindow).noquote()
            << u"%1: layout.html does not name the panels, so none of them is in front at the beginning"_s.arg(
                   m_services.themes->folder());
    }
}

void MainWindow::showScreen(const ScreenKind &kind)
{
    const QString screenName = kind.name;
    if (m_screen != nullptr && m_shownTheme == theme() && m_screenName == screenName
        && (!kind.needsRoom || m_shownSession == m_session)) {
        return;
    }
    // The new screen is built and laid out before the old one goes, so that the next frame has the new one only.
    auto *screen = new ui::Screen(theme(), screenName, {}, contentItem());
    (this->*kind.addPages)(*screen);
    addActions(*screen);
    screen->setCommonModel(sessionsModel());
    connectUserStyle(*screen);
    reportUnknownNames(*screen, screenName);
    screen->setSize(size());
    screen->ensurePolished();

    if (m_screen != nullptr) {
        m_screen->setVisible(false);
        m_screen->deleteLater();
    }
    m_screen = screen;
    m_screenName = screenName;
    if (!kind.needsDemo) {
        m_demoEditor.reset();
        m_demo.reset();
        m_demoExport.reset();
    }
    if (m_session != nullptr) {
        m_session->setQuiet(m_demo != nullptr);
    }
    m_shownTheme = theme();
    m_notice.setAlone(false);
    m_shownSession = m_session;
    showUpdate();
    showPanelWindows();
}

void MainWindow::showPanelWindows()
{
    if (m_session == nullptr || !hasScreen(PanelWindow::screenName)) {
        return;
    }
    if (m_session->panels() == nullptr) {
        m_session->setPanels(std::make_unique<PanelWindows>(theme(), m_session->courtroom(), m_session->places(),
                                                            *m_services.pictures, m_hotkeys, *this));
        connect(m_session->panels(), &PanelWindows::opened, this, [this](ui::Screen &screen) {
            // Other screens open in the main window.
            handlersFor(screen).onAction(u"open"_s, [this](const QString &screenName) {
                askBeforeLeavingDemo([this, screenName] { open(screenName); });
                requestActivate();
            });
            reportUnknownNames(screen, PanelWindow::screenName);
            connectUserStyle(screen);
        });
    }
    m_session->panels()->setHome(*m_screen);
}

void MainWindow::showUpdate()
{
    if (m_screen == nullptr) {
        return;
    }
    // Never on top of a server the player is on.
    if (m_services.updates->isAnnouncementDue() && !m_services.connections->isAnyOpen()) {
        // Comes back here through changed().
        m_services.updates->openWhatsNew();
        return;
    }
    const bool isWanted = m_services.updates->isWhatsNewOpen();
    if (isWanted && m_overlay == nullptr) {
        if (!hasScreen(updateScreen)) {
            return;
        }
        m_overlay = new ui::Screen(theme(), updateScreen, m_services.updates->model(), contentItem());
        new UpdatePage(*m_overlay, *m_services.updates);
        connectUserStyle(*m_overlay);
        reportUnknownNames(*m_overlay, updateScreen);
        m_overlay->setZ(1);
        m_overlay->setSize(size());
        m_overlay->ensurePolished();
        m_overlay->forceActiveFocus();
    } else if (!isWanted && m_overlay != nullptr) {
        m_overlay->setVisible(false);
        m_overlay->deleteLater();
        m_overlay = nullptr;
    }
    // Nothing behind it takes the mouse or the keys.
    m_screen->setEnabled(m_overlay == nullptr);
}

void MainWindow::resizeEvent(QResizeEvent *event)
{
    QQuickWindow::resizeEvent(event);
    if (m_screen != nullptr) {
        m_screen->setSize(size());
    }
    if (m_overlay != nullptr) {
        m_overlay->setSize(size());
    }
    m_notice.fitWindow();
}

bool MainWindow::mustAskAboutDemo() const
{
    return isDemoUnsaved() && hasScreen(u"demo"_s) && hasAction(*theme()->screen(u"demo"_s), DemoPage::discardAction);
}

void MainWindow::askBeforeLeavingDemo(const std::function<void()> &go)
{
    if (!mustAskAboutDemo()) {
        go();
        return;
    }
    if (m_overlay != nullptr) {
        // It would hide the question.
        m_services.updates->later();
    }
    m_demoEditor->askBeforeLeaving(go);
}

void MainWindow::closeEvent(QCloseEvent *event)
{
    if (mustAskAboutDemo()) {
        event->ignore();
        askBeforeLeavingDemo([this] { close(); });
    } else {
        QQuickWindow::closeEvent(event);
    }
}

void MainWindow::keyPressEvent(QKeyEvent *event)
{
    if (m_overlay != nullptr && event->key() == Qt::Key_Escape && !m_services.updates->isInstalling()) {
        m_services.updates->later();
        return;
    }
    QQuickWindow::keyPressEvent(event);
}

} // namespace ao::app

#include "moc_mainwindow.cpp"
