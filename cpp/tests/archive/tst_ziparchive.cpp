#include "archive/ziparchive.h"

#include <QFile>
#include <QRandomGenerator>
#include <QTemporaryDir>
#include <QTest>
#include <QtEndian>

#include <limits>

using namespace Qt::StringLiterals;
using namespace ao::archive;

namespace {

constexpr qint64 limit = qint64{1024} * 1024;

enum class Numbers { Normal, Large };

struct File
{
    QByteArray name;
    QByteArray bytes;
    quint16 method = 8;
    quint16 flags = 0;
};

template<typename Number> QByteArray number(Number value)
{
    QByteArray bytes(sizeof(Number), '\0');
    qToLittleEndian(value, bytes.data());
    return bytes;
}

quint32 checksumOf(const QByteArray &bytes)
{
    constexpr quint32 polynomial = 0xEDB88320U;
    quint32 checksum = ~0U;
    for (const char byte : bytes) {
        checksum ^= static_cast<quint8>(byte);
        for (int bit = 0; bit < 8; ++bit) {
            checksum = (checksum & 1U) != 0 ? polynomial ^ (checksum >> 1U) : checksum >> 1U;
        }
    }
    return ~checksum;
}

// qCompress() puts a length and a zlib header before the data and a checksum after it.
QByteArray deflated(const QByteArray &bytes)
{
    if (bytes.isEmpty()) {
        return QByteArray::fromHex("0300");
    }
    constexpr qsizetype before = 6;
    constexpr qsizetype after = 4;
    return qCompress(bytes).sliced(before).chopped(after);
}

// An archive as other programs write it. With large numbers, all of them stand in the zip64 records.
QByteArray zip(const QList<File> &files, Numbers numbers = Numbers::Normal, const QByteArray &comment = {})
{
    constexpr quint16 version = 45;
    const bool isLarge = numbers == Numbers::Large;
    QByteArray body;
    QByteArray list;
    for (const File &file : files) {
        const QByteArray packed = file.method == 8 ? deflated(file.bytes) : file.bytes;
        const auto offset = static_cast<quint32>(body.size());
        const QByteArray common = number(version) + number(file.flags) + number(file.method) + number(quint32{0})
            + number(checksumOf(file.bytes));
        body += "PK\3\4" + common + number(static_cast<quint32>(packed.size()))
            + number(static_cast<quint32>(file.bytes.size())) + number(static_cast<quint16>(file.name.size()))
            + number(quint16{0}) + file.name + packed;
        const quint32 large = std::numeric_limits<quint32>::max();
        const QByteArray extra = isLarge
            ? number(quint16{1}) + number(quint16{24}) + number(static_cast<quint64>(file.bytes.size()))
                + number(static_cast<quint64>(packed.size())) + number(quint64{offset})
            : QByteArray();
        list += "PK\1\2" + number(version) + common + number(isLarge ? large : static_cast<quint32>(packed.size()))
            + number(isLarge ? large : static_cast<quint32>(file.bytes.size()))
            + number(static_cast<quint16>(file.name.size())) + number(static_cast<quint16>(extra.size()))
            + number(quint16{0}) + number(quint32{0}) + number(quint32{0}) + number(isLarge ? large : offset)
            + file.name + extra;
    }
    const auto count = static_cast<quint16>(files.size());
    QByteArray end;
    if (isLarge) {
        end = "PK\6\6" + number(quint64{44}) + number(version) + number(version) + number(quint64{0})
            + number(quint64{count}) + number(quint64{count}) + number(static_cast<quint64>(list.size()))
            + number(static_cast<quint64>(body.size())) + "PK\6\7" + number(quint32{0})
            + number(static_cast<quint64>(body.size() + list.size())) + number(quint32{1});
    }
    const quint16 shownCount = isLarge ? std::numeric_limits<quint16>::max() : count;
    const quint32 shownSize = isLarge ? std::numeric_limits<quint32>::max() : static_cast<quint32>(list.size());
    const quint32 shownOffset = isLarge ? std::numeric_limits<quint32>::max() : static_cast<quint32>(body.size());
    return body + list + end + "PK\5\6" + number(quint32{0}) + number(shownCount) + number(shownCount)
        + number(shownSize) + number(shownOffset) + number(static_cast<quint16>(comment.size())) + comment;
}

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
