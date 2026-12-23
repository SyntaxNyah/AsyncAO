#include "app/mainwindow.h"

#include "app/aboutmodel.h"
#include "app/action.h"
#include "app/serverlistpage.h"
#include "app/settingspage.h"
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
    return name == u"servers" || name == u"settings" || name == u"about";
}

} // namespace

MainWindow::MainWindow(config::Settings &settings, passwords::PasswordStore &passwords, Connections &connections,
                       Presence &presence, QList<QUrl> serverListAddresses)
    : m_settings(settings), m_passwords(passwords), m_connections(connections), m_presence(presence),
      m_serverListAddresses(std::move(serverListAddresses))
{
    setTitle(QGuiApplication::applicationName());
    resize(defaultWidth, defaultHeight);
}

void MainWindow::open(const QString &screenName)
{
    if (!isScreen(screenName)) {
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
        new SettingsPage(*screen, m_settings, m_passwords);
    } else if (screenName == u"servers") {
        new ServerListPage(*screen, m_settings, m_passwords, m_connections, m_presence, m_serverListAddresses);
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
}

void MainWindow::resizeEvent(QResizeEvent *event)
{
    QQuickWindow::resizeEvent(event);
    if (m_screen != nullptr) {
        m_screen->setSize(size());
    }
}

void MainWindow::runAction(const QString &text)
{
    const Action action = parseAction(text);
    if (action.name == u"open") {
        open(action.argument);
    } else if (action.name == u"screen" && action.argument == u"back") {
        open(QString(firstScreen));
    } else if (action.name == u"about.open") {
        QDesktopServices::openUrl(QUrl(action.argument));
    }
}

} // namespace ao::app

#include "moc_mainwindow.cpp"
