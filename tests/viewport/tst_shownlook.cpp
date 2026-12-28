// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/shownlook.h"

#include <QTest>

#include <algorithm>
#include <cmath>

using namespace Qt::StringLiterals;
using namespace ao::viewport;
using ao::images::Time;
using ao::look::Glitch;
using ao::look::Look;
using ao::look::readLook;

namespace {

constexpr QSizeF stage(256, 192);
constexpr QRectF place(100, 50, 60, 100);
constexpr int fiveSeconds = 5000;
constexpr int step = 10;

QPointF movedAt(const Look &look, int time)
{
    return areaWithLook(look, place, Time(time), stage).center() - place.center();
}

} // namespace

// What the looks of characters do over time.
class ShownLookTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void movementsStayNearTheirPlace_data();
    void movementsStayNearTheirPlace();
    void aPathGoesThroughItsPoints();
    void aCharacterTurns();
    void aRainbowGoesThroughTheColors();
    void glitchesDrawTheColorsApart_data();
    void glitchesDrawTheColorsApart();
    void aTornPictureIsStillWhole();
    void nothingMovesAtRest();
};

void ShownLookTest::movementsStayNearTheirPlace_data()
{
    QTest::addColumn<Look>("look");
    QTest::newRow("orbit") << readLook(u"motion=orbit"_s);
    QTest::newRow("bounce") << readLook(u"motion=bounce"_s);
    QTest::newRow("sway") << readLook(u"motion=sway"_s);
    QTest::newRow("drift") << readLook(u"motion=drift"_s);
    QTest::newRow("shake") << readLook(u"motion=shake"_s);
    QTest::newRow("spiral") << readLook(u"motion=spiral"_s);
    QTest::newRow("pendulum") << readLook(u"motion=pendulum"_s);
    QTest::newRow("wobble") << readLook(u"wobble"_s);
}

void ShownLookTest::movementsStayNearTheirPlace()
{
    QFETCH(Look, look);
    double farthest = 0;
    for (int time = 0; time < fiveSeconds; time += step) {
        QCOMPARE(areaWithLook(look, place, Time(time), stage).size(), place.size());
        const QPointF moved = movedAt(look, time);
        farthest = std::max(farthest, std::hypot(moved.x(), moved.y()));
    }
    // It can be seen, and the character stays on the stage.
    QCOMPARE_GT(farthest, stage.width() / 50);
    QCOMPARE_LT(farthest, stage.width() / 5);
}

void ShownLookTest::aPathGoesThroughItsPoints()
{
    // Each point has a fourth of the time.
    Look look;
    look.path = {{0, 0}, {4, 0}, {4, 4}, {0, 4}};
    const double corner = stage.width() / 7 / 2;

    QCOMPARE(movedAt(look, 0), QPointF(0, 0));
    QCOMPARE(movedAt(look, 875), QPointF(corner, 0));
    QCOMPARE(movedAt(look, 1750), QPointF(corner, corner));
    QCOMPARE(movedAt(look, 2625), QPointF(0, corner));
    // Then it begins again.
    QCOMPARE(movedAt(look, 3500), QPointF(0, 0));
}

void ShownLookTest::aCharacterTurns()
{
    const Look look = readLook(u"rotate=30;spin"_s);
    QCOMPARE(lookAt(look, Time(0), stage).angle, 30.0);
    QCOMPARE(lookAt(look, Time(1000), stage).angle, 120.0);
    QCOMPARE(lookAt(look, Time(3500), stage).angle, 345.0);
    QCOMPARE(lookAt(look, Time(4000), stage).angle, 30.0);
}

void ShownLookTest::aRainbowGoesThroughTheColors()
{
    const auto colorAt = [](int time) {
        return lookAt(readLook(u"rainbow;opacity=50"_s), Time(time), stage).copies.constFirst().color;
    };
    QCOMPARE(colorAt(0).x(), 1.0F);
    QCOMPARE_LT(colorAt(0).y(), 0.5F);
    // Green a third of the way later.
    QCOMPARE_GT(colorAt(878).y(), 0.99F);
    QCOMPARE_LT(colorAt(878).x(), 0.5F);
    QCOMPARE(colorAt(878).w(), 0.5F);
}

void ShownLookTest::glitchesDrawTheColorsApart_data()
{
    QTest::addColumn<Glitch>("glitch");
    QTest::addColumn<int>("ghosts");
    QTest::newRow("classic") << Glitch::Classic << 2;
    QTest::newRow("heavy") << Glitch::Heavy << 2;
    QTest::newRow("static") << Glitch::Static << 2;
    QTest::newRow("echo") << Glitch::Echo << 4;
}

void ShownLookTest::glitchesDrawTheColorsApart()
{
    QFETCH(Glitch, glitch);
    QFETCH(int, ghosts);
    Look look;
    look.glitch = glitch;
    bool jumps = false;
    for (int time = 0; time < fiveSeconds; time += step) {
        const QList<Copy> copies = lookAt(look, Time(time), stage).copies;
        QCOMPARE(copies.size(), ghosts + 1);
        for (const Copy &copy : copies) {
            QVERIFY(copy.color.w() > 0 && copy.color.w() <= 1);
        }
        // Red goes to the left and blue to the right.
        const Copy &red = copies.at(copies.size() - 2);
        const Copy &blue = copies.constLast();
        QVERIFY(red.moved.x() < 0 && red.color.x() > red.color.z());
        QVERIFY(blue.moved.x() > 0 && blue.color.z() > blue.color.x());
        jumps = jumps || movedAt(look, time).x() != 0;
    }
    QVERIFY(jumps);
}

void ShownLookTest::aTornPictureIsStillWhole()
{
    const Look look = readLook(u"glitch=torn"_s);
    // Torn at first, and whole again for most of the time.
    const QList<Copy> torn = lookAt(look, Time(50), stage).copies;
    constexpr int bands = 8;
    QCOMPARE(torn.size(), bands + 2);
    double end = 0;
    for (const Copy &band : torn.first(bands)) {
        QCOMPARE(band.top, end);
        end = band.bottom;
    }
    QCOMPARE(end, 1.0);
    QVERIFY(std::ranges::any_of(torn.first(bands), [](const Copy &band) { return band.moved.x() != 0; }));
    QCOMPARE(lookAt(look, Time(500), stage).copies.size(), 3);
}

void ShownLookTest::nothingMovesAtRest()
{
    const Look all = readLook(u"rainbow;wobble;spin;shadow;motion=orbit;glitch=static;rotate=10"_s);
    const Look rest = ao::look::atRest(all);

    QVERIFY(!rest.moves());
    // What stands still is kept.
    QCOMPARE(rest.rotation, 10);
    QVERIFY(rest.hasShadow);
    QCOMPARE(lookAt(rest, Time(0), stage), lookAt(rest, Time(1234), stage));
    QCOMPARE(movedAt(rest, 1234), QPointF());
}

QTEST_APPLESS_MAIN(ShownLookTest)
#include "tst_shownlook.moc"
