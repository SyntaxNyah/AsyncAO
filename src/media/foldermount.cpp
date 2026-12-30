// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/foldermount.h"

#include <QDir>
#include <QDirListing>
#include <QFile>
#include <QFileInfo>
#include <QThreadPool>
#include <QtConcurrentRun>

#include <optional>
#include <utility>

namespace ao::media {

namespace {

// Past this the listings start over, which only costs reading folders again.
constexpr qsizetype mostListings = 8192;

#ifdef Q_OS_WIN
constexpr bool diskTellsCaseApart = false;
#else
constexpr bool diskTellsCaseApart = true;
#endif

bool isPlainFolder(const QFileInfo &info)
{
    return info.isDir() && !info.isSymbolicLink() && !info.isJunction();
}

// The name of the folder in this one, as it is written on the disk.
std::optional<QString> findFolder(const QDir &parent, const QString &lowerName)
{
    if (isPlainFolder(QFileInfo(parent.filePath(lowerName)))) {
        return lowerName;
    }
    if constexpr (diskTellsCaseApart) {
        using Flag = QDirListing::IteratorFlag;
        for (const auto &entry : QDirListing(parent.path(), Flag::DirsOnly | Flag::IncludeHidden)) {
            if (entry.fileName().toLower() == lowerName && isPlainFolder(entry.fileInfo())) {
                return entry.fileName();
            }
        }
    }
    return std::nullopt;
}

QHash<QString, QString> filesIn(const QString &folder)
{
    QHash<QString, QString> files;
    using Flag = QDirListing::IteratorFlag;
    for (const auto &entry : QDirListing(folder, Flag::FilesOnly | Flag::IncludeHidden)) {
        if (!entry.isSymLink()) {
            const QString name = entry.fileName();
            files.insert(name.toLower(), name);
        }
    }
    return files;
}

FolderMount::Listing look(const QString &root, const QString &lowerFolder, const FolderMount::Listing &before)
{
    FolderMount::Listing listing;
    QDir folder(root);
    QStringList names;
    const QStringList wanted = lowerFolder.split(u'/', Qt::SkipEmptyParts);
    for (const QString &wantedName : wanted) {
        const auto name = findFolder(folder, wantedName);
        if (!name) {
            return listing;
        }
        names.append(*name);
        folder.setPath(folder.filePath(*name));
    }
    const QFileInfo info(folder.path());
    if (!info.isDir()) {
        return listing;
    }
    listing.exists = true;
    listing.folder = names.join(u'/');
    // Before the listing, so that a file that comes in between is seen the next time.
    listing.changed = info.lastModified(QTimeZone::UTC);
    const bool isSame = before.exists && before.folder == listing.folder && before.changed == listing.changed;
    listing.files = isSame ? before.files : filesIn(folder.path());
    return listing;
}

ReadResult read(const QString &fileName)
{
    QFile file(fileName);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.exists() ? ReadError{.kind = ReadError::Kind::Failed, .text = file.errorString()}
                                             : ReadError{});
    }
    if (file.size() > largestFile) {
        return std::unexpected(
            ReadError{.kind = ReadError::Kind::Failed, .text = FolderMount::tr("The file is too large.")});
    }
    QByteArray bytes = file.read(largestFile);
    if (file.error() != QFileDevice::NoError) {
        return std::unexpected(ReadError{.kind = ReadError::Kind::Failed, .text = file.errorString()});
    }
    // An empty file is a mistake, so whoever asks goes on searching.
    if (bytes.isEmpty()) {
        return std::unexpected(ReadError{});
    }
    return bytes;
}

} // namespace

FolderMount::FolderMount(QString folder, QThreadPool &pool, std::chrono::milliseconds trust, QObject *parent)
    : Mount(parent), m_folder(std::move(folder)), m_pool(pool), m_trust(trust)
{
}

Answer FolderMount::has(const QString &path) const
{
    const auto wanted = folded(path);
    if (!wanted) {
        return Answer::No;
    }
    const auto listing = m_listings.constFind(wanted->folder);
    if (listing == m_listings.constEnd() || listing->trusted.hasExpired()) {
        return Answer::Unknown;
    }
    return listing->files.contains(wanted->name) ? Answer::Yes : Answer::No;
}

QFuture<ReadResult> FolderMount::get(const QString &path)
{
    const auto wanted = folded(path);
    if (!wanted) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(ReadError{}));
    }
    using Found = std::pair<Listing, ReadResult>;
    const auto find = [root = m_folder, path = *wanted, listing = m_listings.value(wanted->folder),
                       trust = m_trust]() mutable -> Found {
        if (listing.trusted.hasExpired()) {
            listing = look(root, path.folder, listing);
            listing.trusted = QDeadlineTimer(trust);
        }
        const auto name = listing.files.constFind(path.name);
        if (name == listing.files.constEnd()) {
            return {listing, std::unexpected(ReadError{})};
        }
        const QString fileName = QDir(root).filePath(QDir(listing.folder).filePath(*name));
        return {listing, read(fileName)};
    };
    return QtConcurrent::run(&m_pool, find).then(this, [this, folder = wanted->folder](const Found &found) {
        if (m_listings.size() >= mostListings) {
            m_listings.clear();
        }
        m_listings.insert(folder, found.first);
        return found.second;
    });
}

} // namespace ao::media

#include "moc_foldermount.cpp"
