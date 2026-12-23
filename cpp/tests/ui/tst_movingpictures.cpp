#include "ui/movingpictures.h"
#include "ui/screen.h"

#include <QFile>
#include <QImage>
#include <QImageReader>
#include <QQuickWindow>
#include <QScopeGuard>
#include <QTemporaryDir>
#include <QTest>

#include <chrono>
#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pageSize(100, 100);
const QColor red(255, 0, 0);
const QColor green(0, 255, 0);
// Longer than several frames of the pictures, which change every 200 ms.
constexpr int severalFrames = 600;

// Two frames of 4 by 4 pixels, red and then green, 200 ms each: for ever, and once.
constexpr const char *loopingGif
    = "47494638396104000400810000ff000000000000000000000021ff0b4e45545343415045322e30030100000021f90400140000002c00"
      "000000040004000008090001081c48b02080800021f90401140001002c00000000040004008100ff0000000000000000000008090001"
      "081c48b0208080003b";
constexpr const char *onceGif
    = "47494638396104000400810000ff000000000000000000000021f90400140000002c00000000040004000008090001081c48b0208080"
      "0021f90401140001002c00000000040004008100ff0000000000000000000008090001081c48b0208080003b";
// The same as the first, with frames of 400 by 400 pixels.
constexpr const char *largeWebp
    = "524946468400000057454250565038580a000000020000008f01008f0100414e494d06000000000000000000414e4d46280000000000"
      "000000008f01008f0100c80000025650384c0f0000002f8fc163000710fd8ffe0722a2ff0100414e4d46280000000000000000008f01"
      "008f0100c80000005650384c0f0000002f8fc1630007d0ff88fe0722a2ff0100";

} // namespace

// Animated pictures of themes: they move in elements and backgrounds, and rest when nothing of them is seen.
class MovingPicturesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void framesFollowTheTime_data();
    void framesFollowTheTime();
    void picturesMove_data();
    void picturesMove();
    void aPictureThatPlaysOnceStaysOnItsLastFrame();
    void hiddenPicturesRest();
    void anAnimationTooLargeForMemoryIsRefused();

private:
    void write(const QString &name, const QByteArray &content);
    [[nodiscard]] LoadedTheme load(const QString &css, const QString &markup);
    void show(const QString &css, const QString &markup);
    // What a frame drawn now shows in the corner.
    [[nodiscard]] QColor drawnColor();
    // Whether frames drawn one after the other come to show it.
    [[nodiscard]] bool comesToShow(const QColor &color);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void MovingPicturesTest::init()
{
    m_screen = nullptr;
    m_window.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme"_s));
    write(u"loop.gif"_s, QByteArray::fromHex(loopingGif));
    write(u"once.gif"_s, QByteArray::fromHex(onceGif));
    write(u"large.webp"_s, QByteArray::fromHex(largeWebp));
}

void MovingPicturesTest::write(const QString &name, const QByteArray &content)
{
    QFile file(m_folder->filePath(u"theme/"_s + name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

LoadedTheme MovingPicturesTest::load(const QString &css, const QString &markup)
{
    const QString base = u"screen { display: block; }"
                         ".box { position: absolute; left: 0; top: 0; width: 100px; height: 100px; }"_s;
    write(u"style.css"_s, (base + css).toUtf8());
    write(u"layout.html"_s,
          u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body><screen name=\"test\">%1</screen>"
          "</body></html>"_s.arg(markup)
              .toUtf8());
    return loadTheme(m_folder->filePath(u"theme"_s));
}

void MovingPicturesTest::show(const QString &css, const QString &markup)
{
    const LoadedTheme theme = load(css, markup);
    QVERIFY2(theme.has_value(), qPrintable(theme.has_value() ? QString() : theme.error().message));
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(pageSize);
    m_screen = new Screen(*theme, u"test"_s, {}, m_window->contentItem());
    m_screen->setSize(pageSize);
}

QColor MovingPicturesTest::drawnColor()
{
    // A window that is not shown does not announce its frames itself.
    Q_EMIT m_window->afterAnimating();
    m_screen->ensurePolished();
    return m_window->grabWindow().pixelColor(2, 2);
}

bool MovingPicturesTest::comesToShow(const QColor &color)
{
    constexpr int looks = 40;
    constexpr int step = 37;
    constexpr int longest = 200;
    for (int look = 0; look < looks; ++look) {
        if (drawnColor() == color) {
            return true;
        }
        // Drawing takes about as long as a frame of the pictures lasts, so the waits in between vary.
        QTest::qWait((look * step) % longest);
    }
    return false;
}

void MovingPicturesTest::framesFollowTheTime_data()
{
    QTest::addColumn<int>("plays");
    QTest::addColumn<double>("time");
    QTest::addColumn<int>("frame");
    QTest::addColumn<double>("nextChange");

    // Three frames that end after 10, 30 and 60 ms. No next change is -1.
    QTest::newRow("start") << 0 << 0.0 << 0 << 10.0;
    QTest::newRow("end of a frame") << 0 << 10.0 << 1 << 30.0;
    QTest::newRow("last frame") << 0 << 45.0 << 2 << 60.0;
    QTest::newRow("second play") << 0 << 61.0 << 0 << 70.0;
    QTest::newRow("much later") << 0 << 6015.0 << 1 << 6030.0;
    QTest::newRow("before the last frame") << 2 << 75.0 << 1 << 90.0;
    QTest::newRow("last frame of all") << 2 << 95.0 << 2 << -1.0;
    QTest::newRow("after the end") << 2 << 500.0 << 2 << -1.0;
}

void MovingPicturesTest::framesFollowTheTime()
{
    QFETCH(int, plays);
    QFETCH(double, time);
    QFETCH(int, frame);
    QFETCH(double, nextChange);
    const MovingPicture picture{.frames = {QImage(), QImage(), QImage()},
                                .ends = {ScreenTime(10), ScreenTime(30), ScreenTime(60)},
                                .plays = plays};

    QCOMPARE(picture.frameAt(ScreenTime(time)), frame);
    const auto next = picture.nextChangeAfter(ScreenTime(time));
    QCOMPARE(next ? next->count() : -1.0, nextChange);
}

void MovingPicturesTest::picturesMove_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("markup");

    const QString box = u"<div class=\"box tested\"></div>"_s;
    QTest::newRow("image") << QString() << u"<img class=\"box\" src=\"loop.gif\">"_s;
    QTest::newRow("image inside a box") << u".tested { background-color: #0000ff; }"_s
                                        << u"<div class=\"box tested\"><img class=\"box\" src=\"loop.gif\"></div>"_s;
    QTest::newRow("background") << u".tested { background: url(loop.gif); }"_s << box;
    QTest::newRow("WebP") << u".tested { background: url(large.webp); }"_s << box;
    QTest::newRow("border picture") << u".tested { border-image: url(loop.gif) 2 / 10px; }"_s << box;
    QTest::newRow("under a filter") << u".tested { background: url(loop.gif); filter: brightness(1); }"_s << box;
}

void MovingPicturesTest::picturesMove()
{
    QFETCH(QString, css);
    QFETCH(QString, markup);

    show(css, markup);

    QVERIFY(comesToShow(red));
    QVERIFY(comesToShow(green));
    QVERIFY(comesToShow(red));
}

void MovingPicturesTest::aPictureThatPlaysOnceStaysOnItsLastFrame()
{
    show({}, u"<img id=\"once\" class=\"box\" src=\"once.gif\">"_s);

    QVERIFY(comesToShow(green));
    QTest::qWait(severalFrames);

    QCOMPARE(drawnColor(), green);
}

void MovingPicturesTest::hiddenPicturesRest()
{
    show({}, u"<img id=\"moving\" class=\"box\" src=\"loop.gif\">"_s);
    QVERIFY(comesToShow(green));
    const ElementItem *item = m_screen->item(u"moving"_s);
    QVERIFY(item != nullptr);

    m_screen->setVisible(false);
    // A change that was already on its way may still arrive.
    QTest::qWait(severalFrames);
    const qint64 frame = item->image().cacheKey();

    // Nothing wakes up any more, so the frame stays, however long it takes.
    for (int wait = 0; wait < 3; ++wait) {
        QTest::qWait(severalFrames / 3);
        QCOMPARE(item->image().cacheKey(), frame);
    }

    m_screen->setVisible(true);
    QVERIFY(comesToShow(red));
    QVERIFY(comesToShow(green));
}

void MovingPicturesTest::anAnimationTooLargeForMemoryIsRefused()
{
    const int limit = QImageReader::allocationLimit();
    const auto restore = qScopeGuard([limit] { QImageReader::setAllocationLimit(limit); });
    // One frame of 400 by 400 pixels fits into a megabyte, two do not.
    QImageReader::setAllocationLimit(1);

    const LoadedTheme theme = load(u"\n.box { background: url(large.webp) }"_s, {});

    QVERIFY(!theme.has_value());
    QVERIFY2(theme.error().message.contains(u"too large"), qPrintable(theme.error().message));
    QCOMPARE(theme.error().line, 2);
}

QTEST_MAIN(MovingPicturesTest)

#include "tst_movingpictures.moc"
