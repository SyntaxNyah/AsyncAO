// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/looppoints.h"

#include <QRandomGenerator>
#include <QTest>

using namespace ao::audio;

class TestLoopPoints : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void reads_data()
    {
        QTest::addColumn<QByteArray>("text");
        QTest::addColumn<LoopPoint>("start");
        QTest::addColumn<LoopPoint>("end");
        const auto samples = [](double count) { return LoopPoint{.samples = count}; };
        const auto seconds = [](double count) { return LoopPoint{.seconds = count}; };
        QTest::newRow("samples") << QByteArray("loop_start=100\nloop_end=900\n") << samples(100) << samples(900);
        QTest::newRow("length") << QByteArray("loop_start = 100\r\nloop_length = 900\r\n") << samples(100)
                                << samples(1000);
        QTest::newRow("length before the start")
            << QByteArray("loop_length=100\nloop_start=50") << samples(50) << samples(100);
        QTest::newRow("seconds") << QByteArray("seconds=true\nloop_start=1.5\nloop_end=9.25") << seconds(1.5)
                                 << seconds(9.25);
        QTest::newRow("length in seconds")
            << QByteArray("seconds=true\nloop_start=1.5\nloop_length=2") << seconds(1.5) << seconds(3.5);
        QTest::newRow("seconds from the second line on")
            << QByteArray("loop_start=44100\nseconds=true\nloop_end=9") << samples(44100) << seconds(9);
        QTest::newRow("length in another unit") << QByteArray("loop_start=44100\nseconds=true\nloop_length=9")
                                                << samples(44100) << LoopPoint{.samples = 44100, .seconds = 9};
        QTest::newRow("only true turns to seconds")
            << QByteArray("seconds=True\nseconds=1\nloop_start=5") << samples(5) << samples(0);
        QTest::newRow("samples are whole") << QByteArray("loop_start=5.5\nloop_end=-3") << samples(0) << samples(0);
        QTest::newRow("no numbers") << QByteArray("seconds=true\nloop_start=x\nloop_end=nan") << samples(0)
                                    << samples(0);
        QTest::newRow("too large") << QByteArray("seconds=true\nloop_end=1e300") << samples(0) << samples(0);
        QTest::newRow("empty") << QByteArray() << samples(0) << samples(0);
    }

    void reads()
    {
        QFETCH(const QByteArray, text);
        QFETCH(const LoopPoint, start);
        QFETCH(const LoopPoint, end);
        const LoopPoints points = readLoopPoints(text);
        QCOMPARE(points.start, start);
        QCOMPARE(points.end, end);
    }

    void survivesAnything()
    {
        constexpr int tries = 20000;
        constexpr quint32 seed = 7;
        constexpr int longest = 40;
        const QByteArray letters = "loop_startendlengthseconds=true\n\r 0123456789.e-+\0\xff";
        QRandomGenerator random(seed);
        for (int i = 0; i < tries; ++i) {
            QByteArray text = "loop_start=";
            for (int n = random.bounded(longest); n > 0; --n) {
                text += letters.at(random.bounded(letters.size()));
            }
            const LoopPoints points = readLoopPoints(text);
            QVERIFY(points.start.samples >= 0 && points.start.seconds >= 0);
        }
    }
};

QTEST_GUILESS_MAIN(TestLoopPoints)
#include "tst_looppoints.moc"
