// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../archive/makezip.h"
#include "media/archivemount.h"
#include "media/foldermount.h"

#include <QDir>
#include <QFile>
#include <QRegularExpression>
#include <QSemaphore>
#include <QTemporaryDir>
#include <QTest>
#include <QThreadPool>

#include <chrono>
#include <memory>
#include <optional>

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using namespace ao::media;
using ao::archive::stubs::zip;

class MountsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void theyReadFiles_data();
    void theyReadFiles();
    void theyKnowWhatTheyHaveSeen_data();
    void theyKnowWhatTheyHaveSeen();
    void theyStayInside_data();
    void theyStayInside();
    void anEmptyFileIsAbsent_data();
    void anEmptyFileIsAbsent();
    void deletingOneCancelsItsFutures_data();
    void deletingOneCancelsItsFutures();

    void aNewFileIsSeenOnceTheListingIsOld();
    void aFileThatWentAwayIsAbsent();
    void aFolderThatIsNotThere();
    void linksAreNotFollowed();
    void aBadArchiveHoldsNothing();
    void aDamagedFileInAnArchiveFails();

private:
    [[nodiscard]] bool write(const QString &path, const QByteArray &bytes) const;
    [[nodiscard]] QString inside(const QString &path) const { return m_folder->filePath(u"mount/"_s + path); }
    // A folder or an archive with the same files.
    [[nodiscard]] std::unique_ptr<Mount> makeMount(bool isArchive);
    static std::optional<ReadResult> wait(const QFuture<ReadResult> &future);

    std::unique_ptr<QTemporaryDir> m_folder;
    QThreadPool m_pool;
};

namespace {

constexpr auto forEver = 1h;

void folderAndArchive()
{
    QTest::addColumn<bool>("isArchive");
    QTest::newRow("folder") << false;
    QTest::newRow("archive") << true;
}

bool isAbsent(const std::optional<ReadResult> &result)
{
    return result && !*result && result->error().kind == ReadError::Kind::Absent;
}

} // namespace

void MountsTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    QVERIFY(QDir(m_folder->path()).mkpath(u"mount"_s));
}

bool MountsTest::write(const QString &path, const QByteArray &bytes) const
{
    QFile file(m_folder->filePath(path));
    return QDir().mkpath(QFileInfo(file).path()) && file.open(QIODevice::WriteOnly)
        && file.write(bytes) == bytes.size();
}

std::unique_ptr<Mount> MountsTest::makeMount(bool isArchive)
{
    const QList<ao::archive::stubs::File> files{{.name = "characters/Phoenix/Char.INI", .bytes = "the character"},
                                                {.name = "characters/Phoenix/(a)normal.png", .bytes = "a picture"},
                                                {.name = "top.txt", .bytes = "top"},
                                                {.name = "empty.txt", .bytes = ""}};
    if (isArchive) {
        return write(u"pack.zip"_s, zip(files))
            ? std::make_unique<ArchiveMount>(m_folder->filePath(u"pack.zip"_s), m_pool)
            : nullptr;
    }
    for (const auto &file : files) {
        if (!write(u"mount/"_s + QString::fromUtf8(file.name), file.bytes)) {
            return nullptr;
        }
    }
    return std::make_unique<FolderMount>(inside({}), m_pool, forEver);
}

std::optional<ReadResult> MountsTest::wait(const QFuture<ReadResult> &future)
{
    if (!QTest::qWaitFor([&future] { return future.isFinished(); }) || future.isCanceled()) {
        return std::nullopt;
    }
    return future.result();
}

void MountsTest::theyReadFiles_data()
{
    folderAndArchive();
}

void MountsTest::theyReadFiles()
{
    QFETCH(const bool, isArchive);
    const auto mount = makeMount(isArchive);

    QCOMPARE(wait(mount->get(u"characters/phoenix/char.ini"_s)), ReadResult("the character"));
    QCOMPARE(wait(mount->get(u"Characters/PHOENIX/(a)Normal.png"_s)), ReadResult("a picture"));
    QCOMPARE(wait(mount->get(u"top.txt"_s)), ReadResult("top"));
    QVERIFY(isAbsent(wait(mount->get(u"characters/phoenix/(a)sad.png"_s))));
    QVERIFY(isAbsent(wait(mount->get(u"characters/edgeworth/char.ini"_s))));
    QVERIFY(isAbsent(wait(mount->get(u"characters/phoenix"_s))));
}

void MountsTest::theyKnowWhatTheyHaveSeen_data()
{
    folderAndArchive();
}

void MountsTest::theyKnowWhatTheyHaveSeen()
{
    QFETCH(const bool, isArchive);
    const auto mount = makeMount(isArchive);
    QCOMPARE(mount->has(u"characters/phoenix/char.ini"_s), Answer::Unknown);

    QVERIFY(isAbsent(wait(mount->get(u"characters/phoenix/(a)sad.png"_s))));

    QCOMPARE(mount->has(u"characters/Phoenix/char.ini"_s), Answer::Yes);
    QCOMPARE(mount->has(u"characters/phoenix/(a)sad.png"_s), Answer::No);
}

void MountsTest::theyStayInside_data()
{
    QTest::addColumn<bool>("isArchive");
    QTest::addColumn<QString>("path");
    for (const bool isArchive : {false, true}) {
        const QByteArray kind = isArchive ? "archive " : "folder ";
        for (const char *path :
             {"../outside.txt", "characters/../../outside.txt", "/outside.txt", "..\\outside.txt", "C:/outside.txt", "",
              ".", "characters//phoenix/char.ini", "top.txt/", "top.txt::$DATA"}) {
            QTest::newRow(QByteArray(kind + path).constData()) << isArchive << QString::fromLatin1(path);
        }
        QTest::newRow(QByteArray(kind + "deep").constData()) << isArchive << QString(u"a/"_s.repeated(100) + u"b"_s);
        QTest::newRow(QByteArray(kind + "long").constData()) << isArchive << QString(5000, u'a');
    }
}

void MountsTest::theyStayInside()
{
    QFETCH(const bool, isArchive);
    QFETCH(const QString, path);
    const auto mount = makeMount(isArchive);
    QVERIFY(write(u"outside.txt"_s, "secret"));

    QCOMPARE(mount->has(path), Answer::No);
    QVERIFY(isAbsent(wait(mount->get(path))));
}

void MountsTest::anEmptyFileIsAbsent_data()
{
    folderAndArchive();
}

void MountsTest::anEmptyFileIsAbsent()
{
    QFETCH(const bool, isArchive);
    QVERIFY(isAbsent(wait(makeMount(isArchive)->get(u"empty.txt"_s))));
}

void MountsTest::deletingOneCancelsItsFutures_data()
{
    folderAndArchive();
}

void MountsTest::deletingOneCancelsItsFutures()
{
    QFETCH(const bool, isArchive);
    auto mount = makeMount(isArchive);
    QThreadPool pool;
    pool.setMaxThreadCount(1);
    QSemaphore gate;
    pool.start([&gate] { gate.acquire(); });
    mount = isArchive ? std::unique_ptr<Mount>(new ArchiveMount(m_folder->filePath(u"pack.zip"_s), pool))
                      : std::make_unique<FolderMount>(inside({}), pool);

    const QFuture<ReadResult> future = mount->get(u"top.txt"_s);
    mount.reset();
    gate.release();

    QTRY_VERIFY(future.isFinished());
    QVERIFY(future.isCanceled());
}

void MountsTest::aNewFileIsSeenOnceTheListingIsOld()
{
    QVERIFY(write(u"mount/a/one.txt"_s, "1"));
    constexpr auto trust = 200ms;
    FolderMount mount(inside({}), m_pool, trust);
    QVERIFY(isAbsent(wait(mount.get(u"a/two.txt"_s))));
    QCOMPARE(mount.has(u"a/two.txt"_s), Answer::No);

    QVERIFY(write(u"mount/a/two.txt"_s, "2"));

    QTRY_COMPARE(mount.has(u"a/two.txt"_s), Answer::Unknown);
    QCOMPARE(wait(mount.get(u"a/two.txt"_s)), ReadResult("2"));
}

void MountsTest::aFileThatWentAwayIsAbsent()
{
    const auto mount = makeMount(false);
    QCOMPARE(wait(mount->get(u"top.txt"_s)), ReadResult("top"));

    QVERIFY(QFile::remove(inside(u"top.txt"_s)));

    QCOMPARE(mount->has(u"top.txt"_s), Answer::Yes);
    QVERIFY(isAbsent(wait(mount->get(u"top.txt"_s))));
}

void MountsTest::aFolderThatIsNotThere()
{
    FolderMount mount(inside(u"nowhere"_s), m_pool);

    QVERIFY(isAbsent(wait(mount.get(u"top.txt"_s))));
}

void MountsTest::linksAreNotFollowed()
{
#ifdef Q_OS_WIN
    QSKIP("A link needs special rights on Windows.");
#endif
    QVERIFY(write(u"elsewhere/secret.txt"_s, "secret"));
    QVERIFY(QFile::link(m_folder->filePath(u"elsewhere"_s), inside(u"linked"_s)));
    QVERIFY(QFile::link(m_folder->filePath(u"elsewhere/secret.txt"_s), inside(u"secret.txt"_s)));
    FolderMount mount(inside({}), m_pool);

    QVERIFY(isAbsent(wait(mount.get(u"linked/secret.txt"_s))));
    QVERIFY(isAbsent(wait(mount.get(u"secret.txt"_s))));
}

void MountsTest::aBadArchiveHoldsNothing()
{
    QVERIFY(write(u"pack.zip"_s, "no archive"));
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"cannot be used"_s));
    ArchiveMount mount(m_folder->filePath(u"pack.zip"_s), m_pool);

    QVERIFY(isAbsent(wait(mount.get(u"top.txt"_s))));
    QCOMPARE(mount.has(u"top.txt"_s), Answer::No);
}

void MountsTest::aDamagedFileInAnArchiveFails()
{
    QByteArray bytes = zip({{.name = "a.txt", .bytes = "stored", .method = 0}});
    QVERIFY(write(u"pack.zip"_s, bytes.replace("stored", "storEd")));
    ArchiveMount mount(m_folder->filePath(u"pack.zip"_s), m_pool);

    const auto result = wait(mount.get(u"a.txt"_s));

    QVERIFY(result && !*result);
    QCOMPARE(result->error().kind, ReadError::Kind::Failed);
    QVERIFY(!result->error().text.isEmpty());
}

QTEST_GUILESS_MAIN(MountsTest)
#include "tst_mounts.moc"
