#include "platform/datafolder.h"
#include "platform/logfile.h"
#include "platform/loghandler.h"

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

constexpr QLatin1StringView logFileName {"asyncao.log"};
constexpr QLatin1StringView previousLogFileName {"asyncao.previous.log"};

} // namespace

int main(int argc, char **argv)
{
    QElapsedTimer sinceStart;
    sinceStart.start();

    QGuiApplication app(argc, argv);
    QGuiApplication::setApplicationName(u"AsyncAO"_s);
    QGuiApplication::setApplicationVersion(QStringLiteral(ASYNCAO_VERSION));

    QCommandLineParser parser;
    parser.setApplicationDescription(u"Attorney Online 2 client"_s);
    parser.addHelpOption();
    parser.addVersionOption();
    const QCommandLineOption exitAfterFirstFrame(u"exit-after-first-frame"_s,
                                                 u"Print the time to the first frame on screen, then quit."_s);
    parser.addOption(exitAfterFirstFrame);
    parser.process(app);

    const auto dataFolder = ao::platform::resolveDataFolder(
        QCoreApplication::applicationDirPath(), QStandardPaths::writableLocation(QStandardPaths::GenericDataLocation));
    if (!dataFolder) {
        qCCritical(lcApp).noquote() << dataFolder.error();
        return EXIT_FAILURE;
    }
    const QDir folder(dataFolder->path);
    ao::platform::LogFile logFile(folder.filePath(logFileName), folder.filePath(previousLogFileName));
    const ao::platform::LogHandler logHandler(logFile);
    qCInfo(lcApp).noquote() << QGuiApplication::applicationName() << QGuiApplication::applicationVersion()
                            << "data folder" << dataFolder->path << (dataFolder->portable ? "(portable)" : "");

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
