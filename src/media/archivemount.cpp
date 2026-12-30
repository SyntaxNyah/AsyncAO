// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/archivemount.h"

#include "archive/ziparchive.h"

#include <QHash>
#include <QLoggingCategory>
#include <QThreadPool>
#include <QtConcurrentRun>

#include <atomic>
#include <mutex>
#include <utility>

namespace ao::media {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcArchive, "ao.media.archive", QtInfoMsg)

QString keyOf(const FoldedPath &path)
{
    return path.folder + u'/' + path.name;
}

} // namespace

// The archive, opened by the first thread that needs it and constant from then on.
class ArchiveMount::Pack
{
public:
    explicit Pack(QString fileName) : m_fileName(std::move(fileName)) { }

    [[nodiscard]] bool isOpen() const { return m_isOpen.load(std::memory_order_acquire); }

    // Only once it is open.
    [[nodiscard]] bool contains(const QString &key) const { return m_files.contains(key); }

    // On the pool.
    [[nodiscard]] ReadResult read(const QString &key)
    {
        std::call_once(m_opening, [this] { open(); });
        const auto file = m_files.constFind(key);
        if (file == m_files.constEnd()) {
            return std::unexpected(ReadError{});
        }
        return m_archive.read(m_archive.entries().at(*file), largestFile).transform_error([](const QString &error) {
            return ReadError{.kind = ReadError::Kind::Failed, .text = error};
        });
    }

private:
    void open()
    {
        if (auto archive = archive::ZipArchive::open(m_fileName)) {
            m_archive = *std::move(archive);
            index();
        } else {
            qCWarning(lcArchive).noquote() << m_fileName << "cannot be used:" << archive.error();
        }
        m_isOpen.store(true, std::memory_order_release);
    }

    void index()
    {
        const QList<archive::ZipEntry> &entries = m_archive.entries();
        m_files.reserve(entries.size());
        for (qsizetype i = 0; i < entries.size(); ++i) {
            const archive::ZipEntry &entry = entries.at(i);
            const auto path = folded(entry.path);
            // The first of two files with one name counts, and an empty one is a mistake.
            if (path && !entry.isLink && entry.size > 0 && !m_files.contains(keyOf(*path))) {
                m_files.insert(keyOf(*path), i);
            }
        }
    }

    QString m_fileName;
    std::once_flag m_opening;
    std::atomic<bool> m_isOpen = false;
    archive::ZipArchive m_archive;
    // Places in the archive's list by path.
    QHash<QString, qsizetype> m_files;
};

ArchiveMount::ArchiveMount(const QString &fileName, QThreadPool &pool, QObject *parent)
    : Mount(parent), m_pack(std::make_shared<Pack>(fileName)), m_pool(pool)
{
}

ArchiveMount::~ArchiveMount() = default;

Answer ArchiveMount::has(const QString &path) const
{
    const auto wanted = folded(path);
    if (!wanted) {
        return Answer::No;
    }
    if (!m_pack->isOpen()) {
        return Answer::Unknown;
    }
    return m_pack->contains(keyOf(*wanted)) ? Answer::Yes : Answer::No;
}

QFuture<ReadResult> ArchiveMount::get(const QString &path)
{
    const auto wanted = folded(path);
    if (!wanted) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(ReadError{}));
    }
    // Through this thread, so that the future ends with the mount.
    return QtConcurrent::run(&m_pool, [pack = m_pack, key = keyOf(*wanted)] { return pack->read(key); })
        .then(this, [](const ReadResult &result) { return result; });
}

} // namespace ao::media

#include "moc_archivemount.cpp"
