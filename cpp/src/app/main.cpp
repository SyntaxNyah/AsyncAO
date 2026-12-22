#include "app/buildconfig.h"
#include "app/logfile.h"
#include "app/loghandler.h"

#include <QCommandLineOption>
#include <QCommandLineParser>
#include <QCoreApplication>
#include <QDir>
#include <QElapsedTimer>
#include <QGuiApplication>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QStandardPaths>
#include <QString>

#include <cstdlib>
#include <print>

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcApp, "ao.app", QtInfoMsg)

constexpr int defaultWindowWidth = 1280;
constexpr int defaultWindowHeight = 720;

// Separate from the Go client's "config" and "AsyncAO" folders until the port replaces it.
constexpr QLatin1StringView portableFolderName {"config-qt"};
constexpr QLatin1StringView systemFolderName {"AsyncAO-Qt"};

constexpr QLatin1StringView logFileName {"asyncao.log"};
constexpr QLatin1StringView previousLogFileName {"asyncao.previous.log"};

} // namespace

int main(int argc, char **argv)
{
    QElapsedTimer sinceStart;
    sinceStart.start();

    QGuiApplication app(argc, argv);
    QGuiApplication::setApplicationName(u"AsyncAO"_s);
    QGuiApplication::setApplicationVersion(ao::app::build::version);

    QCommandLineParser parser;
    parser.setApplicationDescription(u"Attorney Online 2 client"_s);
    parser.addHelpOption();
    parser.addVersionOption();
    const QCommandLineOption exitAfterFirstFrame(u"exit-after-first-frame"_s,
                                                 u"Print the time to the first frame on screen, then quit."_s);
    parser.addOption(exitAfterFirstFrame);
    parser.process(app);

    const QString dataFolder = ao::app::build::portable
        ? QDir(QCoreApplication::applicationDirPath()).filePath(portableFolderName)
        : QDir(QStandardPaths::writableLocation(QStandardPaths::GenericDataLocation)).filePath(systemFolderName);
    if (!QDir().mkpath(dataFolder)) {
        qCCritical(lcApp) << "the data folder" << dataFolder << "cannot be created";
        return EXIT_FAILURE;
    }
    const QDir folder(dataFolder);
    ao::app::LogFile logFile(folder.filePath(logFileName), folder.filePath(previousLogFileName));
    const ao::app::LogHandler logHandler(logFile);
    qCInfo(lcApp).noquote() << QGuiApplication::applicationName() << QGuiApplication::applicationVersion()
                            << "data folder" << dataFolder;

    QQuickWindow window;
    window.setTitle(QGuiApplication::applicationName());
    window.resize(defaultWindowWidth, defaultWindowHeight);

    if (parser.isSet(exitAfterFirstFrame)) {
        // frameSwapped is emitted on the render thread; the app context queues the handler to the GUI thread.
        QObject::connect(
            &window, &QQuickWindow::frameSwapped, &app,
            [&sinceStart] {
                std::println("first frame after {} ms", sinceStart.elapsed());
                QCoreApplication::quit();
            },
            Qt::SingleShotConnection);
    }

    window.show();
    return QGuiApplication::exec();
}
