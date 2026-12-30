// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/decoder.h"

#include <QImageReader>
#include <QLoggingCategory>
#include <QRandomGenerator>
#include <QScopeGuard>
#include <QSemaphore>
#include <QTest>
#include <QThreadPool>
#include <QtEndian>

using namespace Qt::StringLiterals;
using namespace ao::images;

namespace {

// Pictures of 4 by 4 pixels. The animated PNG is red; then half see-through green lies over its top left quarter, which
// is cleared after that; the last two frames look the same. Its delays are 20, 30, 40 and 50 hundredths of a second: in
// the first file with the denominator 0, which stands for 100, and in the second one, which plays twice, with 100.
constexpr const char *loopingApng
    = "89504e470d0a1a0a0000000d4948445200000004000000040806000000a9f19e7e000000086163544c00000004000000007ccd66d0"
      "0000001a6663544c0000000000000004000000040000000000000000001400000000f2e59ec50000001249444154789c63f8cfc0f0"
      "1f1933902e00003c401fe1e08177b40000001a6663544c0000000100000002000000020000000000000000001e00000101f21cb286"
      "000000146664415400000002789c6360f8cfd000c630060034ec05fdf9f1c5340000001a6663544c00000003000000010000000100"
      "0000030000000300280000000132d18d44000000116664415400000004789c63606060600000000500014e38a08f0000001a666354"
      "4c0000000500000001000000010000000300000003003200000001f54b701d000000116664415400000006789c6360606060000000"
      "050001af5664220000000049454e44ae426082";
constexpr const char *twiceApng
    = "89504e470d0a1a0a0000000d4948445200000004000000040806000000a9f19e7e000000086163544c000000040000000292c307fc"
      "0000001a6663544c0000000000000004000000040000000000000000001400640000bd3bfd390000001249444154789c63f8cfc0f0"
      "1f1933902e00003c401fe1e08177b40000001a6663544c0000000100000002000000020000000000000000001e00640101bdc2d17a"
      "000000146664415400000002789c6360f8cfd000c630060034ec05fdf9f1c5340000001a6663544c00000003000000010000000100"
      "000003000000030028006400017d0feeb8000000116664415400000004789c63606060600000000500014e38a08f0000001a666354"
      "4c0000000500000001000000010000000300000003003200640001ba9513e1000000116664415400000006789c6360606060000000"
      "050001af5664220000000049454e44ae426082";
constexpr const char *stillPng
    = "89504e470d0a1a0a0000000d4948445200000004000000040806000000a9f19e7e0000001149444154789c6360f8cfd08082491700"
      "002a4917f119743f4c0000000049454e44ae426082";
constexpr const char *movingWebp
    = "524946468400000057454250565038580a00000012000000030000030000414e494d06000000000000000000414e4d462800000000"
      "0000000000030000030000c80000025650384c0f0000002f03c000000710fd8ffe0722a2ff0100414e4d4628000000000000000000"
      "0300000300002c0100025650384c0f0000002f03c0001007d0ff88020622a2ff0100";

const QColor red(255, 0, 0);

QByteArray bytes(const char *hex)
{
    return QByteArray::fromHex(hex);
}

// Its header with another size; the checksum fits.
QByteArray withSize(QByteArray png, quint32 side)
{
    constexpr qsizetype headerName = 12;
    constexpr qsizetype headerSize = 17;
    constexpr quint32 polynomial = 0xEDB88320U;
    QByteArray number(sizeof side, '\0');
    qToBigEndian(side, number.data());
    png.replace(headerName + number.size(), number.size() * 2, QByteArray(number + number));
    quint32 checksum = ~0U;
    for (const char byte : png.sliced(headerName, headerSize)) {
        checksum ^= static_cast<quint8>(byte);
        for (int bit = 0; bit < 8; ++bit) {
            checksum = (checksum & 1U) != 0 ? polynomial ^ (checksum >> 1U) : checksum >> 1U;
        }
    }
    qToBigEndian(~checksum, number.data());
    return png.replace(headerName + headerSize, number.size(), number);
}

} // namespace

// Pictures from files: every format, frame after frame, and files that are not what they claim to be.
class DecoderTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase();

    void animatedPngsPlayAsWritten_data();
    void animatedPngsPlayAsWritten();
    void framesThatLookTheSameShareAnImage();
    void opaquePicturesNeedNoBlending();
    void webpAnimates();
    void everyFrameIsAResultOfItsOwn();
    void aCancelledPictureStops();
    void picturesAreDecodedAtTheSameTime();
    void aPictureThatClaimsToBeHugeIsRefused_data();
    void aPictureThatClaimsToBeHugeIsRefused();
    void otherFilesAreRefused_data();
    void otherFilesAreRefused();
    void damagedFilesDoNoHarm_data();
    void damagedFilesDoNoHarm();
};

void DecoderTest::initTestCase()
{
    // Damaged pictures are reported by the libraries, too.
    QLoggingCategory::setFilterRules(u"qt.gui.imageio*=false"_s);
}

void DecoderTest::animatedPngsPlayAsWritten_data()
{
    QTest::addColumn<QByteArray>("file");
    QTest::addColumn<bool>("isForEver");

    QTest::newRow("for ever, delays over 0") << bytes(loopingApng) << true;
    QTest::newRow("twice") << bytes(twiceApng) << false;
}

void DecoderTest::animatedPngsPlayAsWritten()
{
    QFETCH(const QByteArray, file);
    QFETCH(const bool, isForEver);

    const auto animation = decodeNow(file);

    QVERIFY(animation.has_value());
    QCOMPARE(animation->size(), 4);
    QCOMPARE(animation->image(0).pixelColor(0, 0), red);
    const QColor blended = animation->image(1).pixelColor(0, 0);
    QCOMPARE(blended.alpha(), 255);
    QVERIFY(qAbs(blended.red() - 127) <= 1 && qAbs(blended.green() - 128) <= 1);
    QCOMPARE(animation->image(1).pixelColor(3, 3), red);
    QCOMPARE(animation->image(2).pixelColor(1, 1).alpha(), 0);
    QCOMPARE(animation->image(2).pixelColor(2, 2), red);
    QCOMPARE(animation->nextChangeAfter(Time(0)), Time(200));
    QCOMPARE(animation->nextChangeAfter(Time(200)), Time(500));
    // The two last frames look the same, so the next change is the start of the second play.
    QCOMPARE(animation->nextChangeAfter(Time(500)), Time(1400));
    QCOMPARE(animation->nextChangeAfter(Time(1900)).has_value(), isForEver);
}

void DecoderTest::framesThatLookTheSameShareAnImage()
{
    const auto animation = decodeNow(bytes(loopingApng));

    QVERIFY(animation.has_value());
    QCOMPARE(animation->image(3).cacheKey(), animation->image(2).cacheKey());
    QVERIFY(animation->image(2).cacheKey() != animation->image(1).cacheKey());
}

void DecoderTest::opaquePicturesNeedNoBlending()
{
    const auto moving = decodeNow(bytes(loopingApng));
    const auto still = decodeNow(bytes(stillPng));

    QVERIFY(moving.has_value() && still.has_value());
    QVERIFY(!moving->image(0).hasAlphaChannel());
    QCOMPARE(moving->image(2).format(), QImage::Format_ARGB32_Premultiplied);
    QCOMPARE(still->image(0).format(), QImage::Format_ARGB32_Premultiplied);
    QCOMPARE(still->size(), 1);
}

void DecoderTest::webpAnimates()
{
    const auto animation = decodeNow(bytes(movingWebp));

    QVERIFY(animation.has_value());
    QCOMPARE(animation->size(), 2);
    QCOMPARE(animation->nextChangeAfter(Time(0)), Time(200));
    QCOMPARE(animation->nextChangeAfter(Time(200)), Time(500));
}

void DecoderTest::everyFrameIsAResultOfItsOwn()
{
    QThreadPool pool;

    const QList<Decoded> all = decode(pool, bytes(loopingApng)).results();

    QCOMPARE(all.size(), 5);
    QVERIFY(all.constFirst().has_value());
    QCOMPARE(std::get<Frame>(*all.constFirst()).image.pixelColor(0, 0), red);
    QVERIFY(all.constLast().has_value());
    QCOMPARE(std::get<End>(*all.constLast()).plays, 0);
}

void DecoderTest::aCancelledPictureStops()
{
    QThreadPool pool;
    pool.setMaxThreadCount(1);
    QSemaphore mayGoOn;
    pool.start([&mayGoOn] { mayGoOn.acquire(); });
    QFuture<Decoded> future = decode(pool, bytes(loopingApng));

    future.cancel();
    mayGoOn.release();
    pool.waitForDone();

    QVERIFY(future.isCanceled());
    QCOMPARE(future.resultCount(), 0);
}

void DecoderTest::picturesAreDecodedAtTheSameTime()
{
    constexpr int pictures = 200;
    QThreadPool pool;
    QList<QFuture<Decoded>> futures;
    for (int i = 0; i < pictures; ++i) {
        futures.append(decode(pool, bytes(i % 2 == 0 ? loopingApng : movingWebp)));
    }

    for (int i = 0; i < pictures; ++i) {
        const QList<Decoded> results = futures.at(i).results();
        QCOMPARE(results.size(), i % 2 == 0 ? 5 : 3);
        QVERIFY(std::holds_alternative<End>(*results.constLast()));
    }
}

void DecoderTest::aPictureThatClaimsToBeHugeIsRefused_data()
{
    QTest::addColumn<QByteArray>("file");

    constexpr quint32 hugeSide = 900000;
    QTest::newRow("animated PNG") << withSize(bytes(loopingApng), hugeSide);
    QTest::newRow("PNG") << withSize(bytes(stillPng), hugeSide);
}

void DecoderTest::aPictureThatClaimsToBeHugeIsRefused()
{
    QFETCH(const QByteArray, file);

    QVERIFY(!decodeNow(file).has_value());
}

void DecoderTest::otherFilesAreRefused_data()
{
    QTest::addColumn<QByteArray>("file");

    QTest::newRow("nothing") << QByteArray();
    QTest::newRow("a page") << "<html>404</html>"_ba;
    QTest::newRow("SVG") << R"(<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"/>)"_ba;
    QTest::newRow("only a signature") << bytes(stillPng).first(8);
}

void DecoderTest::otherFilesAreRefused()
{
    QFETCH(const QByteArray, file);

    const auto animation = decodeNow(file);

    QVERIFY(!animation.has_value());
    QVERIFY(!animation.error().isEmpty());
}

void DecoderTest::damagedFilesDoNoHarm_data()
{
    QTest::addColumn<QByteArray>("file");

    QTest::newRow("animated PNG") << bytes(loopingApng);
    QTest::newRow("PNG") << bytes(stillPng);
    QTest::newRow("WebP") << bytes(movingWebp);
}

// Every length, and random bytes in random places. The sanitizers watch in their build.
void DecoderTest::damagedFilesDoNoHarm()
{
    QFETCH(const QByteArray, file);
    constexpr int rounds = 2000;
    constexpr int mostChanges = 4;
    constexpr quint32 seed = 20261223;
    const int limit = QImageReader::allocationLimit();
    const auto restore = qScopeGuard([limit] { QImageReader::setAllocationLimit(limit); });
    QImageReader::setAllocationLimit(1);

    // Whatever comes out, it is a picture or an error.
    const auto isAnswered = [](const std::expected<Animation, QString> &result) {
        return result.has_value() ? !result->isEmpty() : !result.error().isEmpty();
    };
    for (qsizetype length = 0; length < file.size(); ++length) {
        QVERIFY(isAnswered(decodeNow(file.first(length))));
    }
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QByteArray damaged = file;
        const int changes = random.bounded(1, mostChanges + 1);
        for (int change = 0; change < changes; ++change) {
            damaged[random.bounded(damaged.size())] = static_cast<char>(random.bounded(256));
        }
        QVERIFY(isAnswered(decodeNow(damaged)));
    }
}

QTEST_GUILESS_MAIN(DecoderTest)

#include "tst_decoder.moc"
