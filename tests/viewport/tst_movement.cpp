// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/layer.h"
#include "viewport/movement.h"

#include <QTest>

using namespace ao::viewport;
using ao::images::Time;

// Layers that slide or shake.
class MovementTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void aSlideGoesFromOnePlaceToTheOther();
    void aShakeEndsWhereItBegan();
    void theViewportKnowsWhenToDraw();
};

void MovementTest::aSlideGoesFromOnePlaceToTheOther()
{
    const Slide slide{.from = {-1, 0}, .start = Time(100), .length = Time(200)};
    QCOMPARE(slidTo(slide, {1, 0.5}, Time(0)), QPointF(-1, 0));
    QCOMPARE(slidTo(slide, {1, 0.5}, Time(100)), QPointF(-1, 0));
    QCOMPARE(slidTo(slide, {1, 0.5}, Time(200)), QPointF(0, 0.25));
    QCOMPARE(slidTo(slide, {1, 0.5}, Time(300)), QPointF(1, 0.5));
    // Slowly at first.
    QVERIFY(slidTo(slide, {1, 0}, Time(120)).x() < -0.95);
    QCOMPARE(slidTo({.from = {-1, 0}, .start = Time(0), .length = Time(0)}, {1, 0}, Time(0)), QPointF(1, 0));
}

void MovementTest::aShakeEndsWhereItBegan()
{
    const Shake shake = randomShake(Time(50));
    QCOMPARE(lengthOf(shake), Time(300));
    QCOMPARE(joltAt(shake, Time(49)), QPointF());
    QCOMPARE(joltAt(shake, Time(350)), QPointF());
    QVERIFY(joltAt(shake, Time(349.9)).manhattanLength() < 0.002);
    bool moves = false;
    for (int time = 50; time < 350; time += 5) {
        const QPointF jolt = joltAt(shake, Time(time));
        QVERIFY(std::abs(jolt.x()) <= 7.0 / 192 && std::abs(jolt.y()) <= 7.0 / 192);
        moves = moves || !jolt.isNull();
    }
    QVERIFY(moves);
}

void MovementTest::theViewportKnowsWhenToDraw()
{
    QImage image(4, 4, QImage::Format_ARGB32_Premultiplied);
    image.fill(Qt::white);
    Layer layer;
    layer.picture.append({.image = image, .duration = Time(0), .visible = image.rect(), .changed = {}});
    layer.picture.finish(0);
    QVERIFY(!nextMovementAfter(layer, Time(0)));
    layer.offset = {0.5, 0};
    layer.slide = Slide{.from = {}, .start = Time(100), .length = Time(200)};
    QCOMPARE(nextMovementAfter(layer, Time(0)), Time(100));
    QCOMPARE(nextMovementAfter(layer, Time(100)), Time(116));
    QVERIFY(!nextMovementAfter(layer, Time(300)));
    QCOMPARE(shownAt(layer, Time(0), QSizeF(100, 100)).place, QRectF(0, 0, 100, 100));
    QCOMPARE(shownAt(layer, Time(300), QSizeF(100, 100)).place, QRectF(50, 0, 100, 100));
}

QTEST_GUILESS_MAIN(MovementTest)

#include "tst_movement.moc"
