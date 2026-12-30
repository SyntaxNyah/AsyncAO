// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/placement.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::ui::placeBeside;

namespace {

constexpr QRectF page(0, 0, 1000, 600);
constexpr QSizeF size(200, 40);

} // namespace

// Where the popup for selected words goes.
class PlacementTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void itFindsAPlace_data();
    void itFindsAPlace();
};

void PlacementTest::itFindsAPlace_data()
{
    QTest::addColumn<QRectF>("anchor");
    QTest::addColumn<QList<QRectF>>("avoided");
    QTest::addColumn<QPointF>("place");

    const QRectF middle(450, 300, 100, 30);
    QTest::newRow("above") << middle << QList<QRectF>() << QPointF(400, 250);
    QTest::newRow("below at the top") << QRectF(450, 10, 100, 30) << QList<QRectF>() << QPointF(400, 50);
    QTest::newRow("inside at the left") << QRectF(0, 300, 40, 30) << QList<QRectF>() << QPointF(0, 250);
    QTest::newRow("inside at the right") << QRectF(980, 300, 20, 30) << QList<QRectF>() << QPointF(800, 250);
    QTest::newRow("the stage above") << middle << QList<QRectF>{{0, 0, 1000, 290}} << QPointF(400, 340);
    QTest::newRow("far away does not matter") << middle << QList<QRectF>{{0, 0, 1000, 200}} << QPointF(400, 250);
    QTest::newRow("no room below") << QRectF(450, 560, 100, 30) << QList<QRectF>{{300, 0, 400, 550}}
                                   << QPointF(90, 510);
    QTest::newRow("over the bar and beside the stage")
        << middle << QList<QRectF>{{0, 0, 550, 280}, {0, 280, 1000, 320}} << QPointF(560, 230);
    QTest::newRow("on the stage") << middle << QList<QRectF>{{0, 100, 1000, 300}} << QPointF(400, 410);
    QTest::newRow("on a stage at the bottom") << middle << QList<QRectF>{{0, 250, 1000, 350}} << QPointF(400, 200);
    QTest::newRow("on a stage that is everywhere") << middle << QList<QRectF>{page} << QPointF(400, 250);
}

void PlacementTest::itFindsAPlace()
{
    QFETCH(QRectF, anchor);
    QFETCH(QList<QRectF>, avoided);
    QTEST(placeBeside(size, {.anchor = anchor, .page = page, .avoided = avoided, .distance = 10}), "place");
}

QTEST_GUILESS_MAIN(PlacementTest)

#include "tst_placement.moc"
