#include "app/mainwindow.h"

#include "app/aboutmodel.h"
#include "app/courtroompage.h"
#include "app/handlers.h"
#include "app/serverlistpage.h"
#include "app/settingspage.h"
#include "app/updatepage.h"
#include "app/wardrobepage.h"
#include "ui/screen.h"

#include <QDesktopServices>
#include <QGuiApplication>
#include <QLoggingCategory>
#include <QtConcurrentRun>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcWindow, "ao.app.window", QtInfoMsg)

constexpr int defaultWidth = 1280;
constexpr int defaultHeight = 720;

// The About screen keeps the theme it was made as.
constexpr QLatin1StringView aboutTheme{":/themes/about"};

// Not a screen to open: it lies over the others.
constexpr QLatin1StringView updateScreen{"update"};

} // namespace

MainWindow::MainWindow(const Services &services, QList<QUrl> serverListAddresses, const QString &theme)
    : m_services(services), m_serverListAddresses(std::move(serverListAddresses)),
      m_themeFolders{theme, defaultTheme, aboutTheme}
{
    setTitle(QGuiApplication::applicationName());
    resize(defaultWidth, defaultHeight);
    connect(m_services.updates, &Updates::changed, this, &MainWindow::showUpdate);
    // Queued, because a connection can end while its screen goes.
    connect(m_services.connections, &Connections::openChanged, this, &MainWindow::showUpdate, Qt::QueuedConnection);
}

void MainWindow::enter(const std::shared_ptr<Room> &room)
{
    m_room = room;
    m_services.media->useServer(room->assets().base());
    m_services.presence->enterServer(room->server().listedName);
    m_courtroom
        = std::make_shared<Courtroom>(room, *m_services.settings, m_services.media->manager(), *m_services.player);
    connect(room.get(), &Room::entered, this, [this] { open(u"courtroom"_s); });
    connect(room.get(), &Room::changed, this, [this] { m_services.media->useServer(m_room->assets().base()); });
    // Queued, because the room goes with it.
    connect(
        room.get(), &Room::ended, this,
        [this, room = std::weak_ptr(room)](const QString &reason) {
            if (room.lock() != m_room) {
                return;
            }
            const RoomServer server = m_room->server();
            leaveServer();
            if (auto *page = m_screen->findChild<ServerListPage *>(Qt::FindDirectChildrenOnly)) {
                page->showLost(server, reason);
            }
        },
        Qt::QueuedConnection);
    open(u"wardrobe"_s);
}

void MainWindow::leaveServer()
{
    // The Wardrobe screen keeps it for a moment longer.
    m_room->disconnect(this);
    m_wantedPanel.clear();
    m_panels.clear();
    m_room.reset();
    m_courtroom.reset();
    open(QString(firstScreen));
    m_services.presence->leaveServer();
}

const MainWindow::ScreenKind *MainWindow::kindOf(const QString &screenName)
{
    static constexpr std::array kinds{
        ScreenKind{.name = firstScreen, .addPages = &MainWindow::addServerList},
        ScreenKind{.name = QLatin1StringView("settings"), .addPages = &MainWindow::addSettings},
        ScreenKind{.name = QLatin1StringView("about"), .addPages = &MainWindow::addAbout},
        ScreenKind{.name = QLatin1StringView("wardrobe"), .needsRoom = true, .addPages = &MainWindow::addWardrobe},
        ScreenKind{.name = QLatin1StringView("courtroom"), .needsRoom = true, .addPages = &MainWindow::addCourtroom}};
    const auto kind = std::ranges::find_if(kinds, [&](const ScreenKind &each) { return each.name == screenName; });
    return kind != kinds.end() ? &*kind : nullptr;
}

QString MainWindow::folderFor(const QString &screenName) const
{
    const auto canHaveIt = [this, &screenName](const QString &folder) {
        const auto theme = m_themes.constFind(folder);
        return theme == m_themes.cend() || (*theme != nullptr && (*theme)->screen(screenName) != nullptr);
    };
    const auto folder = std::ranges::find_if(m_themeFolders, canHaveIt);
    return folder != m_themeFolders.end() ? *folder : QString();
}

void MainWindow::open(const QString &screenName)
{
    const ScreenKind *kind = kindOf(screenName);
    const bool canOpen = kind != nullptr && (!kind->needsRoom || m_room != nullptr);
    const QString folder = canOpen ? folderFor(screenName) : QString();
    if (kind == nullptr || folder.isEmpty()) {
        qCWarning(lcWindow).noquote() << u"there is no screen %1"_s.arg(screenName);
        return;
    }
    m_wanted = screenName;
    if (m_themes.contains(folder)) {
        showScreen(*kind, folder);
    } else {
        load(folder);
    }
}

void MainWindow::load(const QString &folder)
{
    if (m_loadingFolders.contains(folder)) {
        return;
    }
    m_loadingFolders.insert(folder);
    QtConcurrent::run(ui::loadTheme, folder).then(this, [this, folder](const ui::LoadedTheme &theme) {
        m_loadingFolders.remove(folder);
        m_themes.insert(folder, theme.value_or(nullptr));
        if (!theme) {
            const ui::LoadError &error = theme.error();
            qCCritical(lcWindow).noquote() << u"%1:%2: %3"_s.arg(error.file).arg(error.line).arg(error.message);
        }
        // Either it has the screen, or the next theme is tried.
        open(m_wanted);
        showUpdate();
        if (!m_wantedPanel.isEmpty()) {
            popOut(std::exchange(m_wantedPanel, {}));
        }
        // Also without a theme the window opens, so that the program does not go on unseen.
        if (!isVisible() && m_loadingFolders.isEmpty()) {
            show();
        }
    });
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
    new UpdatePage(screen, *m_services.updates);
}

void MainWindow::addAbout(ui::Screen &screen) // NOLINT(readability-convert-member-functions-to-static)
{
    screen.setModel(aboutModel());
}

void MainWindow::addWardrobe(ui::Screen &screen)
{
    new WardrobePage(screen, m_room, *m_services.wardrobe, m_services.media->manager(), *m_services.pictures);
}

void MainWindow::addCourtroom(ui::Screen &screen)
{
    new CourtroomPage(screen, m_courtroom, *m_services.pictures);
}

void MainWindow::addActions(ui::Screen &screen)
{
    // Queued, because the screen an action comes from can go with it.
    auto *actions = new Handlers(screen, &screen, Qt::QueuedConnection);
    actions->onAction(u"open"_s, [this](const QString &screenName) { open(screenName); });
    actions->onAction(u"back"_s, [this](const QString &) {
        open(m_room == nullptr ? QString(firstScreen) : m_room->hasEntered() ? u"courtroom"_s : u"wardrobe"_s);
    });
    actions->onAction(u"leave"_s, [this](const QString &) {
        if (m_room != nullptr) {
            leaveServer();
        }
    });
    actions->onAction(u"pop-out"_s, [this](const QString &panel) { popOut(panel); });
    actions->onAction(u"about.open"_s, [](const QString &page) { QDesktopServices::openUrl(QUrl(page)); });
}

void MainWindow::reportUnknownNames(const ui::Screen &screen, const QString &screenName, const QString &folder)
{
    const ui::Element *markup = m_themes.value(folder)->screen(screenName);
    if (m_checked.contains(markup)) {
        return;
    }
    m_checked.insert(markup);
    const QStringList unknown = unknownNames(*markup, screen.findChildren<const Handlers *>());
    if (!unknown.isEmpty()) {
        qCWarning(lcWindow).noquote() << u"%1: the screen %2 uses names that do nothing: %3"_s.arg(folder, screenName,
                                                                                                   unknown.join(u", "));
    }
}

void MainWindow::showScreen(const ScreenKind &kind, const QString &folder)
{
    const QString screenName = kind.name;
    if (m_screen != nullptr && m_screenName == screenName) {
        return;
    }
    // The new screen is built and laid out before the old one goes, so that the next frame has the new one only.
    auto *screen = new ui::Screen(m_themes.value(folder), screenName, {}, contentItem());
    (this->*kind.addPages)(*screen);
    addActions(*screen);
    reportUnknownNames(*screen, screenName, folder);
    screen->setSize(size());
    screen->ensurePolished();

    if (m_screen != nullptr) {
        m_screen->setVisible(false);
        m_screen->deleteLater();
    }
    m_screen = screen;
    m_screenName = screenName;
    showUpdate();
}

void MainWindow::popOut(const QString &panel)
{
    const QString folder = folderFor(PanelWindow::screenName);
    if (m_courtroom == nullptr || panel.isEmpty() || folder.isEmpty()) {
        return;
    }
    if (!m_themes.contains(folder)) {
        // Comes back here.
        m_wantedPanel = panel;
        load(folder);
        return;
    }
    m_courtroom->setDocked(panel, false);
    std::unique_ptr<PanelWindow> &window = m_panels[panel];
    if (window == nullptr) {
        window = std::make_unique<PanelWindow>(m_themes.value(folder), panel, m_courtroom, *m_services.pictures);
        reportUnknownNames(window->screen(), PanelWindow::screenName, folder);
        // The program ends with the main window, whatever else is open.
        window->setTransientParent(this);
        // Queued, because the window is still at work.
        connect(
            window.get(), &QWindow::visibleChanged, this,
            [this, panel] {
                if (const auto closed = m_panels.find(panel);
                    closed != m_panels.end() && !closed->second->isVisible()) {
                    m_panels.erase(closed);
                }
            },
            Qt::QueuedConnection);
    }
    window->show();
    window->raise();
    window->requestActivate();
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
        const QString folder = folderFor(updateScreen);
        if (folder.isEmpty()) {
            return;
        }
        if (!m_themes.contains(folder)) {
            // Comes back here.
            load(folder);
            return;
        }
        m_overlay = new ui::Screen(m_themes.value(folder), updateScreen, m_services.updates->model(), contentItem());
        new UpdatePage(*m_overlay, *m_services.updates);
        reportUnknownNames(*m_overlay, updateScreen, folder);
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
