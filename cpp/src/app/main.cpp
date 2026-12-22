#include <QCommandLineParser>
#include <QElapsedTimer>
#include <QGuiApplication>
#include <QQuickWindow>
#include <print>

namespace {

constexpr int defaultWindowWidth = 1280;
constexpr int defaultWindowHeight = 720;

} // namespace

int main(int argc, char **argv)
{
    QElapsedTimer sinceStart;
    sinceStart.start();

    QGuiApplication app(argc, argv);
    QGuiApplication::setApplicationName(QStringLiteral("AsyncAO"));
    QGuiApplication::setApplicationVersion(QStringLiteral(ASYNCAO_VERSION));

    QCommandLineParser parser;
    parser.setApplicationDescription(QStringLiteral("Attorney Online 2 client"));
    parser.addHelpOption();
    parser.addVersionOption();
    const QCommandLineOption exitAfterFirstFrame(
        QStringLiteral("exit-after-first-frame"),
        QStringLiteral("Print the time to the first frame on screen, then quit."));
    parser.addOption(exitAfterFirstFrame);
    parser.process(app);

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
