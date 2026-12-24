#include "app/mainwindow.h"

#include "app/aboutmodel.h"
#include "app/courtroompage.h"
#include "app/handlers.h"
#include "app/serverlistpage.h"
#include "app/settingspage.h"
#include "app/updatepage.h"
#include "app/wardrobepage.h"
#include "ui/condition.h"
#include "ui/screen.h"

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

// The About screen keeps the theme it was made as.
constexpr QLatin1StringView aboutTheme{":/themes/about"};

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

MainWindow::MainWindow(Services services, QList<QUrl> serverListAddresses, const QString &theme)
    : m_services(std::move(services)), m_serverListAddresses(std::move(serverListAddresses)),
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
    m_services.media->useServer(room->assets().base());
    Session *session = m_sessions
                           .emplace_back(std::make_unique<Session>(++m_lastSession, room, *m_services.settings,
                                                                   *m_services.inventory, m_services.media->manager(),
                                                                   m_services.sound))
                           .get();
    connect(session, &Session::changed, this, &MainWindow::showSessions);
    connect(room.get(), &Room::entered, session, [this, session] {
        if (session == m_session) {
            openPlaceOf(session);
        }
    });
    connect(room.get(), &Room::changed, session,
            [this, session] { m_services.media->useServer(session->room()->assets().base()); });
    // Queued, because the room goes with it.
    connect(
        room.get(), &Room::ended, session,
        [this, session](const QString &reason) {
            session->lose(reason);
            if (session == m_session) {
                showLost(*session);
            }
        },
        Qt::QueuedConnection);
    bringToFront(session);
}

void MainWindow::openPlaceOf(const Session *session)
{
    open(session == nullptr ? QString(firstScreen) : session->room()->hasEntered() ? u"courtroom"_s : u"wardrobe"_s);
}

void MainWindow::bringToFront(Session *session)
{
    if (session != m_session) {
        if (m_session != nullptr) {
            m_session->setInFront(false);
        }
        m_session = session;
        if (session != nullptr) {
            session->setInFront(true);
            m_services.presence->enterServer(room()->server().listedName);
        } else {
            m_services.presence->leaveServer();
        }
    }
    openPlaceOf(session);
}

void MainWindow::leave(const Session &session)
{
    const auto place = std::ranges::find(m_sessions, &session, &std::unique_ptr<Session>::get);
    // The Wardrobe screen keeps the room for a moment longer.
    const std::unique_ptr<Session> ended = std::move(*place);
    ended->room()->disconnect(this);
    ended->disconnect(this);
    const auto next = m_sessions.erase(place);
    if (ended.get() == m_session) {
        const auto beside = next != m_sessions.end() || m_sessions.empty() ? next : std::prev(next);
        bringToFront(beside != m_sessions.end() ? beside->get() : nullptr);
    } else {
        showSessions();
    }
}

void MainWindow::showLost(const Session &session)
{
    // Copies, because the session goes.
    const auto [server, reason] = std::pair(session.room()->server(), session.lostReason());
    leave(session);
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
    return {.texts = {{u"servers.any"_s, ui::flag(!m_sessions.empty())}}, .lists = {{u"servers.open"_s, entries}}};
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
    const bool canOpen = kind != nullptr && (!kind->needsRoom || m_session != nullptr);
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
    const QString userStyle = m_services.styleFolder.isEmpty()
        ? QString()
        : QDir(m_services.styleFolder).filePath(QFileInfo(folder).fileName() + u"/user.css"_s);
    if (!userStyle.isEmpty()) {
        m_userStyles[folder] = std::make_unique<UserStyle>(userStyle);
    }
    QtConcurrent::run(ui::loadTheme, folder, userStyle).then(this, [this, folder](const ui::LoadedTheme &theme) {
        m_loadingFolders.remove(folder);
        m_themes.insert(folder, theme.value_or(nullptr));
        if (!theme) {
            const ui::LoadError &error = theme.error();
            qCCritical(lcWindow).noquote() << u"%1:%2: %3"_s.arg(error.file).arg(error.line).arg(error.message);
        } else if (const auto &error = (*theme)->userStyleError) {
            qCWarning(lcWindow).noquote() << u"%1:%2: %3"_s.arg(error->file).arg(error->line).arg(error->message);
        }
        // Either it has the screen, or the next theme is tried.
        open(m_wanted);
        showUpdate();
        followPanels();
        // Also without a theme the window opens, so that the program does not go on unseen.
        if (!isVisible() && m_loadingFolders.isEmpty()) {
            show();
        }
    });
}

void MainWindow::followSizes(ui::Screen &screen, const QString &folder)
{
    const auto known = m_userStyles.find(folder);
    if (known == m_userStyles.end()) {
        return;
    }
    const UserStyle *style = known->second.get();
    connect(&screen, &ui::Screen::variableEdited, style, &UserStyle::setVariable);
    connect(style, &UserStyle::changed, &screen, [&screen, style] { screen.setVariables(style->changes()); });
    screen.setVariables(style->changes());
}

void MainWindow::resetSizes()
{
    for (const auto &[folder, style] : m_userStyles) {
        QSet<QString> names;
        if (const auto theme = m_themes.value(folder)) {
            addSizes(*theme->layout, names);
        }
        for (const QString &name : std::as_const(names)) {
            style->setVariable(name, {});
        }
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
    new UpdatePage(screen, *m_services.updates);
}

void MainWindow::addAbout(ui::Screen &screen) // NOLINT(readability-convert-member-functions-to-static)
{
    screen.setModel(aboutModel());
}

void MainWindow::addWardrobe(ui::Screen &screen)
{
    new WardrobePage(screen, room(), *m_services.wardrobe, m_services.media->manager(), *m_services.pictures);
}

void MainWindow::addCourtroom(ui::Screen &screen)
{
    new CourtroomPage(screen, m_session->courtroom(), m_session->places(), *m_services.pictures);
}

void MainWindow::addActions(ui::Screen &screen)
{
    // Queued, because the screen an action comes from can go with it.
    auto *actions = new Handlers(screen, &screen, Qt::QueuedConnection);
    actions->onAction(u"open"_s, [this](const QString &screenName) { open(screenName); });
    actions->onAction(u"back"_s, [this](const QString &) { openPlaceOf(m_session); });
    actions->onAction(u"leave"_s, [this](const QString &) {
        if (m_session != nullptr) {
            leave(*m_session);
        }
    });
    actions->onAction(u"server"_s, [this](const QString &number) {
        if (Session *session = sessionOf(number); session != nullptr && session->isLost()) {
            showLost(*session);
        } else if (session != nullptr) {
            bringToFront(session);
        }
    });
    actions->onAction(u"server.leave"_s, [this](const QString &number) {
        if (const Session *session = sessionOf(number)) {
            leave(*session);
        }
    });
    actions->onAction(u"sizes.reset"_s, [this](const QString &) { resetSizes(); });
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
    if (m_screen != nullptr && m_screenName == screenName && (!kind.needsRoom || m_shownSession == m_session)) {
        return;
    }
    // The new screen is built and laid out before the old one goes, so that the next frame has the new one only.
    auto *screen = new ui::Screen(m_themes.value(folder), screenName, {}, contentItem());
    (this->*kind.addPages)(*screen);
    addActions(*screen);
    screen->setCommonModel(sessionsModel());
    followSizes(*screen, folder);
    reportUnknownNames(*screen, screenName, folder);
    screen->setSize(size());
    screen->ensurePolished();

    if (m_screen != nullptr) {
        m_screen->setVisible(false);
        m_screen->deleteLater();
    }
    m_screen = screen;
    m_screenName = screenName;
    m_shownSession = m_session;
    showUpdate();
    followPanels();
}

void MainWindow::followPanels()
{
    const QString folder = m_session != nullptr ? folderFor(PanelWindow::screenName) : QString();
    if (folder.isEmpty()) {
        return;
    }
    if (!m_themes.contains(folder)) {
        // Comes back here.
        load(folder);
        return;
    }
    if (m_session->panels() == nullptr) {
        m_session->setPanels(std::make_unique<PanelWindows>(m_themes.value(folder), m_session->courtroom(),
                                                            m_session->places(), *m_services.pictures, *this));
        connect(m_session->panels(), &PanelWindows::opened, this, [this, folder](ui::Screen &screen) {
            reportUnknownNames(screen, PanelWindow::screenName, folder);
            followSizes(screen, folder);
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
