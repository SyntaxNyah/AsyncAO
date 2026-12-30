// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "update/version2.h"

#include "update/install.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QLoggingCategory>

#include <algorithm>
#include <array>

namespace ao::update {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcVersion2, "ao.update.version2", QtInfoMsg)

constexpr QLatin1StringView settingsFile{"config/asset_preferences.json"};
constexpr QLatin1StringView macLibraryFolderName{"lib"};

// The player's files, and the program's own logs.
constexpr std::array files{
    "config",           "themes", "logs", "recordings", "screenshots", "jukebox-playlists.json", "asyncao-crash.log",
    "asyncao-debug.log"};
// With the time in their names.
constexpr std::array exports{"asyncao-settings-*.json", "asyncao-debug-*.txt"};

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

// Nothing there counts as moved. Nothing is overwritten.
bool moveTo(const QDir &kept, const QDir &folder, const QString &name)
{
    const QString path = folder.filePath(name);
    if (const QFileInfo file(path); !file.exists() && !file.isSymbolicLink()) {
        return true;
    }
    QString target = kept.filePath(name);
    for (int number = 2; QFileInfo::exists(target); ++number) {
        target = kept.filePath(u"%1 (%2)"_s.arg(name).arg(number));
    }
    if (!QDir().mkpath(QFileInfo(target).path()) || !QDir().rename(path, target)) {
        qCWarning(lcVersion2).noquote() << path << "of AsyncAO 2 could not be moved and stays";
        return false;
    }
    qCInfo(lcVersion2).noquote() << path << "of AsyncAO 2 is now" << target;
    return true;
}

// The update has renamed it. One that is there already is the right one.
bool moveProgram(const QString &old, const QString &target)
{
    if (!QFile::exists(old) || QFile::exists(target)) {
        return true;
    }
    if (!QDir().mkpath(QFileInfo(target).path()) || !QFile::rename(old, target)) {
        qCWarning(lcVersion2).noquote() << old << "of AsyncAO 2 could not be moved and stays";
        return false;
    }
    qCInfo(lcVersion2).noquote() << "AsyncAO 2 is now" << target;
    return true;
}

QStringList namesIn(const QDir &folder)
{
    QStringList names;
    for (const char *name : files) {
        names.append(QLatin1StringView(name));
    }
    for (const char *pattern : exports) {
        names += folder.entryList({QLatin1StringView(pattern)}, QDir::Files);
    }
    for (const char *name : libraries) {
        names.append(QLatin1StringView(name));
    }
    const QStringList mac = macLibraries(folder);
    if (!mac.isEmpty()) {
        names.append(u"INSTALL.txt"_s);
    }
    for (const char *name : marks) {
        names.append(QLatin1StringView(name));
    }
    return names + mac;
}

} // namespace

void keepVersion2(const Version2Remains &remains)
{
    const QDir folder(remains.folder);
    if (remains.folder.isEmpty() || !wasHere(folder)) {
        return;
    }

    const QString oldProgram = folder.filePath(remains.program + oldSuffix);
    if (isShared(folder)) {
        // Which files are whose cannot be told, so AsyncAO 2 stays among them.
        const QString suffix = QFileInfo(remains.program).suffix();
        const QString name = version2FolderName + (suffix.isEmpty() ? QString() : u'.' + suffix);
        (void)moveProgram(oldProgram, folder.filePath(name));
        return;
    }

    const QDir kept(folder.filePath(version2FolderName));
    if (!moveProgram(oldProgram, kept.filePath(remains.program))) {
        return;
    }
    // Stops at the first one in use, so that the marks still say that there is something to do.
    const QStringList names = namesIn(folder);
    const bool isMoved = std::ranges::all_of(names, [&](const QString &name) { return moveTo(kept, folder, name); });
    (void)folder.rmdir(macLibraryFolderName);
    if (isMoved) {
        qCInfo(lcVersion2).noquote() << "AsyncAO 2 is complete in" << kept.path();
    }
}

} // namespace ao::update
