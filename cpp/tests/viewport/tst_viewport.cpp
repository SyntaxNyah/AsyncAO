#include "images/areas.h"
#include "viewport/viewport.h"

#include <QPainter>
#include <QQuickWindow>
#include <QRandomGenerator>
#include <QTest>

#include <algorithm>
#include <atomic>
#include <memory>

using namespace ao::viewport;
using ao::images::Animation;
using ao::images::Time;

namespace {

constexpr QSize stage(160, 120);
// Long enough that no frame ends while a test looks at it.
constexpr Time still(1000000);
// By how much graphics cards may round differently when a picture is cut at another place.
constexpr int rounding = 2;

Animation animationOf(const QList<QImage> &images, Time duration)
{
    Animation animation;
    QImage last;
    for (const QImage &image : images) {
        animation.append({.image = image,
                          .duration = duration,
                          .visible = ao::images::visibleArea(image),
                          .changed = ao::images::changedArea(last, image)});
        last = image;
    }
    animation.finish(0);
    return animation;
}

QImage filled(QSize size, const QColor &color)
{
    QImage image(size, color.alpha() == 255 ? QImage::Format_RGB32 : QImage::Format_ARGB32_Premultiplied);
    image.fill(color);
    return image;
}

// See-through, with one colored rectangle.
QImage withPart(QSize size, const QRect &part, const QColor &color)
{
    QImage image = filled(size, Qt::transparent);
    QPainter(&image).fillRect(part, color);
    return image;
}

// In the coordinates of the stage, whatever the scaling of the display.
QImage draw(QQuickWindow &window)
{
    return window.grabWindow().scaled(window.size());
}

// Of any color in any pixel.
int largestDifference(const QImage &one, const QImage &other)
{
    int largest = 0;
    for (int y = 0; y < one.height(); ++y) {
        for (int x = 0; x < one.width(); ++x) {
            const QRgb a = one.pixel(x, y);
            const QRgb b = other.pixel(x, y);
            largest = std::max(
                {largest, std::abs(qRed(a) - qRed(b)), std::abs(qGreen(a) - qGreen(b)), std::abs(qBlue(a) - qBlue(b))});
        }
    }
    return largest;
}

// Frames that differ from the one before in one rectangle.
Animation randomPicture(QRandomGenerator &random)
{
    constexpr int mostFrames = 4;
    constexpr int smallest = 30;
    constexpr int largest = 1200;
    constexpr int colors = 256;
    const QSize size(random.bounded(smallest, largest), random.bounded(smallest, largest));
    QImage image = random.bounded(2) == 0 ? filled(size, Qt::darkCyan) : filled(size, Qt::transparent);
    QList<QImage> images;
    for (int frames = random.bounded(1, mostFrames + 1); frames > 0; --frames) {
        QPainter painter(&image);
        painter.fillRect(QRect(random.bounded(size.width() / 2), random.bounded(size.height() / 2), size.width() / 3,
                               size.height() / 3),
                         QColor(random.bounded(colors), random.bounded(colors), random.bounded(colors),
                                random.bounded(2) == 0 ? colors - 1 : colors / 2));
        painter.end();
        images.append(image);
    }
    return animationOf(images, still);
}

} // namespace

class ViewportTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void layersAreDrawnInOrder();
    void layersAreMirroredAndMoved();
    void pictureEdgesAreCutOffWithoutATrace();
    void onlyWhatChangesIsDrawnAgain();
    void partialRedrawsLookLikeWholeOnes();
    void nothingIsDrawnWhileNothingChanges();
    void framesThatFollowAreShownInTime();
};

void ViewportTest::layersAreDrawnInOrder()
{
    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    QCOMPARE(draw(window).pixelColor(80, 60), QColor(Qt::black));

    const Layer background{.picture = animationOf({filled(stage, Qt::blue)}, still), .fit = Fit::Stretch};
    const Layer person{.picture = animationOf({withPart({120, 120}, {40, 40, 40, 40}, Qt::red)}, still)};
    viewport.setLayers({background, person});
    const QImage drawn = draw(window);
    QCOMPARE(drawn.pixelColor(80, 60), QColor(Qt::red));
    QCOMPARE(drawn.pixelColor(30, 60), QColor(Qt::blue));

    viewport.setLayers({person, background});
    QCOMPARE(draw(window).pixelColor(80, 60), QColor(Qt::blue));
}

void ViewportTest::layersAreMirroredAndMoved()
{
    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    // In the top left corner of a picture that begins at 20.
    Layer layer{.picture = animationOf({withPart({120, 120}, {0, 0, 20, 20}, Qt::red)}, still)};
    viewport.setLayers({layer});
    QImage drawn = draw(window);
    QCOMPARE(drawn.pixelColor(30, 10), QColor(Qt::red));
    QCOMPARE(drawn.pixelColor(30, 110), QColor(Qt::black));

    layer.isMirrored = true;
    layer.offset = QPointF(0, 0.5);
    viewport.setLayers({layer});
    drawn = draw(window);
    QCOMPARE(drawn.pixelColor(30, 10), QColor(Qt::black));
    QCOMPARE(drawn.pixelColor(130, 70), QColor(Qt::red));
}

void ViewportTest::pictureEdgesAreCutOffWithoutATrace()
{
    // The same picture, once with a mark in every corner that keeps its edges from being cut off.
    QImage plain(QSize(40, 40), QImage::Format_ARGB32_Premultiplied);
    plain.fill(Qt::transparent);
    QPainter painter(&plain);
    painter.setRenderHint(QPainter::Antialiasing);
    painter.setBrush(Qt::red);
    painter.drawEllipse(12, 12, 15, 17);
    painter.end();
    QImage marked = plain;
    for (const QPoint corner : {QPoint(0, 0), QPoint(39, 0), QPoint(0, 39), QPoint(39, 39)}) {
        marked.setPixelColor(corner, QColor(0, 0, 0, 1));
    }

    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    viewport.setLayers({{.picture = animationOf({plain}, still), .scaling = Scaling::Smooth}});
    const QImage cut = window.grabWindow();
    viewport.setLayers({{.picture = animationOf({marked}, still), .scaling = Scaling::Smooth}});
    const QImage whole = window.grabWindow();
    QCOMPARE_LE(largestDifference(cut, whole), rounding);
}

// A frame that says only its left half changes, although all of it does: the right half has to stay.
void ViewportTest::onlyWhatChangesIsDrawnAgain()
{
    const QRect all(QPoint(), stage);
    const QRect left(0, 0, stage.width() / 2, stage.height());
    Animation picture;
    picture.append({.image = filled(stage, Qt::red), .duration = still, .visible = all, .changed = all});
    picture.append({.image = filled(stage, Qt::blue), .duration = still, .visible = all, .changed = left});
    picture.finish(0);

    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    window.show();
    QVERIFY(QTest::qWaitForWindowExposed(&window));
    viewport.setLayers({{.picture = picture, .start = viewport.now()}});
    QCOMPARE(draw(window).pixelColor(40, 60), QColor(Qt::red));
    viewport.setLayers({{.picture = picture, .start = viewport.now() - (still * 1.5)}});
    const QImage drawn = draw(window);
    QCOMPARE(drawn.pixelColor(40, 60), QColor(Qt::blue));
    QCOMPARE(drawn.pixelColor(120, 60), QColor(Qt::red));
}

// The left viewport goes from scene to scene, and the right one is new for each of them.
void ViewportTest::partialRedrawsLookLikeWholeOnes()
{
    constexpr int scenes = 150;
    constexpr int mostLayers = 6;
    constexpr int pictures = 12;
    constexpr int kindsOfChange = 5;
    QRandomGenerator random(7);
    QList<Animation> known;
    for (int i = 0; i < pictures; ++i) {
        known.append(randomPicture(random));
    }
    QQuickWindow window;
    window.resize(stage.width() * 2, stage.height());
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    // Drawing is slower for a window that was never shown.
    window.show();
    QVERIFY(QTest::qWaitForWindowExposed(&window));
    QList<Layer> layers;
    for (int scene = 0; scene < scenes; ++scene) {
        const auto change = random.bounded(kindsOfChange);
        if (layers.isEmpty() || (change == 0 && layers.size() < mostLayers)) {
            layers.insert(random.bounded(layers.size() + 1),
                          {.picture = known.at(random.bounded(pictures)),
                           .fit = random.bounded(3) == 0 ? Fit::Stretch : Fit::Height,
                           .scaling = random.bounded(2) == 0 ? Scaling::Smooth : Scaling::Automatic});
        } else if (change == 1) {
            layers.removeAt(random.bounded(layers.size()));
        } else {
            Layer &layer = layers[random.bounded(layers.size())];
            if (change == 2) {
                layer.offset = QPointF(random.bounded(1.0) - 0.5, random.bounded(1.0) - 0.5);
                layer.isMirrored = random.bounded(2) == 0;
            } else {
                // In the middle of some frame.
                layer.start = viewport.now() - (still * (random.bounded(static_cast<int>(layer.picture.size())) + 0.5));
            }
        }
        viewport.setLayers(layers);
        Viewport fresh(window.contentItem());
        fresh.setPosition(QPointF(stage.width(), 0));
        fresh.setSize(stage);
        QList<Layer> same = layers;
        for (Layer &layer : same) {
            layer.start += fresh.now() - viewport.now();
        }
        fresh.setLayers(same);
        const QImage drawn = window.grabWindow();
        const QRect half(QPoint(), QSize(drawn.width() / 2, drawn.height()));
        const QImage changed = drawn.copy(half);
        const QImage whole = drawn.copy(half.translated(half.width(), 0));
        const int difference = largestDifference(changed, whole);
        QVERIFY2(difference <= rounding,
                 qPrintable(QStringLiteral("scene %1 differs by %2").arg(scene).arg(difference)));
    }
}

void ViewportTest::nothingIsDrawnWhileNothingChanges()
{
    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    viewport.setLayers({{.picture = animationOf({filled(stage, Qt::red), filled(stage, Qt::blue)}, still)}});
    std::atomic_int draws = 0;
    connect(&window, &QQuickWindow::afterRendering, &window, [&draws] { ++draws; }, Qt::DirectConnection);
    window.show();
    QVERIFY(QTest::qWaitForWindowExposed(&window));
    constexpr int settling = 300;
    constexpr int watched = 500;
    QTest::qWait(settling);
    QVERIFY(draws > 0);
    draws = 0;
    QTest::qWait(watched);
    QCOMPARE(draws.load(), 0);
}

void ViewportTest::framesThatFollowAreShownInTime()
{
    constexpr Time frameTime(100);
    constexpr int watched = 1050;
    constexpr int fewest = 7;
    constexpr int most = 12;
    QQuickWindow window;
    window.resize(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    std::atomic_int draws = 0;
    connect(&window, &QQuickWindow::afterRendering, &window, [&draws] { ++draws; }, Qt::DirectConnection);
    window.show();
    QVERIFY(QTest::qWaitForWindowExposed(&window));
    const Animation picture = animationOf({filled(stage, Qt::red), filled(stage, Qt::blue)}, frameTime);
    // Two that change together are one draw.
    viewport.setLayers({{.picture = picture, .start = viewport.now()}, {.picture = picture, .start = viewport.now()}});
    QTest::qWait(static_cast<int>(frameTime.count()));
    draws = 0;
    QTest::qWait(watched);
    QVERIFY2(draws >= fewest && draws <= most, qPrintable(QString::number(draws)));

    viewport.setVisible(false);
    QTest::qWait(static_cast<int>(frameTime.count()) * 2);
    draws = 0;
    QTest::qWait(static_cast<int>(frameTime.count()) * 4);
    QCOMPARE(draws.load(), 0);
}

QTEST_MAIN(ViewportTest)

#include "tst_viewport.moc"
