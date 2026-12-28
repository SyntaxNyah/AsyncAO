// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/areas.h"
#include "viewport/scene.h"

#include <QTest>

using namespace ao::viewport;
using ao::images::Animation;
using ao::images::Time;

namespace {

constexpr QSize stage(200, 100);
constexpr QSize pictureSize(100, 100);
constexpr Time frameTime(1000);
constexpr qint64 enoughBytes = 100000000;

// A picture with one see-through frame for each rectangle, in which only that is painted.
Animation moving(const QList<QRect> &painted)
{
    Animation animation;
    QImage last;
    for (const QRect &part : painted) {
        QImage image(pictureSize, QImage::Format_ARGB32_Premultiplied);
        image.fill(Qt::transparent);
        for (int y = part.top(); y <= part.bottom(); ++y) {
            for (int x = part.left(); x <= part.right(); ++x) {
                image.setPixelColor(x, y, Qt::red);
            }
        }
        animation.append({.image = image,
                          .duration = frameTime,
                          .visible = ao::images::visibleArea(image),
                          .changed = ao::images::changedArea(last, image)});
        last = image;
    }
    animation.finish(0);
    return animation;
}

Animation solid()
{
    QImage image(stage, QImage::Format_RGB32);
    image.fill(Qt::blue);
    Animation animation;
    animation.append({.image = image, .duration = frameTime, .visible = image.rect(), .changed = image.rect()});
    animation.finish(0);
    return animation;
}

ShownLayer show(const Layer &layer, int frame = 0)
{
    return shownAt(layer, layer.start + (frameTime * frame), stage);
}

} // namespace

// What of the scene is drawn again, and which frames are copied to the graphics card in advance.
class SceneTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void layersLieWhereAo2PutsThem();
    void aNewFrameRedrawsOnlyWhatDiffers();
    void movedLayersRedrawBothPlaces();
    void areasThatOverlapAreJoined();
    void coveredLayersAreLeftOut();
    void framesAreWantedInTheOrderTheyShow();
    void noMoreFramesAreWantedThanFit();
};

void SceneTest::layersLieWhereAo2PutsThem()
{
    Layer layer{.picture = moving({QRect(0, 0, 10, 10)}), .offset = QPointF(0.25, -0.1)};
    QCOMPARE(show(layer).place, QRectF(100, -10, 100, 100));
    QCOMPARE(show(layer).unturnedAreaOf(QRectF(0, 0, 10, 10)), QRectF(100, -10, 10, 10));
    layer.isMirrored = true;
    QCOMPARE(show(layer).unturnedAreaOf(QRectF(0, 0, 10, 10)), QRectF(190, -10, 10, 10));
    layer.fit = Fit::Stretch;
    layer.offset = {};
    QCOMPARE(show(layer).place, QRectF(QPointF(), stage));
}

void SceneTest::aNewFrameRedrawsOnlyWhatDiffers()
{
    // The picture begins at 50, and one pixel around the change is drawn as well.
    const Layer layer{.picture = moving({QRect(10, 10, 60, 60), QRect(10, 10, 60, 65), QRect(10, 10, 60, 60)})};
    QCOMPARE(changedAreas({show(layer, 0)}, {show(layer, 1)}, stage), QList{QRect(59, 69, 62, 7)});
    QCOMPARE(changedAreas({show(layer, 1)}, {show(layer, 0)}, stage), QList{QRect(59, 69, 62, 7)});
    QVERIFY(changedAreas({show(layer, 1)}, {show(layer, 1)}, stage).isEmpty());
}

void SceneTest::movedLayersRedrawBothPlaces()
{
    Layer layer{.picture = moving({QRect(40, 40, 10, 10)})};
    const ShownLayer before = show(layer);
    layer.offset = QPointF(0.25, 0);
    const QList<QRect> areas = changedAreas({before}, {show(layer)}, stage);
    QCOMPARE(areas, (QList{QRect(89, 39, 12, 12), QRect(139, 39, 12, 12)}));
    QCOMPARE(changedAreas({before}, {}, stage), QList{QRect(89, 39, 12, 12)});
}

void SceneTest::areasThatOverlapAreJoined()
{
    const Layer first{.picture = moving({QRect(0, 0, 10, 10)})};
    const Layer second{.picture = moving({QRect(30, 0, 10, 10)})};
    // Overlaps both of the others.
    const Layer third{.picture = moving({QRect(5, 0, 30, 10)})};
    QCOMPARE(changedAreas({}, {show(first), show(second)}, stage).size(), 2);
    QCOMPARE(changedAreas({}, {show(first), show(second), show(third)}, stage), QList{QRect(49, 0, 42, 11)});
}

void SceneTest::coveredLayersAreLeftOut()
{
    const ShownLayer cover = show({.picture = solid(), .fit = Fit::Stretch});
    const ShownLayer person = show({.picture = moving({QRect(0, 0, 100, 100)})});
    const QRect area(10, 10, 20, 20);
    QCOMPARE(hindmostSeen({person, cover, person}, area), 1);
    QCOMPARE(hindmostSeen({person, person}, area), -1);
    ShownLayer aside = cover;
    aside.place.translate(15, 0);
    QCOMPARE(hindmostSeen({cover, aside}, area), 0);
}

void SceneTest::framesAreWantedInTheOrderTheyShow()
{
    const QRect part(0, 0, 10, 10);
    const QRect other(0, 0, 20, 20);
    const ShownLayer first = show({.picture = moving({part, other, part})}, 1);
    const ShownLayer second = show({.picture = moving({part, other})});
    const ShownLayer next = show({.picture = moving({part, other})});
    const QList<WantedFrame> wanted = wantedFrames({first, second}, {next}, enoughBytes);
    QList<qint64> keys;
    for (const WantedFrame &frame : wanted) {
        keys.append(frame.image.cacheKey());
    }
    QCOMPARE(
        keys,
        (QList{first.picture.image(1).cacheKey(), second.picture.image(0).cacheKey(), first.picture.image(2).cacheKey(),
               second.picture.image(1).cacheKey(), first.picture.image(0).cacheKey(), next.picture.image(0).cacheKey(),
               next.picture.image(1).cacheKey()}));
}

void SceneTest::noMoreFramesAreWantedThanFit()
{
    const QRect part(0, 0, 10, 10);
    const ShownLayer layer = show({.picture = moving({part, part.translated(1, 0), part.translated(2, 0)})});
    const qint64 one = bytesOf(wantedFrames({layer}, {}, 0).constFirst());
    // What shows now has to be there in any case.
    QCOMPARE(wantedFrames({layer, layer}, {}, 0).size(), 1);
    QCOMPARE(wantedFrames({layer}, {}, one * 5 / 2).size(), 2);
}

QTEST_GUILESS_MAIN(SceneTest)

#include "tst_scene.moc"
