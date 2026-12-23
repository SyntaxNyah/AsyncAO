#include "media/diskcache.h"

#include <QCryptographicHash>
#include <QDateTime>
#include <QDir>
#include <QDirListing>
#include <QFile>
#include <QLoggingCategory>
#include <QPromise>
#include <QSaveFile>
#include <QtConcurrentRun>

#include <algorithm>
#include <utility>

namespace ao::media {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcCache, "ao.media.cache", QtInfoMsg)

// The files stand in folders named after the first letters, as one folder with all of them would be slow.
constexpr qsizetype shardLetters = 2;
constexpr auto hashKind = QCryptographicHash::Blake2s_128;
// 128 bits as hexadecimal digits.
constexpr qsizetype nameLetters = 32;
// More files than this waiting to be written are not kept.
constexpr int mostWaitingWrites = 512;
// When a file was used is noted once a day at most.
constexpr qint64 usedPrecision = qint64{24} * 60 * 60;

QString nameOf(const QUrl &url)
{
    return QString::fromLatin1(QCryptographicHash::hash(url.toEncoded(), hashKind).toHex());
}

QString pathOf(const QString &folder, const QString &name)
{
    return folder + u'/' + name.first(shardLetters) + u'/' + name;
}

bool isOurs(const QString &name)
{
    return name.size() == nameLetters
        && std::ranges::all_of(name, [](QChar c) { return (c >= u'0' && c <= u'9') || (c >= u'a' && c <= u'f'); });
}

qint64 now()
{
    return QDateTime::currentSecsSinceEpoch();
}

void listFiles(QPromise<DiskCache::Index> &promise, const QString &folder)
{
    DiskCache::Index index;
    using Flag = QDirListing::IteratorFlag;
    for (const auto &file : QDirListing(folder, Flag::FilesOnly | Flag::Recursive)) {
        if (promise.isCanceled()) {
            return;
        }
        const QString name = file.fileName();
        if (isOurs(name) && file.filePath() == pathOf(folder, name)) {
            index.insert(name, {.size = file.size(), .lastUsed = file.lastModified(QTimeZone::UTC).toSecsSinceEpoch()});
        }
    }
    promise.addResult(std::move(index));
}

void writeFile(const QString &path, const QByteArray &bytes)
{
    QSaveFile file(path);
    if (!QDir().mkpath(QFileInfo(path).path()) || !file.open(QIODevice::WriteOnly) || file.write(bytes) != bytes.size()
        || !file.commit()) {
        qCWarning(lcCache).noquote() << "a file could not be kept:" << file.errorString();
    }
}

} // namespace

DiskCache::DiskCache(QString folder, QThreadPool &readers, qint64 limit, QObject *parent)
    : QObject(parent), m_folder(std::move(folder)), m_readers(readers), m_writer(this), m_limit(limit)
{
    m_writer.setMaxThreadCount(1);
    m_writer.setObjectName(u"media cache"_s);
    if (m_folder.isEmpty()) {
        m_isListed = true;
        return;
    }
    m_listing = QtConcurrent::run(&m_readers, listFiles, m_folder);
    m_listing.then(this, [this](Index listed) {
        // What came in since is newer.
        listed.insert(m_index);
        m_index = std::move(listed);
        m_size = 0;
        for (const Entry &entry : std::as_const(m_index)) {
            m_size += entry.size;
        }
        m_isListed = true;
        removeOldest();
    });
}

DiskCache::~DiskCache()
{
    m_listing.cancel();
    m_writer.waitForDone();
}

Answer DiskCache::has(const QUrl &url) const
{
    if (m_index.contains(nameOf(url))) {
        return Answer::Yes;
    }
    return m_isListed ? Answer::No : Answer::Unknown;
}

QFuture<ReadResult> DiskCache::get(const QUrl &url)
{
    const QString name = nameOf(url);
    const QString path = pathOf(m_folder, name);
    const auto read = [path]() -> ReadResult {
        QFile file(path);
        if (!file.open(QIODevice::ReadOnly) || file.size() == 0 || file.size() > largestFile) {
            return std::unexpected(ReadError{});
        }
        const qint64 size = file.size();
        QByteArray bytes = file.read(size);
        if (bytes.size() != size) {
            return std::unexpected(ReadError{});
        }
        return bytes;
    };
    return QtConcurrent::run(&m_readers, read).then(this, [this, name, path](const ReadResult &result) {
        const auto entry = m_index.find(name);
        if (entry == m_index.end()) {
            return result;
        }
        if (!result) {
            forget(name);
        } else if (now() - entry->lastUsed > usedPrecision) {
            entry->lastUsed = now();
            m_writer.start([path] {
                QFile file(path);
                if (file.open(QIODevice::ReadWrite | QIODevice::ExistingOnly)) {
                    file.setFileTime(QDateTime::currentDateTimeUtc(), QFileDevice::FileModificationTime);
                }
            });
        }
        return result;
    });
}

void DiskCache::put(const QUrl &url, const QByteArray &bytes)
{
    // Whatever waits longer is downloaded again another time.
    if (m_folder.isEmpty() || bytes.isEmpty() || m_waitingWrites.load() >= mostWaitingWrites) {
        return;
    }
    const QString name = nameOf(url);
    add(name, bytes.size());
    m_waitingWrites.fetch_add(1);
    m_writer.start([path = pathOf(m_folder, name), bytes, this] {
        writeFile(path, bytes);
        // The destructor waits for this.
        m_waitingWrites.fetch_sub(1);
    });
    removeOldest();
}

void DiskCache::remove(const QUrl &url)
{
    if (m_folder.isEmpty()) {
        return;
    }
    const QString name = nameOf(url);
    forget(name);
    m_writer.start([path = pathOf(m_folder, name)] { QFile::remove(path); });
}

void DiskCache::setLimit(qint64 limit)
{
    m_limit = limit;
    removeOldest();
}

void DiskCache::add(const QString &name, qint64 size)
{
    forget(name);
    m_index.insert(name, {.size = size, .lastUsed = now()});
    m_size += size;
}

void DiskCache::forget(const QString &name)
{
    m_size -= m_index.take(name).size;
}

void DiskCache::removeOldest()
{
    if (m_limit <= 0 || m_size <= m_limit || !m_isListed) {
        return;
    }
    // A tenth more than needed, so that this does not happen for every new file.
    const qint64 wanted = m_limit - m_limit / 10;
    QList<std::pair<qint64, QString>> byAge;
    byAge.reserve(m_index.size());
    for (const auto &[name, entry] : std::as_const(m_index).asKeyValueRange()) {
        byAge.append({entry.lastUsed, name});
    }
    std::ranges::sort(byAge);
    QStringList paths;
    for (const auto &[lastUsed, name] : std::as_const(byAge)) {
        if (m_size <= wanted) {
            break;
        }
        forget(name);
        paths.append(pathOf(m_folder, name));
    }
    m_writer.start([paths] {
        for (const QString &path : paths) {
            QFile::remove(path);
        }
    });
}

} // namespace ao::media

#include "moc_diskcache.cpp"
