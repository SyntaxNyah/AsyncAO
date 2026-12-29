// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../texturewindow.h"
#include "images/areas.h"
#include "viewport/viewport.h"

#include <QDeadlineTimer>
#include <QPainter>
#include <QRandomGenerator>
#include <QTest>

#include <algorithm>
#include <chrono>

using namespace ao::viewport;
using namespace std::chrono_literals;
using namespace Qt::StringLiterals;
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

// Draws whenever a frame is asked for, as a window on a screen would. Returns how often.
int drawsWithin(TextureWindow &window, std::chrono::milliseconds time)
{
    int draws = 0;
    for (const QDeadlineTimer end(time); !end.hasExpired();) {
        QTest::qWait(1);
        if (window.isFrameWanted()) {
            window.drawFrame();
            ++draws;
        }
    }
    return draws;
}

// However busy the computer is.
bool drawsSoon(TextureWindow &window)
{
    return QTest::qWaitFor([&window] { return drawsWithin(window, 20ms) > 0; });
}

// Counts them until there are enough, however busy the computer is. Looks once in each step.
int drawsUntil(TextureWindow &window, int enough, std::chrono::milliseconds step)
{
    int draws = 0;
    const bool isEnough = QTest::qWaitFor([&] {
        draws += drawsWithin(window, step);
        return draws >= enough;
    });
    return isEnough ? draws : 0;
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

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void layersAreDrawnInOrder();
    void layersAreMirroredAndMoved();
    void aClearOneShowsWhatIsBehind();
    void pictureEdgesAreCutOffWithoutATrace();
    void onlyWhatChangesIsDrawnAgain();
    void partialRedrawsLookLikeWholeOnes();
    void nothingIsDrawnWhileNothingChanges();
    void framesThatFollowAreShownInTime();
    void looksChangeThePicture_data();
    void looksChangeThePicture();
    void onlyLooksThatMoveAreDrawnAgain();
};

void ViewportTest::layersAreDrawnInOrder()
{
    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    QCOMPARE(window.picture().pixelColor(80, 60), QColor(Qt::black));

    const Layer background{.picture = animationOf({filled(stage, Qt::blue)}, still), .fit = Fit::Stretch};
    const Layer person{.picture = animationOf({withPart({120, 120}, {40, 40, 40, 40}, Qt::red)}, still)};
    viewport.setLayers({background, person});
    const QImage drawn = window.picture();
    QCOMPARE(drawn.pixelColor(80, 60), QColor(Qt::red));
    QCOMPARE(drawn.pixelColor(30, 60), QColor(Qt::blue));

    viewport.setLayers({person, background});
    QCOMPARE(window.picture().pixelColor(80, 60), QColor(Qt::blue));
}

void ViewportTest::aClearOneShowsWhatIsBehind()
{
    TextureWindow window(stage);
    Viewport behind(window.contentItem());
    behind.setSize(stage);
    behind.setLayers({{.picture = animationOf({filled(stage, Qt::blue)}, still), .fit = Fit::Stretch}});
    Viewport viewport(window.contentItem(), Viewport::Ground::Clear);
    viewport.setSize(stage);
    QCOMPARE(window.picture().pixelColor(80, 60), QColor(Qt::blue));

    viewport.setLayers(
        {{.picture = animationOf({withPart({120, 120}, {40, 40, 40, 40}, QColor(255, 0, 0, 128))}, still)}});
    const QImage drawn = window.picture();
    QCOMPARE(drawn.pixelColor(80, 60), QColor(128, 0, 127));
    QCOMPARE(drawn.pixelColor(30, 60), QColor(Qt::blue));
    viewport.setLayers({});
    QCOMPARE(window.picture().pixelColor(80, 60), QColor(Qt::blue));
}

void ViewportTest::layersAreMirroredAndMoved()
{
    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    // In the top left corner of a picture that begins at 20.
    Layer layer{.picture = animationOf({withPart({120, 120}, {0, 0, 20, 20}, Qt::red)}, still)};
    viewport.setLayers({layer});
    QImage drawn = window.picture();
    QCOMPARE(drawn.pixelColor(30, 10), QColor(Qt::red));
    QCOMPARE(drawn.pixelColor(30, 110), QColor(Qt::black));

    layer.isMirrored = true;
    layer.offset = QPointF(0, 0.5);
    viewport.setLayers({layer});
    drawn = window.picture();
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

    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    viewport.setLayers({{.picture = animationOf({plain}, still), .scaling = Scaling::Smooth}});
    const QImage cut = window.picture();
    viewport.setLayers({{.picture = animationOf({marked}, still), .scaling = Scaling::Smooth}});
    const QImage whole = window.picture();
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

    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    viewport.setLayers({{.picture = picture, .start = viewport.now()}});
    QCOMPARE(window.picture().pixelColor(40, 60), QColor(Qt::red));
    viewport.setLayers({{.picture = picture, .start = viewport.now() - (still * 1.5)}});
    const QImage drawn = window.picture();
    QCOMPARE(drawn.pixelColor(40, 60), QColor(Qt::blue));
    QCOMPARE(drawn.pixelColor(120, 60), QColor(Qt::red));
}

// The left viewport goes from scene to scene, and the right one is new for each of them.
void ViewportTest::partialRedrawsLookLikeWholeOnes()
{
    constexpr int scenes = 150;
    constexpr int mostLayers = 6;
    constexpr int pictures = 12;
    constexpr int kindsOfChange = 6;
    // None of them moves, so that both viewports show the same at any time.
    const QStringList looks{u""_s,
                            u"tint=ff8800;filter=grayscale;split=40.0000ff;rotate=30"_s,
                            u"outline=00ff00;shadow;scale=60"_s,
                            u"filter=pixelart;rotate=200"_s,
                            u"glow;brightness=150;mirror"_s,
                            u"opacity=50;filter=duotone;shadow"_s};
    QRandomGenerator random(7);
    QList<Animation> known;
    for (int i = 0; i < pictures; ++i) {
        known.append(randomPicture(random));
    }
    TextureWindow window(QSize(stage.width() * 2, stage.height()));
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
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
            } else if (change == 3) {
                layer.look = ao::look::readLook(looks.at(random.bounded(looks.size())));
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
        const QImage drawn = window.picture();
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
    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    viewport.setLayers({{.picture = animationOf({filled(stage, Qt::red), filled(stage, Qt::blue)}, still)}});
    QVERIFY(drawsSoon(window));
    QTRY_COMPARE(drawsWithin(window, 500ms), 0);
}

void ViewportTest::framesThatFollowAreShownInTime()
{
    constexpr Time frameTime(100);
    constexpr int frames = 10;
    ao::timing::SteppedTime time;
    const auto step = std::chrono::ceil<std::chrono::milliseconds>(frameTime);
    TextureWindow window(stage);
    Viewport viewport(window.contentItem(), Viewport::Ground::Black, time);
    viewport.setSize(stage);
    const Animation picture = animationOf({filled(stage, Qt::red), filled(stage, Qt::blue)}, frameTime);
    // Two that change together are one draw.
    viewport.setLayers({{.picture = picture, .start = viewport.now()}, {.picture = picture, .start = viewport.now()}});
    QVERIFY(drawsSoon(window));
    QTRY_COMPARE(drawsWithin(window, 50ms), 0);
    for (int frame = 0; frame < frames; ++frame) {
        time.moveTo(time.now() + step);
        const int draws = drawsUntil(window, 1, 20ms);
        QCOMPARE(draws + drawsWithin(window, 20ms), 1);
    }

    viewport.setVisible(false);
    // The frame that was due already may still come.
    time.moveTo(time.now() + step);
    QTRY_COMPARE(drawsWithin(window, 50ms), 0);
    for (int frame = 0; frame < frames; ++frame) {
        time.moveTo(time.now() + step);
        QCOMPARE(drawsWithin(window, 20ms), 0);
    }
}

void ViewportTest::looksChangeThePicture_data()
{
    // Of a square of 40 pixels in the middle of the stage, in this color.
    const QColor usual(200, 100, 50);
    QTest::addColumn<QString>("look");
    QTest::addColumn<QPoint>("place");
    QTest::addColumn<QColor>("expected");
    const QPoint middle(80, 60);
    QTest::newRow("usual") << u""_s << middle << usual;
    QTest::newRow("tint") << u"tint=ff0000"_s << middle << QColor(200, 0, 0);
    QTest::newRow("dim") << u"brightness=50"_s << middle << QColor(100, 50, 25);
    QTest::newRow("faint") << u"opacity=50"_s << middle << QColor(100, 50, 25);
    QTest::newRow("inverted") << u"filter=invert"_s << middle << QColor(55, 155, 205);
    QTest::newRow("grey") << u"filter=grayscale"_s << middle << QColor(124, 124, 124);
    QTest::newRow("infrared") << u"filter=infrared"_s << middle << QColor(100, 50, 200);
    QTest::newRow("painted") << u"tint=0000ff;filter=grayscale"_s << middle << QColor(0, 0, 248);
    QTest::newRow("painted above") << u"tint=0000ff;filter=grayscale;split=50.00ff00"_s << QPoint(80, 45)
                                   << QColor(0, 0, 248);
    QTest::newRow("painted below") << u"tint=0000ff;filter=grayscale;split=50.00ff00"_s << QPoint(80, 75)
                                   << QColor(0, 248, 0);
    QTest::newRow("larger") << u"scale=150"_s << QPoint(54, 60) << usual;
    QTest::newRow("smaller") << u"scale=50"_s << QPoint(65, 60) << QColor(Qt::black);
    QTest::newRow("turned") << u"rotate=45"_s << QPoint(80, 34) << usual;
    QTest::newRow("turned away") << u"rotate=45"_s << QPoint(63, 43) << QColor(Qt::black);
    QTest::newRow("outline") << u"outline=ffffff"_s << QPoint(59, 60) << QColor(Qt::white);
    QTest::newRow("in front of its outline") << u"outline=ffffff"_s << middle << usual;
}

void ViewportTest::looksChangeThePicture()
{
    QFETCH(const QString, look);
    QFETCH(const QPoint, place);
    QFETCH(const QColor, expected);
    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    const QImage person = withPart({120, 120}, {40, 40, 40, 40}, QColor(200, 100, 50));
    viewport.setLayers({{.picture = animationOf({person}, still), .look = ao::look::readLook(look)}});
    const QColor drawn = window.picture().pixelColor(place);
    const int difference = std::max({std::abs(drawn.red() - expected.red()), std::abs(drawn.green() - expected.green()),
                                     std::abs(drawn.blue() - expected.blue())});
    QVERIFY2(difference <= rounding, qPrintable(drawn.name() + u" instead of "_s + expected.name()));
}

void ViewportTest::onlyLooksThatMoveAreDrawnAgain()
{
    TextureWindow window(stage);
    Viewport viewport(window.contentItem());
    viewport.setSize(stage);
    Layer layer{.picture = animationOf({withPart({120, 120}, {40, 40, 40, 40}, Qt::red)}, still)};
    layer.look = ao::look::readLook(u"outline;shadow;rotate=20;filter=neon"_s);
    viewport.setLayers({layer});
    QVERIFY(drawsSoon(window));
    QTRY_COMPARE(drawsWithin(window, 300ms), 0);

    layer.look = ao::look::readLook(u"motion=sway"_s);
    viewport.setLayers({layer});
    // However long a busy computer takes for them.
    constexpr int several = 8;
    QVERIFY(drawsUntil(window, several, 100ms) >= several);
    // It has not left anything behind.
    layer.look = {};
    viewport.setLayers({layer});
    const QImage picture = window.picture();
    QCOMPARE(picture.pixelColor(80, 60), QColor(Qt::red));
    QCOMPARE(picture.pixelColor(105, 60), QColor(Qt::black));
    QCOMPARE(picture.pixelColor(55, 60), QColor(Qt::black));
}

QTEST_MAIN(ViewportTest)

#include "tst_viewport.moc"
