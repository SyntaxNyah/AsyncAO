// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "drawtheme.h"
#include "ui/colortransform.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QPoint middle(50, 50);
constexpr QPoint corner(3, 3);

} // namespace

// Draws small themes and looks at single pixels. The page is blue unless a test says otherwise.
class EffectsTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void pixels_data();
    void pixels();
    void objectPositionMovesPictures_data();
    void objectPositionMovesPictures();
    void objectFitSizesPictures_data();
    void objectFitSizesPictures();
    void pixelatedPicturesKeepTheirEdges_data();
    void pixelatedPicturesKeepTheirEdges();
    void turnedAndCapturedTextIsVisible_data();
    void turnedAndCapturedTextIsVisible();
    void colorFiltersJoinInOrder();
    void aBackgroundShowsInTheLetters();
};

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
    QTest::newRow("sepia") << u"background: #ff0000; filter: sepia(1)"_s << middle << QColor(100, 89, 69);
    QTest::newRow("hue") << u"background: #ff0000; filter: hue-rotate(180deg)"_s << middle << QColor(0, 109, 109);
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
    const QString within = u"background: #ff0000; clip-path: inset(10px 20px 30px 40px)"_s;
    QTest::newRow("inset inside") << within << QPoint(45, 65) << QColor(255, 0, 0);
    QTest::newRow("inset at the left") << within << QPoint(35, 50) << page;
    QTest::newRow("inset at the bottom") << within << QPoint(50, 75) << page;
    QTest::newRow("mask") << u"background: #ff0000; mask-image: linear-gradient(to right, #000, #000 50%, #0000 50%)"_s
                          << QPoint(80, 50) << page;
    const QString half = u"background: #ff0000; mask: url(half.png) no-repeat"_s;
    QTest::newRow("in a picture mask") << half << QPoint(20, 50) << QColor(255, 0, 0);
    QTest::newRow("beside a picture mask") << half << QPoint(80, 50) << page;
    QTest::newRow("a mask in another place") << half + u" right"_s << QPoint(80, 50) << QColor(255, 0, 0);
    QTest::newRow("a mask in another size") << half + u"; mask-size: 20px 20px"_s << QPoint(30, 10) << page;
    QTest::newRow("a mask over the border")
        << u"border: 20px solid #ffffff; mask-image: url(half.png)"_s << QPoint(5, 50) << QColor(255, 255, 255);
    const QString oval = u"background: #ff0000; height: 50px; "_s;
    QTest::newRow("outside an oval") << oval + u"border-radius: 50%"_s << QPoint(10, 8) << page;
    QTest::newRow("inside an oval") << oval + u"border-radius: 50%"_s << QPoint(18, 12) << QColor(255, 0, 0);
    QTest::newRow("inside a pill") << oval + u"border-radius: 99px"_s << QPoint(10, 8) << QColor(255, 0, 0);
    QTest::newRow("two radii") << oval + u"border-radius: 80px 0 0 / 20px 0 0"_s << QPoint(10, 8) << page;
    QTest::newRow("the other corner of two radii")
        << oval + u"border-radius: 80px 0 0 / 20px 0 0"_s << QPoint(98, 2) << QColor(255, 0, 0);
    QTest::newRow("a picture in an oval")
        << u"height: 50px; background: url(half.png) 0 0 / 100px 50px; border-radius: 50%"_s << QPoint(10, 8) << page;
    QTest::newRow("a gradient in an oval")
        << u"height: 50px; background: linear-gradient(#f00, #f00); border-radius: 50%"_s << QPoint(10, 8) << page;
    QTest::newRow("a large corner beside a sharp one") << oval + u"border-radius: 45px 0 0 0"_s << QPoint(8, 8) << page;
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
    QTest::newRow("a shadow far away") << u"background: #ff0000; opacity: 0.5; box-shadow: 50000px 0 #00ff00"_s
                                       << middle << QColor(128, 0, 127);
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

void EffectsTest::objectFitSizesPictures_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<QRect>("red");

    // The picture is 50 pixels wide and 100 tall.
    QTest::newRow("none") << u"object-fit: none; object-position: left top; height: 40px"_s << QRect(0, 0, 50, 40);
    QTest::newRow("scale-down of a larger one") << u"object-fit: scale-down; height: 50px"_s << QRect(37, 0, 26, 50);
    QTest::newRow("scale-down of a smaller one") << u"object-fit: scale-down"_s << QRect(25, 0, 50, 100);
    QTest::newRow("cover") << u"object-fit: cover; width: 30px; height: 20px"_s << QRect(0, 0, 30, 20);
}

void EffectsTest::objectFitSizesPictures()
{
    QFETCH(QString, style);
    QFETCH(QRect, red);

    const QImage picture = draw(u".tested { %1 }"_s.arg(style), u"<img class=\"box tested\" src=\"half.png\">"_s);

    QVERIFY(!picture.isNull());
    const QRect inside = red.adjusted(2, 2, -2, -2);
    const QRect outside = red.adjusted(-2, -2, 2, 2);
    QVERIFY(isClose(picture.pixelColor(inside.topLeft()), Qt::red));
    QVERIFY(isClose(picture.pixelColor(inside.bottomRight()), Qt::red));
    for (const QPoint point : {outside.topLeft(), outside.bottomRight()}) {
        const QPoint beside(point.x(), middle.y() / 2);
        QVERIFY(!picture.rect().contains(beside) || !isClose(picture.pixelColor(beside), Qt::red));
    }
}

void EffectsTest::pixelatedPicturesKeepTheirEdges_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<QString>("markup");
    QTest::addColumn<bool>("isSharp");

    const QString image = u"<img class=\"box tested\" src=\"pixels.png\">"_s;
    const QString plain = u"<div class=\"box tested\"></div>"_s;
    const QString background = u"background: url(pixels.png) 0 0 / 100px 100px; "_s;
    QTest::newRow("smooth") << u""_s << image << false;
    QTest::newRow("pixelated") << u"image-rendering: pixelated"_s << image << true;
    QTest::newRow("smooth background") << background << plain << false;
    QTest::newRow("pixelated background") << background + u"image-rendering: pixelated"_s << plain << true;
}

void EffectsTest::pixelatedPicturesKeepTheirEdges()
{
    QFETCH(QString, style);
    QFETCH(QString, markup);
    QFETCH(bool, isSharp);

    const QImage picture = draw(u".tested { %1 }"_s.arg(style), markup);

    // One red pixel and one green one lie beside each other, and meet in the middle.
    QVERIFY(!picture.isNull());
    QCOMPARE(isClose(picture.pixelColor(middle.x() - 5, middle.y()), Qt::red), isSharp);
    QCOMPARE(isClose(picture.pixelColor(middle.x() + 5, middle.y()), Qt::green), isSharp);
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

void EffectsTest::aBackgroundShowsInTheLetters()
{
    const QImage picture = draw(u".tested { font-size: 40px; line-height: 80px; font-weight: bold; color: transparent; "
                                "background: linear-gradient(90deg, #00ff00 50%, #ff0000 50%); "
                                "-webkit-background-clip: text; }"_s,
                                u"<div class=\"box tested\">MM<span>M</span></div>"_s);
    int green = 0;
    int red = 0;
    int page = 0;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            const QColor color = picture.pixelColor(x, y);
            green += isClose(color, QColor(0, 255, 0)) ? 1 : 0;
            red += isClose(color, QColor(255, 0, 0)) ? 1 : 0;
            page += isClose(color, QColor(0, 0, 255)) ? 1 : 0;
        }
    }
    QVERIFY(green > 200);
    QVERIFY(red > 200);
    QVERIFY(page > 4000);
}

QTEST_MAIN(EffectsTest)
#include "tst_effects.moc"
