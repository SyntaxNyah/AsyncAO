// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/areas.h"

#include <QRandomGenerator>
#include <QTest>

using namespace ao::images;

namespace {

constexpr QSize size(9, 7);

QImage emptyPicture()
{
    QImage image(size, QImage::Format_ARGB32_Premultiplied);
    image.fill(Qt::transparent);
    return image;
}

} // namespace

class AreasTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theyHoldEveryPixelThatCounts();
    void nothingToSeeOrNoChangeIsEmpty();
    void solidPicturesAreSeenWhole();
    void anotherSizeChangesEverything();
};

void AreasTest::theyHoldEveryPixelThatCounts()
{
    constexpr int rounds = 200;
    constexpr int mostDots = 4;
    QRandomGenerator random(1);
    for (int round = 0; round < rounds; ++round) {
        const QImage empty = emptyPicture();
        QImage dotted = empty;
        QRect expected;
        for (int dots = random.bounded(1, mostDots); dots > 0; --dots) {
            const QPoint dot(random.bounded(size.width()), random.bounded(size.height()));
            dotted.setPixelColor(dot, QColor(0, 0, 0, 1));
            expected |= QRect(dot, QSize(1, 1));
        }
        QCOMPARE(visibleArea(dotted), expected);
        QCOMPARE(changedArea(empty, dotted), expected);
        QCOMPARE(changedArea(dotted, empty), expected);
    }
}

void AreasTest::nothingToSeeOrNoChangeIsEmpty()
{
    QVERIFY(visibleArea(emptyPicture()).isEmpty());
    QVERIFY(changedArea(emptyPicture(), emptyPicture()).isEmpty());
}

void AreasTest::solidPicturesAreSeenWhole()
{
    QImage solid(size, QImage::Format_RGB32);
    solid.fill(Qt::black);
    QCOMPARE(visibleArea(solid), solid.rect());
}

void AreasTest::anotherSizeChangesEverything()
{
    QCOMPARE(changedArea(QImage(), emptyPicture()), QRect(QPoint(), size));
}

QTEST_GUILESS_MAIN(AreasTest)

#include "tst_areas.moc"
