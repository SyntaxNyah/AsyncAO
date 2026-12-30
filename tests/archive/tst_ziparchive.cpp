// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "archive/ziparchive.h"
#include "makezip.h"

#include <QFile>
#include <QRandomGenerator>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::archive;
using namespace ao::archive::stubs;

namespace {

constexpr qint64 limit = qint64{1024} * 1024;

} // namespace

class ZipArchiveTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void itReadsFiles_data();
    void itReadsFiles();
    void whatStandsBeforeTheArchiveIsNoMatter();
    void aCommentThatLooksLikeAnEnd();
    void namesInOldLetters();
    void whatCannotBeRead();
    void aFileOverTheLimitIsRefused();
    void aFileLargerThanItSaysIsRefused();
    void aChangedFileIsNoticed();
    void whatIsNoArchive_data();
    void whatIsNoArchive();
    void damageNeverCrashes();

private:
    std::expected<ZipArchive, QString> open(const QByteArray &bytes);

    QTemporaryDir m_folder;
};

std::expected<ZipArchive, QString> ZipArchiveTest::open(const QByteArray &bytes)
{
    QFile file(m_folder.filePath(u"pack.zip"_s));
    if (!file.open(QIODevice::WriteOnly) || file.write(bytes) != bytes.size()) {
        return std::unexpected(file.errorString());
    }
    file.close();
    return ZipArchive::open(file.fileName());
}

void ZipArchiveTest::itReadsFiles_data()
{
    QTest::addColumn<bool>("isLarge");
    QTest::newRow("normal") << false;
    QTest::newRow("zip64") << true;
}

void ZipArchiveTest::itReadsFiles()
{
    QFETCH(const bool, isLarge);
    const QByteArray text(5000, 'x');

    const auto archive = open(zip({{.name = "characters/Phoenix/char.ini", .bytes = text},
                                   {.name = "a.txt", .bytes = "stored", .method = 0},
                                   {.name = "empty", .bytes = ""}},
                                  isLarge ? Numbers::Large : Numbers::Normal, "made by hand"));

    QVERIFY2(archive, archive ? "" : qPrintable(archive.error()));
    const QList<ZipEntry> &entries = archive->entries();
    QCOMPARE(entries.size(), 3);
    QCOMPARE(entries.at(0).path, u"characters/Phoenix/char.ini");
    QCOMPARE(entries.at(0).size, text.size());
    QCOMPARE(archive->read(entries.at(0), limit), text);
    QCOMPARE(archive->read(entries.at(1), limit), QByteArray("stored"));
    QCOMPARE(archive->read(entries.at(2), limit), QByteArray());
}

void ZipArchiveTest::whatStandsBeforeTheArchiveIsNoMatter()
{
    const auto archive = open("a program that unpacks itself" + zip({{.name = "a", .bytes = "one"}}));

    QVERIFY(archive);
    QCOMPARE(archive->read(archive->entries().constFirst(), limit), QByteArray("one"));
}

void ZipArchiveTest::aCommentThatLooksLikeAnEnd()
{
    const auto archive = open(zip({{.name = "a", .bytes = "one"}}, Numbers::Normal, "PK\5\6" + QByteArray(30, 'c')));

    QVERIFY(archive);
    QCOMPARE(archive->entries().size(), 1);
}

void ZipArchiveTest::namesInOldLetters()
{
    const auto archive = open(zip({{.name = "Caf\xc3\xa9", .bytes = "1"},
                                   {.name = "Caf\xe9", .bytes = "2"},
                                   {.name = "with\\backslash", .bytes = "3"}}));

    QVERIFY(archive);
    QCOMPARE(archive->entries().at(0).path, u"Café");
    QCOMPARE(archive->entries().at(1).path, u"Café");
    QCOMPARE(archive->entries().at(2).path, u"with/backslash");
}

void ZipArchiveTest::whatCannotBeRead()
{
    constexpr quint16 lzma = 14;
    const auto archive = open(zip({{.name = "folder/", .bytes = ""},
                                   {.name = "secret", .bytes = "x", .flags = 1},
                                   {.name = "rare", .bytes = "x", .method = lzma},
                                   {.name = "usual", .bytes = "x"}}));

    QVERIFY(archive);
    const QList<ZipEntry> &entries = archive->entries();
    QCOMPARE(entries.size(), 3);
    QCOMPARE(entries.at(0).path, u"secret");
    QVERIFY(!archive->read(entries.at(0), limit));
    QVERIFY(!archive->read(entries.at(1), limit));
    QVERIFY(archive->read(entries.at(2), limit));
}

void ZipArchiveTest::aFileOverTheLimitIsRefused()
{
    const auto archive = open(zip({{.name = "a", .bytes = QByteArray(100, 'a')}}));

    QVERIFY(archive);
    QVERIFY(archive->read(archive->entries().constFirst(), 100));
    QVERIFY(!archive->read(archive->entries().constFirst(), 99));
}

void ZipArchiveTest::aFileLargerThanItSaysIsRefused()
{
    const auto archive = open(zip({{.name = "a", .bytes = QByteArray(100'000, 'a')}}));
    QVERIFY(archive);
    ZipEntry entry = archive->entries().constFirst();
    entry.size = 10;

    QVERIFY(!archive->read(entry, limit));
}

void ZipArchiveTest::aChangedFileIsNoticed()
{
    QByteArray bytes = zip({{.name = "a", .bytes = "stored", .method = 0}});
    bytes.replace("stored", "storEd");
    const auto archive = open(bytes);

    QVERIFY(archive);
    QVERIFY(!archive->read(archive->entries().constFirst(), limit));
}

void ZipArchiveTest::whatIsNoArchive_data()
{
    QTest::addColumn<QByteArray>("bytes");
    const QByteArray good = zip({{.name = "a", .bytes = "one"}});
    QTest::newRow("empty") << QByteArray();
    QTest::newRow("text") << QByteArray(1000, 'x');
    QTest::newRow("cut short") << good.chopped(1);
    QTest::newRow("only the end") << good.last(22);
}

void ZipArchiveTest::whatIsNoArchive()
{
    QFETCH(const QByteArray, bytes);

    QVERIFY(!open(bytes));
}

void ZipArchiveTest::damageNeverCrashes()
{
    constexpr int rounds = 600;
    constexpr quint32 seed = 7;
    QRandomGenerator random(seed);
    const QList<File> files{{.name = "a/b", .bytes = QByteArray(300, 'b')}, {.name = "c", .bytes = "c", .method = 0}};
    const QByteArray normal = zip(files);
    const QByteArray large = zip(files, Numbers::Large);
    for (int round = 0; round < rounds; ++round) {
        QByteArray bytes = round % 2 == 0 ? normal : large;
        for (int change = random.bounded(1, 5); change > 0; --change) {
            const QList<char> values{'\0', '\xff', '\x7f', static_cast<char>(random.bounded(256))};
            bytes[random.bounded(bytes.size())] = values.at(random.bounded(values.size()));
        }
        if (const auto archive = open(bytes)) {
            for (const ZipEntry &entry : archive->entries()) {
                if (const auto content = archive->read(entry, limit)) {
                    QCOMPARE(content->size(), entry.size);
                }
            }
        }
    }
}

QTEST_GUILESS_MAIN(ZipArchiveTest)
#include "tst_ziparchive.moc"
