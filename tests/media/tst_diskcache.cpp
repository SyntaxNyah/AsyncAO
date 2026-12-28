// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/diskcache.h"

#include <QDateTime>
#include <QDirListing>
#include <QFile>
#include <QScopeGuard>
#include <QSemaphore>
#include <QTemporaryDir>
#include <QTest>
#include <QThreadPool>

#include <memory>
#include <optional>

using namespace Qt::StringLiterals;
using namespace ao::media;

class DiskCacheTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void itKeepsFilesBetweenSessions();
    void addressesAreToldApart();
    void aRemovedFileIsGone();
    void aFileThatWentAwayIsForgotten();
    void theOldestGoOverTheLimit();
    void aLowerLimitCountsAtOnce();
    void otherFilesAreLeftAlone();
    void withoutAFolderNothingIsKept();

private:
    [[nodiscard]] std::unique_ptr<DiskCache> open(qint64 limit = 0);
    static std::optional<ReadResult> read(DiskCache &cache, const QUrl &url);
    [[nodiscard]] QStringList files() const;

    const QUrl m_first{u"https://a.example/base/one.png"_s};
    const QUrl m_second{u"https://a.example/base/two.png"_s};
    const QUrl m_elsewhere{u"https://b.example/base/one.png"_s};
    std::unique_ptr<QTemporaryDir> m_folder;
    QThreadPool m_pool;
};

void DiskCacheTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
}

// Not even in the current folder or the root of the drive, which an empty name could stand for.
void DiskCacheTest::withoutAFolderNothingIsKept()
{
    DiskCache cache(QString(), m_pool);
    QCOMPARE(cache.has(m_first), Answer::No);

    cache.put(m_first, "one");

    QCOMPARE(cache.has(m_first), Answer::No);
    const auto kept = read(cache, m_first);
    QVERIFY(kept.has_value());
    QVERIFY(!kept->has_value());
}

std::unique_ptr<DiskCache> DiskCacheTest::open(qint64 limit)
{
    auto cache = std::make_unique<DiskCache>(m_folder->path(), m_pool, limit);
    // It knows what it has not when the list is read.
    (void)QTest::qWaitFor([&cache] { return cache->has(QUrl(u"https://never/"_s)) == Answer::No; });
    return cache;
}

std::optional<ReadResult> DiskCacheTest::read(DiskCache &cache, const QUrl &url)
{
    const QFuture<ReadResult> future = cache.get(url);
    if (!QTest::qWaitFor([&future] { return future.isFinished(); }) || future.isCanceled()) {
        return std::nullopt;
    }
    return future.result();
}

QStringList DiskCacheTest::files() const
{
    QStringList paths;
    using Flag = QDirListing::IteratorFlag;
    for (const auto &file : QDirListing(m_folder->path(), Flag::FilesOnly | Flag::Recursive)) {
        paths.append(file.filePath());
    }
    return paths;
}

void DiskCacheTest::itKeepsFilesBetweenSessions()
{
    {
        // Its list waits for this.
        QSemaphore isLookedAt;
        m_pool.setMaxThreadCount(1);
        m_pool.start([&isLookedAt] { isLookedAt.acquire(); });
        const auto goOn = qScopeGuard([this, &isLookedAt] {
            isLookedAt.release();
            // The thread still uses it until then.
            m_pool.waitForDone();
        });
        DiskCache cache(m_folder->path(), m_pool);
        QCOMPARE(cache.has(m_first), Answer::Unknown);
        cache.put(m_first, "one");
        QCOMPARE(cache.has(m_first), Answer::Yes);
    }

    const auto cache = open();

    QCOMPARE(cache->has(m_first), Answer::Yes);
    QCOMPARE(cache->has(m_second), Answer::No);
    QCOMPARE(read(*cache, m_first), ReadResult("one"));
}

void DiskCacheTest::addressesAreToldApart()
{
    open()->put(m_first, "one");
    open()->put(m_elsewhere, "other");
    const auto cache = open();

    QCOMPARE(read(*cache, m_first), ReadResult("one"));
    QCOMPARE(read(*cache, m_elsewhere), ReadResult("other"));
}

void DiskCacheTest::aRemovedFileIsGone()
{
    {
        const auto cache = open();
        cache->put(m_first, "one");
        cache->remove(m_first);
        QCOMPARE(cache->has(m_first), Answer::No);
    }
    QVERIFY(files().isEmpty());
}

void DiskCacheTest::aFileThatWentAwayIsForgotten()
{
    open()->put(m_first, "one");
    const auto cache = open();
    QVERIFY(QFile::remove(files().value(0)));
    QCOMPARE(cache->has(m_first), Answer::Yes);

    const auto result = read(*cache, m_first);

    QVERIFY(result && !*result);
    QCOMPARE(cache->has(m_first), Answer::No);
}

void DiskCacheTest::theOldestGoOverTheLimit()
{
    open()->put(m_first, QByteArray(400, '1'));
    const QStringList old = files();
    QCOMPARE(old.size(), 1);
    {
        QFile file(old.constFirst());
        QVERIFY(file.open(QIODevice::ReadWrite));
        QVERIFY(file.setFileTime(QDateTime::currentDateTimeUtc().addDays(-9), QFileDevice::FileModificationTime));
    }
    const auto cache = open(1000);
    cache->put(m_second, QByteArray(400, '2'));
    QCOMPARE(cache->has(m_first), Answer::Yes);

    cache->put(m_elsewhere, QByteArray(400, '3'));

    QCOMPARE(cache->has(m_first), Answer::No);
    QCOMPARE(cache->has(m_second), Answer::Yes);
    QCOMPARE(cache->has(m_elsewhere), Answer::Yes);
    QTRY_VERIFY(!QFile::exists(old.constFirst()));
}

void DiskCacheTest::aLowerLimitCountsAtOnce()
{
    const auto cache = open();
    cache->put(m_first, QByteArray(400, '1'));

    cache->setLimit(100);

    QCOMPARE(cache->has(m_first), Answer::No);
}

void DiskCacheTest::otherFilesAreLeftAlone()
{
    const QString other = m_folder->filePath(u"notes.txt"_s);
    {
        QFile file(other);
        QVERIFY(file.open(QIODevice::WriteOnly) && file.write(QByteArray(5000, 'x')) > 0);
    }
    {
        const auto cache = open(100);
        cache->put(m_first, QByteArray(90, '1'));
        cache->put(m_second, QByteArray(90, '2'));
    }
    QVERIFY(QFile::exists(other));
}

QTEST_GUILESS_MAIN(DiskCacheTest)
#include "tst_diskcache.moc"
