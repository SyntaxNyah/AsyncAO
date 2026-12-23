#include "app/mainwindow.h"

#include "app/aboutmodel.h"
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

} // namespace

MainWindow::MainWindow(config::Settings &settings) : m_settings(settings)
{
    setTitle(QGuiApplication::applicationName());
    resize(defaultWidth, defaultHeight);
    connect(&m_loading, &QFutureWatcherBase::finished, this, &MainWindow::showLoadedTheme);
}

void MainWindow::open(const QString &themeFolder, const QString &screenName)
{
    m_screenName = screenName;
    m_loading.setFuture(QtConcurrent::run(ui::loadTheme, themeFolder));
}

void MainWindow::showLoadedTheme()
{
    const ui::LoadedTheme theme = m_loading.result();
    if (theme) {
        ui::Model model = settingsModel(m_settings);
        const ui::Model about = aboutModel();
        model.texts.insert(about.texts);
        model.lists.insert(about.lists);
        auto *screen = new ui::Screen(*theme, m_screenName, model, contentItem());
        connectToSettings(*screen, m_settings);
        screen->setSize(size());
        connect(screen, &ui::Screen::actionRequested, this, &MainWindow::runAction);
        m_screen = screen;
    } else {
        const ui::LoadError &error = theme.error();
        qCCritical(lcWindow).noquote() << u"%1:%2: %3"_s.arg(error.file).arg(error.line).arg(error.message);
    }
    show();
}

void MainWindow::resizeEvent(QResizeEvent *event)
{
    QQuickWindow::resizeEvent(event);
    if (m_screen != nullptr) {
        m_screen->setSize(size());
    }
}

void MainWindow::runAction(const QString &action)
{
    constexpr QStringView openLink = u"about.open(";
    if (action.startsWith(openLink)) {
        QDesktopServices::openUrl(QUrl(action.sliced(openLink.size()).chopped(1)));
    }
}

} // namespace ao::app

#include "moc_mainwindow.cpp"
