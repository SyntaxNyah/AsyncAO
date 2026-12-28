// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "update/version2.h"

#include "update/install.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QLoggingCategory>
#include <QSettings>

#include <algorithm>
#include <array>

namespace ao::update {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcVersion2, "ao.update.version2", QtInfoMsg)

constexpr QLatin1StringView settingsFile{"config/asset_preferences.json"};
constexpr QLatin1StringView macLibraryFolderName{"lib"};

constexpr std::array playersFiles{
    "config",           "themes", "logs", "recordings", "screenshots", "jukebox-playlists.json", "asyncao-crash.log",
    "asyncao-debug.log"};
// With the time in their names.
constexpr std::array playersExports{"asyncao-settings-*.json", "asyncao-debug-*.txt"};
// Kept with the downloads when the folder of the program was read-only.
constexpr std::array cachedLogs{"asyncao-crash.log", "asyncao-debug.log"};
// Not the whole folder: Qt keeps a cache for this program there too.
constexpr std::array downloads{"assets", "thumbs", "notification.ico"};

// Those of every release for Windows from v1.0.0 to v2.3.0.
constexpr std::array libraries{
    "libaom.dll",         "libavif-16.dll",      "libbrotlicommon.dll", "libbrotlidec.dll",  "libbz2-1.dll",
    "libdav1d-7.dll",     "libffi-8.dll",        "libFLAC.dll",         "libfreetype-6.dll", "libgcc_s_seh-1.dll",
    "libglib-2.0-0.dll",  "libgraphite2.dll",    "libharfbuzz-0.dll",   "libiconv-2.dll",    "libintl-8.dll",
    "libjpeg-8.dll",      "libLLVM-23.dll",      "libmpg123-0.dll",     "libogg-0.dll",      "libopus-0.dll",
    "libopusfile-0.dll",  "libpcre2-8-0.dll",    "libpng16-16.dll",     "librav1e.dll",      "libsharpyuv-0.dll",
    "libSPIRV-Tools.dll", "libstdc++-6.dll",     "libSvtAv1Enc-4.dll",  "libsystre-0.dll",   "libtre-5.dll",
    "libvorbis-0.dll",    "libvorbisfile-3.dll", "libwavpack-1.dll",    "libwebp-7.dll",     "libwebpdemux-2.dll",
    "libwebpmux-3.dll",   "libwinpthread-1.dll", "libxml2-16.dll",      "libxmp.dll",        "libyuv.dll",
    "libzstd.dll",        "lvp_icd.x86_64.json", "vulkan-1.dll",        "vulkan_lvp.dll",    "zlib1.dll"};
// These show that AsyncAO 2 was here, so they go last.
constexpr std::array marks{"SDL2.dll", "SDL2_mixer.dll", "SDL2_mixer_ext.dll", "SDL2_ttf.dll",
                           "SDL3.dll", "SDL3_mixer.dll", "SDL3_ttf.dll"};

QStringList macLibraries(const QDir &folder)
{
    QStringList paths;
    const QStringList names = QDir(folder.filePath(macLibraryFolderName)).entryList({u"*.dylib"_s}, QDir::Files);
    for (const QString &name : names) {
        paths.append(macLibraryFolderName + u'/' + name);
    }
    // As with the marks on Windows.
    std::ranges::stable_partition(paths, [](const QString &path) { return !path.contains(u"libSDL"_s); });
    return paths;
}

bool wasHere(const QDir &folder)
{
    const QStringList mac = macLibraries(folder);
    return std::ranges::any_of(marks, [&folder](const char *name) { return folder.exists(QLatin1StringView(name)); })
        || std::ranges::any_of(mac, [](const QString &path) { return path.contains(u"libSDL"_s); })
        || folder.exists(settingsFile);
}

// AO2-Client in the same folder, for example, uses libraries with the same names.
bool isShared(const QDir &folder)
{
    const QStringList programs = folder.entryList({u"*.exe"_s}, QDir::Files);
    return std::ranges::any_of(programs,
                               [](const QString &name) { return !name.startsWith(u"asyncao", Qt::CaseInsensitive); });
}

bool isLink(const QFileInfo &file)
{
    return file.isSymbolicLink() || file.isJunction();
}

// Nothing there counts as saved.
bool save(const QString &path, const QDir &saved, const QString &name)
{
    const QFileInfo file(path);
    if (!file.exists() && !file.isSymbolicLink()) {
        return true;
    }
    QString target = saved.filePath(name);
    for (int number = 2; QFileInfo::exists(target); ++number) {
        target = saved.filePath(u"%1 (%2)"_s.arg(name).arg(number));
    }
    if (!QDir().mkpath(saved.path()) || !QDir().rename(path, target)) {
        qCWarning(lcVersion2).noquote() << path << "of AsyncAO 2 could not be moved and stays";
        return false;
    }
    qCInfo(lcVersion2).noquote() << path << "of AsyncAO 2 is now" << target;
    return true;
}

bool removeFile(const QString &path)
{
    return !QFile::exists(path) || QFile::remove(path);
}

void removeDownloads(const QString &cache)
{
    const QDir folder(cache);
    for (const char *name : downloads) {
        const QFileInfo file(folder.filePath(QLatin1StringView(name)));
        if (file.isDir() && !isLink(file)) {
            QDir(file.filePath()).removeRecursively();
        } else {
            (void)removeFile(file.filePath());
        }
    }
    // Only when it is empty.
    (void)QDir().rmdir(cache);
}

bool removeLibraries(const QDir &folder, const QString &program)
{
    if (!removeFile(folder.filePath(program + oldSuffix))) {
        return false;
    }
    const auto remove = [&folder](const QString &name) {
        return removeFile(folder.filePath(name + oldSuffix)) && removeFile(folder.filePath(name));
    };
    QStringList names;
    for (const char *name : libraries) {
        names.append(QLatin1StringView(name));
    }
    for (const char *name : marks) {
        names.append(QLatin1StringView(name));
    }
    if (const QStringList mac = macLibraries(folder); !mac.isEmpty()) {
        names.append(u"INSTALL.txt"_s);
        names += mac;
    }
    // Stops at the first one in use, so that the marks still say that there is something to do.
    const bool areGone = std::ranges::all_of(names, remove);
    (void)folder.rmdir(macLibraryFolderName);
    return areGone;
}

} // namespace

void removeVersion2(const Version2Remains &remains)
{
    const QDir folder(remains.folder);
    if (remains.folder.isEmpty() || !wasHere(folder)) {
        return;
    }

    const QDir saved(folder.filePath(version2SavedFolderName));
    bool isSaved = true;
    for (const char *name : playersFiles) {
        isSaved = save(folder.filePath(QLatin1StringView(name)), saved, QLatin1StringView(name)) && isSaved;
    }
    for (const char *pattern : playersExports) {
        const QStringList names = folder.entryList({QLatin1StringView(pattern)}, QDir::Files);
        for (const QString &name : names) {
            isSaved = save(folder.filePath(name), saved, name) && isSaved;
        }
    }
    if (!remains.settings.isEmpty()) {
        // It cannot be moved to another disk, and is as safe where it is.
        (void)save(remains.settings, saved, u"settings"_s);
    }
    if (!remains.cache.isEmpty()) {
        for (const char *name : cachedLogs) {
            (void)save(QDir(remains.cache).filePath(QLatin1StringView(name)), saved, QLatin1StringView(name));
        }
        removeDownloads(remains.cache);
    }
#ifdef Q_OS_WIN
    if (!remains.registryKey.isEmpty()) {
        QSettings(remains.registryParent, QSettings::NativeFormat).remove(remains.registryKey);
    }
#endif
    if (isShared(folder)) {
        qCWarning(lcVersion2).noquote() << "the libraries of AsyncAO 2 stay in" << folder.path()
                                        << "because another program is there too";
        return;
    }
    // The libraries show a later start that something is left to do.
    if (isSaved && removeLibraries(folder, remains.program)) {
        qCInfo(lcVersion2) << "AsyncAO 2 is removed";
    }
}

} // namespace ao::update
