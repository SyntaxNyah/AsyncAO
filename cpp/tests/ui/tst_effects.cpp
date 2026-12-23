#include "ui/colortransform.h"
#include "ui/screen.h"

#include <QFile>
#include <QImage>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pictureSize(100, 100);
constexpr QPoint middle(50, 50);
constexpr QPoint corner(3, 3);
// Graphics cards round differently.
constexpr int tolerance = 3;

bool isClose(const QColor &a, const QColor &b)
{
    return std::abs(a.red() - b.red()) <= tolerance && std::abs(a.green() - b.green()) <= tolerance
        && std::abs(a.blue() - b.blue()) <= tolerance;
}

} // namespace

// Draws small themes and looks at single pixels. The page is blue unless a test says otherwise.
class EffectsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void pixels_data();
    void pixels();
    void objectPositionMovesPictures_data();
    void objectPositionMovesPictures();
    void turnedAndCapturedTextIsVisible_data();
    void turnedAndCapturedTextIsVisible();
    void colorFiltersJoinInOrder();

private:
    static QImage draw(const QString &css, const QString &markup);
};

QImage EffectsTest::draw(const QString &css, const QString &markup)
{
    const QTemporaryDir folder;
    const auto write = [&folder](const QString &name, const QString &text) {
        QFile file(folder.filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) > 0;
    };
    const QString page = u"screen { display: block; background-color: #0000ff; }"
                         ".box { position: absolute; left: 0; top: 0; width: 100px; height: 100px; }"_s;
    const QString layout = u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body>"
                           "<screen name=\"test\">%1</screen></body></html>"_s;
    if (!write(u"style.css"_s, page + css) || !write(u"layout.html"_s, layout.arg(markup))) {
        return {};
    }
    QImage half(pictureSize.width() / 2, pictureSize.height(), QImage::Format_RGB32);
    half.fill(Qt::red);
    if (!half.save(folder.filePath(u"half.png"_s))) {
        return {};
    }

    const LoadedTheme theme = loadTheme(folder.path());
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return {};
    }

    QQuickWindow window;
    window.resize(pictureSize);
    Screen screen(*theme, u"test"_s, {}, window.contentItem());
    screen.setSize(pictureSize);
    return window.grabWindow().scaled(pictureSize);
}

void EffectsTest::pixels_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<QPoint>("place");
    QTest::addColumn<QColor>("expected");

    const QColor page(0, 0, 255);
    QTest::newRow("plain") << u"background: #ff0000"_s << middle << QColor(255, 0, 0);
    QTest::newRow("grayscale") << u"background: #ff0000; filter: grayscale(1)"_s << middle << QColor(54, 54, 54);
    QTest::newRow("invert") << u"background: #ff0000; filter: invert(1)"_s << middle << QColor(0, 255, 255);
    QTest::newRow("brightness") << u"background: #ff8000; filter: brightness(0.5)"_s << middle << QColor(128, 64, 0);
    QTest::newRow("blur keeps the middle")
        << u"background: #ff0000; filter: blur(2px)"_s << middle << QColor(255, 0, 0);
    QTest::newRow("blur softens the edge")
        << u"background: #ff0000; width: 50px; filter: blur(4px)"_s << QPoint(50, 50) << QColor(115, 0, 140);
    QTest::newRow("drop shadow") << u"background: #ff0000; width: 40px; filter: drop-shadow(30px 0 0 #00ff00)"_s
                                 << QPoint(60, 50) << QColor(0, 255, 0);
    QTest::newRow("circle inside") << u"background: #ff0000; clip-path: circle(40px)"_s << middle << QColor(255, 0, 0);
    QTest::newRow("circle outside") << u"background: #ff0000; clip-path: circle(40px)"_s << corner << page;
    QTest::newRow("polygon inside") << u"background: #ff0000; clip-path: polygon(0 0, 100% 0, 0 100%)"_s
                                    << QPoint(20, 20) << QColor(255, 0, 0);
    QTest::newRow("polygon outside") << u"background: #ff0000; clip-path: polygon(0 0, 100% 0, 0 100%)"_s
                                     << QPoint(80, 80) << page;
    QTest::newRow("mask") << u"background: #ff0000; mask-image: linear-gradient(to right, #000, #000 50%, #0000 50%)"_s
                          << QPoint(80, 50) << page;
    QTest::newRow("multiply") << u"background: #ffff80; mix-blend-mode: multiply"_s << middle << QColor(0, 0, 128);
    QTest::newRow("screen") << u"background: #ff0000; mix-blend-mode: screen"_s << middle << QColor(255, 0, 255);
    QTest::newRow("difference") << u"background: #ffffff; mix-blend-mode: difference"_s << middle
                                << QColor(255, 255, 0);
    QTest::newRow("backdrop") << u"backdrop-filter: invert(1)"_s << middle << QColor(255, 255, 0);
    QTest::newRow("opacity") << u"background: #ff0000; opacity: 0.5"_s << middle << QColor(128, 0, 127);
    const QString inset = u"background: #ff0000; box-shadow: inset "_s;
    QTest::newRow("inset shadow") << inset + u"20px 0 0 #00ff00"_s << QPoint(10, 50) << QColor(0, 255, 0);
    QTest::newRow("beside an inset shadow") << inset + u"20px 0 0 #00ff00"_s << middle << QColor(255, 0, 0);
    QTest::newRow("inset spread") << inset + u"0 0 0 10px #00ff00"_s << QPoint(95, 50) << QColor(0, 255, 0);
    QTest::newRow("inset below the border")
        << u"border: 10px solid #ffffff; "_s + inset + u"20px 0 0 #00ff00"_s << QPoint(5, 50) << QColor(255, 255, 255);
    const QString dashed = u"border-top: 10px dashed #ffffff"_s;
    QTest::newRow("dash") << dashed << QPoint(10, 5) << QColor(255, 255, 255);
    QTest::newRow("between dashes") << dashed << QPoint(23, 5) << page;
    const QString dotted = u"border-top: 10px dotted #ffffff"_s;
    QTest::newRow("dot") << dotted << QPoint(5, 5) << QColor(255, 255, 255);
    QTest::newRow("between dots") << dotted << QPoint(14, 5) << page;
    const QString twice = u"border: 12px double #ffffff"_s;
    QTest::newRow("outer of two lines") << twice << QPoint(2, 50) << QColor(255, 255, 255);
    QTest::newRow("between two lines") << twice << QPoint(6, 50) << page;
    QTest::newRow("inner of two lines") << twice << QPoint(10, 50) << QColor(255, 255, 255);
    QTest::newRow("conic") << u"background: conic-gradient(#ff0000 0 50%, #00ff00 50%)"_s << QPoint(25, 50)
                           << QColor(0, 255, 0);
    QTest::newRow("repeating") << u"background: repeating-linear-gradient(90deg, #ff0000 0 10px, #00ff00 10px 20px)"_s
                               << QPoint(75, 50) << QColor(0, 255, 0);
}

void EffectsTest::pixels()
{
    QFETCH(QString, style);
    QFETCH(QPoint, place);
    QFETCH(QColor, expected);

    const QImage picture = draw(u".tested { %1 }"_s.arg(style), u"<div class=\"box tested\"><div></div></div>"_s);

    QVERIFY(!picture.isNull());
    const QColor actual = picture.pixelColor(place);
    QVERIFY2(isClose(actual, expected), qPrintable(actual.name()));
}

void EffectsTest::objectPositionMovesPictures_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<int>("left");

    QTest::newRow("in the middle") << u""_s << 25;
    QTest::newRow("left") << u"object-position: left"_s << 0;
    QTest::newRow("right") << u"object-position: right top"_s << 50;
    QTest::newRow("in pixels") << u"object-position: 10px 0"_s << 10;
}

void EffectsTest::objectPositionMovesPictures()
{
    QFETCH(QString, style);
    QFETCH(int, left);
    constexpr int width = 50;

    const QImage picture
        = draw(u".tested { object-fit: contain; %1 }"_s.arg(style), u"<img class=\"box tested\" src=\"half.png\">"_s);

    QVERIFY(!picture.isNull());
    const int row = middle.y();
    QVERIFY(isClose(picture.pixelColor(left + 2, row), QColor(Qt::red)));
    QVERIFY(isClose(picture.pixelColor(left + width - 3, row), QColor(Qt::red)));
    QVERIFY(!isClose(picture.pixelColor(left > 0 ? left - 3 : width + 2, row), QColor(Qt::red)));
}

void EffectsTest::turnedAndCapturedTextIsVisible_data()
{
    QTest::addColumn<QString>("style");

    QTest::newRow("upright") << u"color: #ffffff"_s;
    QTest::newRow("turned") << u"color: #ffffff; transform: rotate(20deg)"_s;
    QTest::newRow("in 3D") << u"color: #ffffff; transform: perspective(300px) rotateY(30deg)"_s;
    QTest::newRow("captured") << u"color: #ffffff; filter: brightness(1)"_s;
}

void EffectsTest::turnedAndCapturedTextIsVisible()
{
    QFETCH(QString, style);

    const QImage picture = draw(u".tested { font-size: 40px; line-height: 90px; %1 }"_s.arg(style),
                                u"<div class=\"box tested\">MMM</div>"_s);

    int whitePixels = 0;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            whitePixels += isClose(picture.pixelColor(x, y), Qt::white) ? 1 : 0;
        }
    }
    constexpr int fewestForThreeLetters = 200;
    QVERIFY2(whitePixels > fewestForThreeLetters, qPrintable(QString::number(whitePixels)));
}

void EffectsTest::colorFiltersJoinInOrder()
{
    const ColorTransform invert = colorTransformOf({.kind = FilterStep::Kind::Invert, .amount = 1, .shadow = {}});
    const ColorTransform darken = colorTransformOf({.kind = FilterStep::Kind::Brightness, .amount = 0.5, .shadow = {}});

    // Black becomes white and then grey; the other way round it stays white.
    QCOMPARE(darken.after(invert).offset.x(), 0.5F);
    QCOMPARE(invert.after(darken).offset.x(), 1.0F);
}

QTEST_MAIN(EffectsTest)
#include "tst_effects.moc"
