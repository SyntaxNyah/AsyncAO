// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/animation.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::images;

namespace {

QImage picture()
{
    QImage image(1, 1, QImage::Format_RGB32);
    image.fill(Qt::black);
    return image;
}

constexpr double never = -1;

} // namespace

// Which frame of a picture shows when, and when the next one has to be drawn.
class AnimationTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void framesFollowTheTime_data();
    void framesFollowTheTime();
    void theLastFrameStaysUntilTheNextIsDecoded();
    void framesThatLookTheSameAreNoChange_data();
    void framesThatLookTheSameAreNoChange();
    void aStillPictureNeverChanges();
};

void AnimationTest::framesFollowTheTime_data()
{
    QTest::addColumn<int>("plays");
    QTest::addColumn<double>("time");
    QTest::addColumn<int>("frame");
    QTest::addColumn<double>("nextChange");

    // Three frames that end after 10, 30 and 60 ms.
    QTest::newRow("start") << 0 << 0.0 << 0 << 10.0;
    QTest::newRow("end of a frame") << 0 << 10.0 << 1 << 30.0;
    QTest::newRow("last frame") << 0 << 45.0 << 2 << 60.0;
    QTest::newRow("second play") << 0 << 61.0 << 0 << 70.0;
    QTest::newRow("much later") << 0 << 6015.0 << 1 << 6030.0;
    QTest::newRow("before the last frame") << 2 << 75.0 << 1 << 90.0;
    QTest::newRow("last frame of all") << 2 << 95.0 << 2 << never;
    QTest::newRow("after the end") << 2 << 500.0 << 2 << never;
}

void AnimationTest::framesFollowTheTime()
{
    QFETCH(const int, plays);
    QFETCH(const double, time);
    QFETCH(const int, frame);
    QFETCH(const double, nextChange);
    Animation animation;
    animation.append({.image = picture(), .duration = Time(10)});
    animation.append({.image = picture(), .duration = Time(20)});
    animation.append({.image = picture(), .duration = Time(30)});
    animation.finish(plays);

    QCOMPARE(animation.frameAt(Time(time)), frame);
    QCOMPARE(animation.nextChangeAfter(Time(time)).value_or(Time(never)).count(), nextChange);
}

void AnimationTest::theLastFrameStaysUntilTheNextIsDecoded()
{
    Animation animation;
    animation.append({.image = picture(), .duration = Time(10)});
    animation.append({.image = picture(), .duration = Time(10)});

    QCOMPARE(animation.nextChangeAfter(Time(5)), Time(10));
    QCOMPARE(animation.frameAt(Time(35)), 1);
    QVERIFY(!animation.nextChangeAfter(Time(35)));

    animation.append({.image = picture(), .duration = Time(30)});
    QCOMPARE(animation.frameAt(Time(35)), 2);
    // It cannot start again before it is known whether another frame follows.
    QVERIFY(!animation.nextChangeAfter(Time(35)));

    animation.finish(0);
    QCOMPARE(animation.nextChangeAfter(Time(35)), Time(50));
}

void AnimationTest::framesThatLookTheSameAreNoChange_data()
{
    QTest::addColumn<QString>("looks");
    QTest::addColumn<int>("plays");
    QTest::addColumn<double>("time");
    QTest::addColumn<double>("nextChange");

    // One letter for each frame of 10 ms; the same letter is the same image.
    QTest::newRow("held in the middle") << u"abbbc"_s << 0 << 12.0 << 40.0;
    QTest::newRow("held over the end") << u"abca"_s << 0 << 31.0 << 50.0;
    QTest::newRow("held to the end of all") << u"abb"_s << 1 << 12.0 << never;
    QTest::newRow("held over the end of the last play") << u"aba"_s << 2 << 52.0 << never;
    QTest::newRow("all the same") << u"aaa"_s << 0 << 5.0 << never;
}

void AnimationTest::framesThatLookTheSameAreNoChange()
{
    QFETCH(const QString, looks);
    QFETCH(const int, plays);
    QFETCH(const double, time);
    QFETCH(const double, nextChange);
    QHash<QChar, QImage> images;
    Animation animation;
    for (const QChar look : looks) {
        if (!images.contains(look)) {
            images.insert(look, picture());
        }
        animation.append({.image = images.value(look), .duration = Time(10)});
    }
    animation.finish(plays);

    QCOMPARE(animation.nextChangeAfter(Time(time)).value_or(Time(never)).count(), nextChange);
}

void AnimationTest::aStillPictureNeverChanges()
{
    Animation animation;
    animation.append({.image = picture(), .duration = Time(100)});
    animation.finish(0);

    QCOMPARE(animation.frameAt(Time(12345)), 0);
    QVERIFY(!animation.nextChangeAfter(Time(12345)));
}

QTEST_GUILESS_MAIN(AnimationTest)

#include "tst_animation.moc"
