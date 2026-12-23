#include "app/mainwindow.h"

#include "app/aboutmodel.h"
#include "app/action.h"
#include "app/courtroompage.h"
#include "app/serverlistpage.h"
#include "app/settingspage.h"
#include "app/updatepage.h"
#include "app/wardrobepage.h"
#include "ui/screen.h"

#include <QDesktopServices>
#include <QGuiApplication>
#include <QLoggingCategory>
#include <QtConcurrentRun>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcWindow, "ao.app.window", QtInfoMsg)

constexpr int defaultWidth = 1280;
constexpr int defaultHeight = 720;

// Which theme has the screen. The About screen keeps the theme it was made as.
QString themeFolderOf(const QString &screenName)
{
    return screenName == u"about" ? u":/themes/about"_s : u":/themes/default"_s;
}

bool isScreen(const QString &name)
{
    return name == u"servers" || name == u"settings" || name == u"about" || name == u"wardrobe" || name == u"courtroom";
}

// Only for a player on a server.
bool needsRoom(const QString &name)
{
    return name == u"wardrobe" || name == u"courtroom";
}

} // namespace

MainWindow::MainWindow(const Services &services, QList<QUrl> serverListAddresses)
    : m_services(services), m_serverListAddresses(std::move(serverListAddresses))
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
    m_room.reset();
    m_courtroom.reset();
    open(QString(firstScreen));
    m_services.presence->leaveServer();
}

void MainWindow::open(const QString &screenName)
{
    if (!isScreen(screenName) || (needsRoom(screenName) && m_room == nullptr)) {
        qCWarning(lcWindow).noquote() << u"there is no screen %1"_s.arg(screenName);
        return;
    }
    m_wanted = screenName;
    const QString folder = themeFolderOf(screenName);
    if (m_themes.contains(folder)) {
        showScreen(screenName);
    } else if (!m_loadingFolders.contains(folder)) {
        load(folder);
    }
}

void MainWindow::load(const QString &folder)
{
    m_loadingFolders.insert(folder);
    QtConcurrent::run(ui::loadTheme, folder).then(this, [this, folder](const ui::LoadedTheme &theme) {
        m_loadingFolders.remove(folder);
        if (theme) {
            m_themes.insert(folder, *theme);
            if (themeFolderOf(m_wanted) == folder) {
                showScreen(m_wanted);
            }
            showUpdate();
        } else {
            const ui::LoadError &error = theme.error();
            qCCritical(lcWindow).noquote() << u"%1:%2: %3"_s.arg(error.file).arg(error.line).arg(error.message);
        }
        // Also without a theme the window opens, so that the program does not go on unseen.
        if (!isVisible()) {
            show();
        }
    });
}

void MainWindow::showScreen(const QString &screenName)
{
    if (m_screen != nullptr && m_screenName == screenName) {
        return;
    }
    const std::shared_ptr<const ui::Theme> &theme = m_themes.value(themeFolderOf(screenName));
    // The new screen is built and laid out before the old one goes, so that the next frame has the new one only.
    auto *screen
        = new ui::Screen(theme, screenName, screenName == u"about" ? aboutModel() : ui::Model(), contentItem());
    if (screenName == u"settings") {
        new SettingsPage(*screen, *m_services.settings, *m_services.passwords);
        new UpdatePage(*screen, *m_services.updates);
    } else if (screenName == u"servers") {
        const auto *page = new ServerListPage(*screen, *m_services.settings, *m_services.passwords,
                                              *m_services.connections, m_serverListAddresses);
        connect(page, &ServerListPage::joined, this, &MainWindow::enter);
    } else if (screenName == u"wardrobe") {
        new WardrobePage(*screen, m_room, *m_services.wardrobe, m_services.media->manager(), *m_services.pictures);
    }
    if (screenName == u"courtroom") {
        new CourtroomPage(*screen, m_courtroom, *m_services.pictures);
    }
    screen->setSize(size());
    screen->ensurePolished();
    // An action can come from the screen that it removes, so it is handled after that screen is done.
    connect(screen, &ui::Screen::actionRequested, this, &MainWindow::runAction, Qt::QueuedConnection);

    if (m_screen != nullptr) {
        m_screen->setVisible(false);
        m_screen->deleteLater();
    }
    m_screen = screen;
    m_screenName = screenName;
    showUpdate();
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
        const QString folder = u":/themes/default"_s;
        if (!m_themes.contains(folder)) {
            if (!m_loadingFolders.contains(folder)) {
                load(folder);
            }
            return;
        }
        if (m_themes.value(folder)->screen(u"update"_s) == nullptr) {
            // A theme without it does without the news.
            return;
        }
        m_overlay = new ui::Screen(m_themes.value(folder), u"update"_s, m_services.updates->model(), contentItem());
        new UpdatePage(*m_overlay, *m_services.updates);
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

void MainWindow::runAction(const QString &text)
{
    const Action action = parseAction(text);
    if (action.name == u"open") {
        open(action.argument);
    } else if (action.name == u"screen" && action.argument == u"back") {
        open(m_room == nullptr ? QString(firstScreen) : m_room->hasEntered() ? u"courtroom"_s : u"wardrobe"_s);
    } else if (action.name == u"leave" && m_room != nullptr) {
        leaveServer();
    } else if (action.name == u"about.open") {
        QDesktopServices::openUrl(QUrl(action.argument));
    }
}

} // namespace ao::app

#include "moc_mainwindow.cpp"
