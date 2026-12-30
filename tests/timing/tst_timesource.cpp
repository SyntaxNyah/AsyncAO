// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "timing/timesource.h"

#include <QSignalSpy>
#include <QTest>

using namespace std::chrono_literals;
using ao::timing::Alarm;
using ao::timing::Clock;
using ao::timing::SteppedTime;
using ao::timing::TimeSource;

class TimeSourceTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theComputersTimeGoesOn()
    {
        Alarm alarm(TimeSource::ofComputer());
        const QSignalSpy rang(&alarm, &Alarm::rang);
        const auto start = TimeSource::ofComputer().now();
        alarm.start(20ms);
        QVERIFY(alarm.isActive());
        QTRY_COMPARE(rang.size(), 1);
        QVERIFY(!alarm.isActive());
        QVERIFY(TimeSource::ofComputer().now() - start >= 20ms);
    }

    void aSteppedTimeStandsStill()
    {
        SteppedTime time;
        Alarm alarm(time);
        const QSignalSpy rang(&alarm, &Alarm::rang);
        const auto start = time.now();
        alarm.start(5ms);
        constexpr int moment = 30;
        QTest::qWait(moment);
        QCOMPARE(time.now(), start);
        QCOMPARE(rang.size(), 0);
        time.moveTo(start + 4ms);
        QCOMPARE(rang.size(), 0);
        time.moveTo(start + 5ms);
        QCOMPARE(rang.size(), 1);
        // It never goes back.
        time.moveTo(start);
        QCOMPARE(time.now(), start + 5ms);
    }

    void alarmsRingAtTheirOwnTime()
    {
        SteppedTime time;
        const auto start = time.now();
        Alarm first(time);
        Alarm second(time);
        QStringList rang;
        const auto note = [&](const QString &name) {
            rang.append(
                name
                + QString::number(std::chrono::duration_cast<std::chrono::milliseconds>(time.now() - start).count()));
        };
        connect(&first, &Alarm::rang, this, [&] {
            note(QStringLiteral("a"));
            first.start(30ms);
        });
        connect(&second, &Alarm::rang, this, [&] { note(QStringLiteral("b")); });
        first.start(30ms);
        second.start(50ms);
        time.moveTo(start + 100ms);
        QCOMPARE(rang.join(u' '), QStringLiteral("a30 b50 a60 a90"));
        QCOMPARE(time.now(), start + 100ms);
    }

    void aStoppedAlarmDoesNotRing()
    {
        SteppedTime time;
        Alarm stopped(time);
        const QSignalSpy rang(&stopped, &Alarm::rang);
        stopped.start(10ms);
        stopped.stop();
        {
            Alarm gone(time);
            gone.start(10ms);
        }
        Alarm moved(time);
        const QSignalSpy movedRang(&moved, &Alarm::rang);
        moved.start(10ms);
        moved.start(40ms);
        time.moveTo(time.now() + 30ms);
        QCOMPARE(rang.size(), 0);
        QCOMPARE(movedRang.size(), 0);
    }
};

QTEST_GUILESS_MAIN(TimeSourceTest)

#include "tst_timesource.moc"
