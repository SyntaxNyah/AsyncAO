// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "update/install.h"

#include "archive/ziparchive.h"
#include "values/savefile.h"

#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QLockFile>
#include <QLoggingCategory>
#include <QSet>
#include <QTemporaryFile>

#include <algorithm>
#include <array>
#include <ranges>

namespace ao::update {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcInstall, "ao.update.install", QtInfoMsg)

constexpr qsizetype longestPath = 1024;
constexpr qsizetype longestName = 255;
constexpr qsizetype mostEntries = 10'000;
constexpr qint64 mostUnpackedBytes = qint64{1024} * 1024 * 1024;
constexpr QFileDevice::Permissions executableBits{QFileDevice::ExeOwner | QFileDevice::ExeUser | QFileDevice::ExeGroup
                                                  | QFileDevice::ExeOther};

QString installText(const char *text)
{
    return QCoreApplication::translate("Updater", text);
}

// Names that Windows takes for a device, whatever stands after a dot.
bool isDeviceName(QStringView name)
{
    static constexpr std::array devices{u"con", u"prn", u"aux", u"nul"};
    const QStringView stem = name.first(name.indexOf(u'.') < 0 ? name.size() : name.indexOf(u'.')).trimmed();
    if (std::ranges::any_of(devices, [stem](const char16_t *device) {
            return stem.compare(QStringView(device), Qt::CaseInsensitive) == 0;
        })) {
        return true;
    }
    const bool isPort = stem.startsWith(u"com", Qt::CaseInsensitive) || stem.startsWith(u"lpt", Qt::CaseInsensitive);
    constexpr qsizetype portNameSize = 4;
    return isPort && stem.size() == portNameSize && stem.back().isDigit();
}

bool isSafeName(QStringView name, const QString &dataFolderName)
{
    // Windows drops a dot or space at the end and has short names with ~, so either could name another file.
    if (name.isEmpty() || name.size() > longestName || name.endsWith(u'.') || name.endsWith(u' ')) {
        return false;
    }
    const bool hasBadLetter = std::ranges::any_of(
        name, [](QChar c) { return c.category() == QChar::Other_Control || QStringView(u"\\:*?\"<>|~").contains(c); });
    if (hasBadLetter || isDeviceName(name) || name.endsWith(oldSuffix, Qt::CaseInsensitive)) {
        return false;
    }
    const auto isNamed = [name](auto other) { return name.compare(other, Qt::CaseInsensitive) == 0; };
    return !isNamed(QStringView(dataFolderName)) && !isNamed(stagingFolderName) && !isNamed(lockFileName)
        && !isNamed(replacedListName);
}

// A link among the folders would lead the files elsewhere.
bool passesThroughLink(const QDir &folder, const QString &path)
{
    QString parent = path;
    while (parent.contains(u'/')) {
        parent.truncate(parent.lastIndexOf(u'/'));
        const QFileInfo info(folder.filePath(parent));
        if (info.isSymbolicLink() || info.isJunction()) {
            return true;
        }
    }
    return false;
}

QStringList readReplaced(const QString &file)
{
    QFile list(file);
    if (!list.open(QIODevice::ReadOnly)) {
        return {};
    }
    constexpr qint64 mostBytes = qint64{1024} * 1024;
    return QString::fromUtf8(list.read(mostBytes)).split(u'\n', Qt::SkipEmptyParts);
}

bool writeReplaced(const QString &file, const QStringList &paths)
{
    if (paths.isEmpty()) {
        return !QFile::exists(file) || QFile::remove(file);
    }
    return values::saveFile(file, paths.join(u'\n').toUtf8() + '\n').has_value();
}

// One file of a swap, as far as it got.
struct Step
{
    QString path;
    bool hadOld = false;
    bool isPlaced = false;
};

// Makes the folders that a path needs and notes the new ones.
bool makeParents(const QDir &folder, const QString &path, QStringList &made)
{
    for (qsizetype slash = path.indexOf(u'/'); slash >= 0; slash = path.indexOf(u'/', slash + 1)) {
        const QString parent = path.first(slash);
        if (QFileInfo(folder.filePath(parent)).isDir()) {
            continue;
        }
        if (!folder.mkdir(parent)) {
            return false;
        }
        made.append(parent);
    }
    return true;
}

bool swapOne(const QDir &staged, const QDir &target, Step &step, QStringList &made)
{
    const QString current = target.filePath(step.path);
    const QString old = current + oldSuffix;
    const QString fresh = staged.filePath(step.path);
    if (!makeParents(target, step.path, made)) {
        return false;
    }
    if (const QFileInfo info(current); info.exists() || info.isSymbolicLink()) {
        if (info.isDir() || (QFile::exists(old) && !QFile::remove(old))) {
            return false;
        }
        const QFileDevice::Permissions before = QFile::permissions(current);
        if ((before & executableBits) != 0) {
            QFile::setPermissions(fresh, QFile::permissions(fresh) | (before & executableBits));
        }
        if (!QFile::rename(current, old)) {
            return false;
        }
        step.hadOld = true;
    }
    step.isPlaced = QFile::rename(fresh, current);
    return step.isPlaced;
}

bool undo(const QDir &staged, const QDir &target, const QList<Step> &steps, const QStringList &made)
{
    bool isComplete = true;
    for (const Step &step : std::views::reverse(steps)) {
        const QString current = target.filePath(step.path);
        if (step.isPlaced) {
            isComplete = QFile::rename(current, staged.filePath(step.path)) && isComplete;
        }
        if (step.hadOld) {
            isComplete = QFile::rename(current + oldSuffix, current) && isComplete;
        }
    }
    for (const QString &folder : std::views::reverse(made)) {
        target.rmdir(folder);
    }
    return isComplete;
}

} // namespace

std::optional<Installation> installationFor(QStringView system, const QString &programPath, const QString &appImage,
                                            const QString &dataFolderName)
{
    if (system == u"linux") {
        const QFileInfo image(appImage);
        if (appImage.isEmpty() || !image.isAbsolute()) {
            return std::nullopt;
        }
        return Installation{.folder = image.absolutePath(),
                            .program = image.fileName(),
                            .isSingleFile = true,
                            .dataFolderName = dataFolderName};
    }
    // Qt's frameworks for macOS need links, which unpack() refuses.
    if (system == u"darwin") {
        return std::nullopt;
    }
    const QDir folder = QFileInfo(programPath).absoluteDir();
    return Installation{.folder = folder.absolutePath(),
                        .program = folder.relativeFilePath(programPath),
                        .isSingleFile = false,
                        .dataFolderName = dataFolderName};
}

bool canWrite(const QString &folder)
{
    QTemporaryFile probe(QDir(folder).filePath(u".asyncao-probe-XXXXXX"_s));
    return probe.open();
}

bool isSafePath(QStringView path, const QString &dataFolderName)
{
    if (path.size() > longestPath) {
        return false;
    }
    return std::ranges::all_of(path.split(u'/'),
                               [&dataFolderName](QStringView name) { return isSafeName(name, dataFolderName); });
}

std::expected<QStringList, QString> unpack(const QString &zipFile, const QString &folder, const QString &dataFolderName,
                                           const std::function<bool()> &isCancelled)
{
    const auto damaged = [] {
        return std::unexpected(installText(QT_TRANSLATE_NOOP("Updater", "The downloaded archive is damaged.")));
    };
    const auto unsafe = [](const QString &path) {
        return std::unexpected(
            installText(QT_TRANSLATE_NOOP("Updater", "The archive has a file that is not allowed: %1")).arg(path));
    };

    const auto zip = archive::ZipArchive::open(zipFile);
    if (!zip) {
        return damaged();
    }
    const QList<archive::ZipEntry> &entries = zip->entries();
    if (entries.isEmpty() || entries.size() > mostEntries) {
        return damaged();
    }

    const QDir target(folder);
    QStringList files;
    QSet<QString> seen;
    qint64 total = 0;
    for (const archive::ZipEntry &entry : entries) {
        if (isCancelled()) {
            return std::unexpected(QString());
        }
        const QString &path = entry.path;
        if (entry.isLink || !isSafePath(path, dataFolderName)) {
            return unsafe(path);
        }
        // Two names that differ only in case are one file on most disks.
        const QString key = path.toCaseFolded();
        if (seen.contains(key)) {
            return unsafe(path);
        }
        seen.insert(key);
        const auto data = zip->read(entry, mostUnpackedBytes - total);
        if (!data) {
            return damaged();
        }
        total += data->size();
        const QString parent = QFileInfo(path).path();
        QFile file(target.filePath(path));
        if (!target.mkpath(parent) || !file.open(QIODevice::WriteOnly | QIODevice::NewOnly)
            || file.write(*data) != data->size() || !file.flush()) {
            return std::unexpected(installText(QT_TRANSLATE_NOOP("Updater", "%1 could not be written.")).arg(path));
        }
        if (entry.isExecutable) {
            file.setPermissions(file.permissions() | executableBits);
        }
        files.append(path);
    }
    return files;
}

std::expected<void, QString> swapIn(const QString &staged, const QStringList &files, const Installation &installation)
{
    const QDir source(staged);
    const QDir target(installation.folder);
    for (const QString &path : files) {
        if (!isSafePath(path, installation.dataFolderName) || passesThroughLink(target, path)) {
            return std::unexpected(
                installText(QT_TRANSLATE_NOOP("Updater", "The archive has a file that is not allowed: %1")).arg(path));
        }
    }

    // Written first, so that a later start knows what to remove even if this one ends in the middle.
    const QString listFile = target.filePath(replacedListName);
    const QStringList before = readReplaced(listFile);
    QStringList replaced = before;
    for (const QString &path : files) {
        const QString old = path + oldSuffix;
        if (QFile::exists(target.filePath(path)) && !replaced.contains(old)) {
            replaced.append(old);
        }
    }
    if (!writeReplaced(listFile, replaced)) {
        return std::unexpected(
            installText(QT_TRANSLATE_NOOP("Updater", "%1 could not be written.")).arg(replacedListName));
    }

    QList<Step> steps;
    QStringList made;
    for (const QString &path : files) {
        steps.append({.path = path});
        if (swapOne(source, target, steps.last(), made)) {
            continue;
        }
        const bool isUndone = undo(source, target, steps, made);
        if (isUndone) {
            (void)writeReplaced(listFile, before);
            return std::unexpected(
                installText(QT_TRANSLATE_NOOP("Updater", "%1 could not be replaced, so nothing was changed."))
                    .arg(path));
        }
        qCCritical(lcInstall).noquote() << "an update could not be undone; the files that were replaced end in .old in"
                                        << installation.folder;
        return std::unexpected(
            installText(QT_TRANSLATE_NOOP("Updater",
                                          "The update failed half-way. The files that were replaced end in .old; "
                                          "download AsyncAO again from the release page. (%1)"))
                .arg(path));
    }
    return {};
}

std::expected<void, QString> unpackFolders(const Installation &installation)
{
    const QDir folder(installation.folder);
    const QString archive = folder.filePath(foldersArchiveName);
    if (!QFile::exists(archive)) {
        return {};
    }
    QLockFile lock(folder.filePath(lockFileName));
    lock.setStaleLockTime(std::chrono::milliseconds::zero());
    // A second start waits for the first, which may be doing the same.
    constexpr std::chrono::seconds longestWait{30};
    if (!lock.tryLock(longestWait)) {
        return std::unexpected(installText(QT_TRANSLATE_NOOP("Updater", "%1 could not be written.")).arg(lockFileName));
    }
    if (!QFile::exists(archive)) {
        return {};
    }

    QDir staging(folder.filePath(stagingFolderName));
    staging.removeRecursively();
    const QString staged = staging.filePath(u"folders"_s);
    if (!staging.mkpath(staged)) {
        return std::unexpected(
            installText(QT_TRANSLATE_NOOP("Updater", "%1 could not be written.")).arg(stagingFolderName));
    }
    const auto files = unpack(archive, staged, installation.dataFolderName, [] { return false; });
    auto swapped = files ? swapIn(staged, *files, installation) : std::unexpected(files.error());
    staging.removeRecursively();
    if (swapped && !QFile::remove(archive)) {
        qCWarning(lcInstall).noquote() << archive << "could not be removed and is unpacked again at the next start";
    }
    return swapped;
}

void removeLeftovers(const Installation &installation)
{
    const QDir folder(installation.folder);
    QLockFile lock(folder.filePath(lockFileName));
    lock.setStaleLockTime(std::chrono::milliseconds::zero());
    const QString listFile = folder.filePath(replacedListName);
    const QFileInfo staging(folder.filePath(stagingFolderName));
    // Without either there is nothing to do, and the folder is not touched.
    if ((!staging.exists() && !QFile::exists(listFile)) || !lock.tryLock()) {
        return;
    }
    if (staging.isDir() && !staging.isSymbolicLink() && !staging.isJunction()) {
        QDir(staging.filePath()).removeRecursively();
    }

    QStringList remaining;
    const QStringList replaced = readReplaced(listFile);
    for (const QString &old : replaced) {
        if (!old.endsWith(oldSuffix)) {
            continue;
        }
        const QString path = old.chopped(oldSuffix.size());
        if (!isSafePath(path, installation.dataFolderName) || passesThroughLink(folder, path)) {
            continue;
        }
        const QString oldFile = folder.filePath(old);
        // Without the new file the old one is the only copy there is.
        if (QFile::exists(oldFile) && (!QFile::exists(folder.filePath(path)) || !QFile::remove(oldFile))) {
            remaining.append(old);
        }
    }
    (void)writeReplaced(listFile, remaining);
}

} // namespace ao::update
