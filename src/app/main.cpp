// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/buildconfig.h"
#include "app/chatlogs.h"
#include "app/connections.h"
#include "app/desktopnotifier.h"
#include "app/fonts.h"
#include "app/links.h"
#include "app/logfile.h"
#include "app/loghandler.h"
#include "app/mainwindow.h"
#include "app/media.h"
#include "app/notifications.h"
#include "app/pictures.h"
#include "app/presence.h"
#include "app/themes.h"
#include "app/updates.h"
#include "audio/audioplayer.h"
#include "config/settings.h"
#include "network/serverlist.h"
#include "passwords/passwordstore.h"
#include "presence/discordconnection.h"
#include "update/updater.h"
#include "wardrobe/wardrobe.h"

#include <QCommandLineOption>
#include <QCommandLineParser>
#include <QCoreApplication>
#include <QDesktopServices>
#include <QDir>
#include <QElapsedTimer>
#include <QFileInfo>
#include <QGuiApplication>
#include <QLoggingCategory>
#include <QProcess>
#include <QStandardPaths>
#include <QString>
#include <QSysInfo>

#include <cstdlib>
#include <expected>
#include <print>

#ifdef Q_OS_WIN
#include <qt_windows.h>

#include <string>
#endif

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcApp, "ao.app", QtInfoMsg)

// Not "config" and "AsyncAO": those belong to AsyncAO 2, whose settings have another format.
constexpr QLatin1StringView portableFolderName{"config-qt"};
constexpr QLatin1StringView systemFolderName{"AsyncAO-Qt"};
constexpr QLatin1StringView version2FolderName{"AsyncAO"};

constexpr QLatin1StringView settingsFileName{"settings.json"};
constexpr QLatin1StringView wardrobeFileName{"wardrobe.json"};
// As in AO2-Client, so that its files can be copied here.
constexpr QLatin1StringView inventoryFolderName{"inventories"};
constexpr QLatin1StringView chatLogsFolderName{"logs"};
constexpr QLatin1StringView themesFolderName{"themes"};
constexpr QLatin1StringView cacheFolderName{"cache"};
// Next to the program, each folder in it a package of characters, sounds and more.
constexpr QLatin1StringView packagesFolderName{"packages"};
// Next to the program as well, for fonts that chatboxes ask for.
constexpr QLatin1StringView fontsFolderName{"fonts"};
constexpr QLatin1StringView logFileName{"asyncao.log"};
constexpr QLatin1StringView previousLogFileName{"asyncao.previous.log"};

struct Options
{
    bool exitAfterFirstFrame = false;
    QString screen;
    QString theme;
};

Options readCommandLine(const QCoreApplication &app)
{
    QCommandLineParser parser;
    parser.setApplicationDescription(u"Attorney Online 2 client"_s);
    parser.addHelpOption();
    parser.addVersionOption();

    const QCommandLineOption exitAfterFirstFrame(u"exit-after-first-frame"_s,
                                                 u"Print the time to the first frame on screen, then quit."_s);
    parser.addOption(exitAfterFirstFrame);

    const QCommandLineOption screen(u"screen"_s, u"Open this screen: servers, settings or about."_s, u"name"_s,
                                    QString(ao::app::MainWindow::firstScreen));
    parser.addOption(screen);

    const QCommandLineOption theme(u"theme"_s, u"Start with this theme: default, square, starter or a folder."_s,
                                   u"theme"_s);
    parser.addOption(theme);

    parser.process(app);

    Options options;
    options.exitAfterFirstFrame = parser.isSet(exitAfterFirstFrame);
    options.screen = parser.value(screen);
    options.theme = parser.value(theme);
    return options;
}

QString dataFolderPath()
{
    if (ao::app::build::portable) {
        const QDir programFolder(QCoreApplication::applicationDirPath());
        return programFolder.filePath(portableFolderName);
    }

    const QDir systemDataFolder(QStandardPaths::writableLocation(QStandardPaths::GenericDataLocation));
    return systemDataFolder.filePath(systemFolderName);
}

// Next to an AppImage there is nothing of AsyncAO 2, whose updater cannot replace one.
ao::update::Version2Remains version2Remains()
{
#if defined(Q_OS_WIN)
    const QFileInfo program(QCoreApplication::applicationFilePath());
    const auto inFolderOf = [](const char *variable) {
        const QString folder = qEnvironmentVariable(variable);
        return folder.isEmpty() ? QString() : QDir(folder).filePath(version2FolderName);
    };
    return {.folder = program.absolutePath(),
            .program = program.fileName(),
            .settings = inFolderOf("APPDATA"),
            .cache = inFolderOf("LOCALAPPDATA"),
            .registryParent = uR"(HKEY_CURRENT_USER\Software\Classes\AppUserModelId)"_s,
            .registryKey = u"io.github.SyntaxNyah.AsyncAO"_s};
#elif defined(Q_OS_MACOS)
    // Next to the app is the file that starts it, with the name of AsyncAO 2's program.
    const QDir programFolder(QCoreApplication::applicationDirPath());
    const QDir systemDataFolder(QStandardPaths::writableLocation(QStandardPaths::GenericDataLocation));
    const QDir systemCacheFolder(QStandardPaths::writableLocation(QStandardPaths::GenericCacheLocation));
    return {.folder = QDir::cleanPath(programFolder.filePath(u"../../.."_s)),
            .program = u"asyncao-macos-arm64"_s,
            .settings = systemDataFolder.filePath(version2FolderName),
            .cache = systemCacheFolder.filePath(version2FolderName),
            .registryParent = {},
            .registryKey = {}};
#else
    return {};
#endif
}

// Before Qt looks for its plugins, which are among these files.
std::expected<void, QString> unpackFolders()
{
#ifdef Q_OS_WIN
    // Qt knows this path only once there is an application.
    constexpr DWORD longestPath = 32'768;
    std::wstring path(longestPath, L'\0');
    path.resize(GetModuleFileNameW(nullptr, path.data(), longestPath));
    if (const auto installation
        = ao::update::installationFor(u"winnt", QString::fromStdWString(path), {}, portableFolderName)) {
        return ao::update::unpackFolders(*installation);
    }
#endif
    return {};
}

ao::update::UpdaterOptions updaterOptions()
{
    const QString system = QSysInfo::kernelType();
    return {.releases = ao::update::releasesAddress(),
            .current = ao::update::parseVersion(QString(ao::app::build::releaseVersion)),
            .assetName = ao::update::assetNameFor(system, QSysInfo::buildCpuArchitecture()),
            .installation = ao::update::installationFor(system, QCoreApplication::applicationFilePath(),
                                                        qEnvironmentVariable("APPIMAGE"), portableFolderName),
            .version2 = version2Remains()};
}

void quitAfterFirstFrame(QQuickWindow &window, const QElapsedTimer &sinceStart)
{
    // The application as receiver runs the lambda on the GUI thread, not on the render thread that emits the signal.
    const auto printTimeAndQuit = [&sinceStart] {
        std::println("first frame after {} ms", sinceStart.elapsed());
        QCoreApplication::quit();
    };
    QObject::connect(&window, &QQuickWindow::frameSwapped, QCoreApplication::instance(), printTimeAndQuit,
                     Qt::SingleShotConnection);
}

// Runs the program. An installed update names the program to start once this one is gone.
int run(int argc, char **argv, QString &restartProgram)
{
    QElapsedTimer sinceStart;
    sinceStart.start();

    const auto unpacked = unpackFolders();
    const QGuiApplication app(argc, argv);
    QGuiApplication::setApplicationName(u"AsyncAO"_s);
    QGuiApplication::setApplicationVersion(ao::app::build::version);

    const Options options = readCommandLine(app);

    const QString dataFolder = dataFolderPath();
    if (!QDir().mkpath(dataFolder)) {
        qCCritical(lcApp) << "the data folder" << dataFolder << "cannot be created";
        return EXIT_FAILURE;
    }

    const QDir folder(dataFolder);
    ao::app::LogFile logFile(folder.filePath(logFileName), folder.filePath(previousLogFileName));
    const ao::app::LogHandler logHandler(logFile);
    qCInfo(lcApp).noquote() << QGuiApplication::applicationName() << QGuiApplication::applicationVersion()
                            << "data folder" << dataFolder;
    if (!unpacked) {
        qCWarning(lcApp).noquote() << "files of the program could not be unpacked:" << unpacked.error();
    }

    ao::config::Settings settings(folder.filePath(settingsFileName));

    ao::passwords::PasswordStore passwords;
    // Before the window, which holds the connections' players until it is gone.
    ao::app::Connections connections;
    ao::app::Presence presence(settings, ao::presence::discordAddresses());
    // Not the id of AsyncAO 2, which has a name of its own.
    ao::app::DesktopNotifier notifier(u"io.github.SyntaxNyah.AsyncAO.Qt"_s, QGuiApplication::applicationName());
    ao::app::Notifications notifications(
        settings, [&notifier](const QString &title, const QString &text) { notifier.show(title, text); });
    ao::app::Updates updates(settings, passwords, updaterOptions(), ao::app::build::version, ao::app::openWebPage);
    // Quits as usual, so that everything is saved.
    QObject::connect(&updates, &ao::app::Updates::restartRequested, &app, &QCoreApplication::quit,
                     Qt::QueuedConnection);
    // An installed program cannot have files of the player next to it.
    const QDir playersFolder(ao::app::build::portable ? QCoreApplication::applicationDirPath() : dataFolder);
    const QString packagesFolder = playersFolder.filePath(packagesFolderName);
    const ao::app::Fonts fonts(settings, playersFolder.filePath(fontsFolderName), packagesFolder);
    ao::app::Media media(settings, passwords, {.cacheFolder = folder.filePath(cacheFolderName)}, packagesFolder);
    ao::app::Pictures pictures(media.manager());
    ao::wardrobe::Wardrobe wardrobe(folder.filePath(wardrobeFileName));
    ao::app::Inventory inventory(folder.filePath(inventoryFolderName));
    ao::app::ChatLogs chatLogs(folder.filePath(chatLogsFolderName));
    ao::app::Themes themes(settings, folder.filePath(themesFolderName), options.theme);
    QObject::connect(&themes, &ao::app::Themes::folderWanted, &app,
                     [](const QString &path) { QDesktopServices::openUrl(QUrl::fromLocalFile(path)); });
    ao::app::MainWindow window({.settings = &settings,
                                .passwords = &passwords,
                                .connections = &connections,
                                .presence = &presence,
                                .notifications = &notifications,
                                .updates = &updates,
                                .media = &media,
                                .pictures = &pictures,
                                .wardrobe = &wardrobe,
                                .inventory = &inventory,
                                .chatLogs = &chatLogs,
                                .themes = &themes},
                               ao::network::defaultServerListAddresses());
    if (options.exitAfterFirstFrame) {
        quitAfterFirstFrame(window, sinceStart);
    }

    window.open(options.screen);
    if (!options.exitAfterFirstFrame) {
        updates.start();
    }
    const int result = QGuiApplication::exec();
    restartProgram = updates.restartProgram();
    return result;
}

} // namespace

int main(int argc, char **argv)
{
    QString restartProgram;
    const int result = run(argc, argv, restartProgram);
    if (!restartProgram.isEmpty() && !QProcess::startDetached(restartProgram, {})) {
        qCWarning(lcApp).noquote() << "the new version could not be started:" << restartProgram;
    }
    return result;
}
