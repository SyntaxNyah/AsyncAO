// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/background.h"
#include "ui/picturenode.h"
#include "ui/screen.h"
#include "ui/tiling.h"

#include <QFile>
#include <QImage>
#include <QPainter>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

#include <cmath>
#include <limits>
#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pictureSize(100, 100);
// The page, and the colours of the pictures: the left half of each is red, the right half green.
const QColor page(0, 0, 255);
const QColor red(255, 0, 0);
const QColor green(0, 255, 0);
const QColor white(255, 255, 255);
// Graphics cards round differently.
constexpr int tolerance = 3;
// Tiles lie on whole pixels of the screen, which is only as exact as the screen is fine.
constexpr double veryFineScreen = 1000;

bool isClose(const QColor &a, const QColor &b)
{
    return std::abs(a.red() - b.red()) <= tolerance && std::abs(a.green() - b.green()) <= tolerance
        && std::abs(a.blue() - b.blue()) <= tolerance;
}

QString describe(const QRectF &rect)
{
    return u"%1, %2, %3 by %4"_s.arg(rect.x()).arg(rect.y()).arg(rect.width()).arg(rect.height());
}

QString describe(const QPointF &point)
{
    return u"%1, %2"_s.arg(point.x()).arg(point.y());
}

QString describe(const QSizeF &size)
{
    return u"%1 by %2"_s.arg(size.width()).arg(size.height());
}

const Units someUnits{.fontSize = 16, .rootFontSize = 16, .viewport = {1000, 1000}};

Length pixels(double value)
{
    return {.isAuto = false, .pixels = value, .percent = 0};
}

Length percent(double value)
{
    return {.isAuto = false, .pixels = 0, .percent = value};
}

BackgroundSize lengths(const Length &width, const Length &height)
{
    return {.kind = BackgroundSize::Kind::Lengths, .width = width, .height = height};
}

const BackgroundImage somePicture{.gradient = {}, .picture = u"a.png"_s};

BackgroundLayer layerOf(const BackgroundSize &size, const BackgroundPosition &position, BackgroundRepeat repeat)
{
    return {.image = &somePicture,
            .size = size,
            .position = position,
            .repeat = repeat,
            .origin = BackgroundBox::PaddingBox,
            .clip = BackgroundBox::BorderBox};
}

const BackgroundRepeat repeatsBoth;
const BackgroundRepeat repeatsNowhere{.x = Repeat::NoRepeat, .y = Repeat::NoRepeat};
const QRectF theArea(0, 0, 100, 80);
const QSizeF thePicture(30, 20);

} // namespace

// Backgrounds with pictures: what themes can write, where the tiles lie, and how they are drawn.
class BackgroundTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void init();

    void positionsAreRead_data();
    void positionsAreRead();
    void wrongValuesAreRefused_data();
    void wrongValuesAreRefused();
    void sizesRepeatsAndBoxesAreRead();
    void shorthandSetsEveryPart_data();
    void shorthandSetsEveryPart();
    void pictureNamesAreFound_data();
    void pictureNamesAreFound();
    void tilesLieWhereTheStyleSaysItDoes_data();
    void tilesLieWhereTheStyleSaysItDoes();
    void tilesLieOnWholePixelsOfTheScreen();
    void tilesThatCannotBeSeenAreLeftOut_data();
    void tilesThatCannotBeSeenAreLeftOut();

    void pictureColors_data();
    void pictureColors();
    void aTileTooSmallToSeeStillShows();
    void layersLieInTheOrderTheyAreWritten();
    void theWindowGetsItsTexturesBeforeDrawing();
    void sameImagesShareOneTexture();
    void animatingPositionAndSizeMakesNoTextures();
    void manyElementsAreDrawn();

    void brokenPicturesNameFileAndLine_data();
    void brokenPicturesNameFileAndLine();
    void picturesAreFoundNextToTheirStyleSheet();
    void picturesAreNamedInsideOtherRules_data();
    void picturesAreNamedInsideOtherRules();
    void tooLargePicturesAreRefused();

private:
    void write(const QString &name, const QByteArray &content);
    void writePicture(const QString &name, QSize size);
    // The page with its style and the markup of the screen. The window keeps what was drawn.
    QImage draw(const QString &css, const QString &markup = u"<div class=\"box tested\"></div>"_s);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void BackgroundTest::init()
{
    m_screen = nullptr;
    m_window.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/images"_s));
}

void BackgroundTest::write(const QString &name, const QByteArray &content)
{
    QFile file(m_folder->filePath(u"theme/"_s + name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

void BackgroundTest::writePicture(const QString &name, QSize size)
{
    QImage image(size, QImage::Format_RGB32);
    image.fill(green);
    QPainter(&image).fillRect(QRect(0, 0, size.width() / 2, size.height()), red);
    QVERIFY(image.save(m_folder->filePath(u"theme/"_s + name)));
}

QImage BackgroundTest::draw(const QString &css, const QString &markup)
{
    const QString layout = u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body>"
                           "<screen name=\"test\">%1</screen></body></html>"_s;
    const QString base = u"screen { display: block; background-color: #0000ff; }"
                         ".box { position: absolute; left: 0; top: 0; width: 100px; height: 100px; }"_s;
    write(u"style.css"_s, (base + css).toUtf8());
    write(u"layout.html"_s, layout.arg(markup).toUtf8());
    const LoadedTheme theme = loadTheme(m_folder->filePath(u"theme"_s));
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return {};
    }
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(pictureSize);
    m_screen = new Screen(*theme, u"test"_s, {}, m_window->contentItem());
    m_screen->setSize(pictureSize);
    return m_window->grabWindow().scaled(pictureSize);
}

// ---- Reading values

void BackgroundTest::positionsAreRead_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<Length>("x");
    QTest::addColumn<Length>("y");

    const Length left = percent(0);
    const Length middle = percent(50);
    const Length right = percent(100);
    QTest::newRow("one keyword") << u"right"_s << right << middle;
    QTest::newRow("a vertical keyword") << u"bottom"_s << middle << right;
    QTest::newRow("one length") << u"10px"_s << pixels(10) << middle;
    QTest::newRow("both keywords") << u"left top"_s << left << left;
    QTest::newRow("keywords the other way round") << u"bottom right"_s << right << right;
    QTest::newRow("center") << u"center center"_s << middle << middle;
    QTest::newRow("lengths") << u"10px 25%"_s << pixels(10) << percent(25);
    QTest::newRow("keyword and length") << u"right 5px"_s << right << pixels(5);
    QTest::newRow("length and keyword") << u"5px bottom"_s << pixels(5) << right;
    QTest::newRow("center and length") << u"center 5px"_s << middle << pixels(5);
    QTest::newRow("three values") << u"left 10px bottom"_s << pixels(10) << right;
    QTest::newRow("three values, other order") << u"bottom left 10px"_s << pixels(10) << right;
    const Length farRight{.isAuto = false, .pixels = -10, .percent = 100};
    const Length farBottom{.isAuto = false, .pixels = -20, .percent = 100};
    QTest::newRow("four values") << u"right 10px bottom 20px"_s << farRight << farBottom;
    QTest::newRow("four values, other order") << u"bottom 20px right 10px"_s << farRight << farBottom;
    const Length nearEnd{.isAuto = false, .pixels = 0, .percent = 90};
    QTest::newRow("offset in percent") << u"right 10% top 0px"_s << nearEnd << pixels(0);
    QTest::newRow("calc") << u"calc(10px + 5%) 0"_s << Length{.isAuto = false, .pixels = 10, .percent = 5} << pixels(0);
}

void BackgroundTest::positionsAreRead()
{
    QFETCH(QString, text);
    QFETCH(Length, x);
    QFETCH(Length, y);

    const auto positions = readBackgroundPositions(text, someUnits);

    QVERIFY(positions.has_value());
    QCOMPARE(positions->size(), 1);
    QCOMPARE(positions->constFirst().x, x);
    QCOMPARE(positions->constFirst().y, y);
}

void BackgroundTest::wrongValuesAreRefused_data()
{
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("text");

    QTest::newRow("two horizontal keywords") << u"position"_s << u"left right"_s;
    QTest::newRow("two vertical keywords") << u"position"_s << u"top bottom"_s;
    QTest::newRow("offset for center") << u"position"_s << u"center 10px top"_s;
    QTest::newRow("three lengths") << u"position"_s << u"1px 2px 3px"_s;
    QTest::newRow("five values") << u"position"_s << u"left 1px top 2px 3px"_s;
    QTest::newRow("a word") << u"position"_s << u"banana"_s;
    QTest::newRow("negative width") << u"size"_s << u"-1px auto"_s;
    QTest::newRow("negative percentage") << u"size"_s << u"50% -5%"_s;
    QTest::newRow("three sizes") << u"size"_s << u"1px 2px 3px"_s;
    QTest::newRow("cover with a length") << u"size"_s << u"cover 10px"_s;
    QTest::newRow("three repeats") << u"repeat"_s << u"repeat repeat repeat"_s;
    QTest::newRow("repeat-x with another") << u"repeat"_s << u"repeat-x repeat"_s;
    QTest::newRow("unknown repeat") << u"repeat"_s << u"mirror"_s;
    QTest::newRow("unknown box") << u"box"_s << u"margin-box"_s;
    QTest::newRow("no picture") << u"image"_s << u"url()"_s;
    QTest::newRow("a word as picture") << u"image"_s << u"banana"_s;
    QTest::newRow("picture with more") << u"image"_s << u"url(a.png) 10px"_s;
    QTest::newRow("too many layers") << u"image"_s
                                     << QStringList(maximumBackgroundLayers + 1, u"url(a.png)"_s).join(u", "_s);
}

void BackgroundTest::wrongValuesAreRefused()
{
    QFETCH(QString, property);
    QFETCH(QString, text);

    const bool isRead = property == u"position" ? readBackgroundPositions(text, someUnits).has_value()
        : property == u"size"                   ? readBackgroundSizes(text, someUnits).has_value()
        : property == u"repeat"                 ? readBackgroundRepeats(text).has_value()
        : property == u"box"                    ? readBackgroundBoxes(text).has_value()
                                                : readBackgroundImages(text, someUnits).has_value();

    QVERIFY(!isRead);
}

void BackgroundTest::sizesRepeatsAndBoxesAreRead()
{
    const auto fromRight = readBackgroundPositions(u"right min(10px, 5%) top"_s, someUnits);
    QVERIFY(fromRight.has_value());
    constexpr double width = 100;
    QCOMPARE(fromRight->constFirst().x.resolve(width), width - 5);

    const auto sizes = readBackgroundSizes(u"cover, contain, 50% auto, 20px"_s, someUnits);
    QVERIFY(sizes.has_value());
    QCOMPARE(sizes->size(), 4);
    QCOMPARE(sizes->at(0).kind, BackgroundSize::Kind::Cover);
    QCOMPARE(sizes->at(1).kind, BackgroundSize::Kind::Contain);
    QCOMPARE(sizes->at(2).width, percent(50));
    QVERIFY(sizes->at(2).height.isAuto);
    QCOMPARE(sizes->at(3).width, pixels(20));
    QVERIFY(sizes->at(3).height.isAuto);

    const auto repeats = readBackgroundRepeats(u"repeat-x, repeat-y, no-repeat, space round, round"_s);
    QVERIFY(repeats.has_value());
    QCOMPARE(repeats->size(), 5);
    QVERIFY(repeats->at(0) == (BackgroundRepeat{.x = Repeat::Repeat, .y = Repeat::NoRepeat}));
    QVERIFY(repeats->at(1) == (BackgroundRepeat{.x = Repeat::NoRepeat, .y = Repeat::Repeat}));
    QVERIFY(repeats->at(2) == (BackgroundRepeat{.x = Repeat::NoRepeat, .y = Repeat::NoRepeat}));
    QVERIFY(repeats->at(3) == (BackgroundRepeat{.x = Repeat::Space, .y = Repeat::Round}));
    QVERIFY(repeats->at(4) == (BackgroundRepeat{.x = Repeat::Round, .y = Repeat::Round}));

    const auto boxes = readBackgroundBoxes(u"border-box, padding-box, content-box"_s);
    QVERIFY(boxes.has_value());
    QCOMPARE(boxes->value(2), BackgroundBox::ContentBox);

    const auto images
        = readBackgroundImages(u"url(a.png), none, url('b c.png'), linear-gradient(red, blue)"_s, someUnits);
    QVERIFY(images.has_value());
    QCOMPARE(images->size(), 4);
    QCOMPARE(images->at(0).picture, u"a.png"_s);
    QVERIFY(images->at(1).picture.isEmpty() && !images->at(1).gradient);
    QCOMPARE(images->at(2).picture, u"b c.png"_s);
    QVERIFY(images->at(3).gradient.has_value());
}

void BackgroundTest::shorthandSetsEveryPart_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("expected");

    QTest::newRow("only a colour: image") << u"#fff"_s << u"background-image"_s << u"none"_s;
    QTest::newRow("only a colour: colour") << u"#fff"_s << u"background-color"_s << u"#fff"_s;
    QTest::newRow("only a colour: position") << u"#fff"_s << u"background-position"_s << u"0% 0%"_s;
    QTest::newRow("only a colour: clip") << u"#fff"_s << u"background-clip"_s << u"border-box"_s;
    QTest::newRow("no colour") << u"url(a.png)"_s << u"background-color"_s << u"transparent"_s;
    const QString all = u"url(a.png) 10px 20px / 30px 40px repeat-x content-box padding-box red"_s;
    QTest::newRow("all: image") << all << u"background-image"_s << u"url(a.png)"_s;
    QTest::newRow("all: position") << all << u"background-position"_s << u"10px 20px"_s;
    QTest::newRow("all: size") << all << u"background-size"_s << u"30px 40px"_s;
    QTest::newRow("all: repeat") << all << u"background-repeat"_s << u"repeat-x"_s;
    QTest::newRow("all: origin") << all << u"background-origin"_s << u"content-box"_s;
    QTest::newRow("all: clip") << all << u"background-clip"_s << u"padding-box"_s;
    QTest::newRow("all: colour") << all << u"background-color"_s << u"red"_s;
    QTest::newRow("one box is both") << u"url(a.png) content-box"_s << u"background-clip"_s << u"content-box"_s;
    QTest::newRow("no spaces round the slash") << u"url(a.png) center/cover"_s << u"background-size"_s << u"cover"_s;
    QTest::newRow("position before the slash")
        << u"url(a.png) left 5px top 6px/10px"_s << u"background-position"_s << u"left 5px top 6px"_s;
    QTest::newRow("size of one length") << u"url(a.png) 0 0 / 10px no-repeat"_s << u"background-size"_s << u"10px"_s;
    const QString layers = u"url(a.png) no-repeat, linear-gradient(red, blue) center, #123"_s;
    QTest::newRow("layers: images") << layers << u"background-image"_s
                                    << u"url(a.png), linear-gradient(red, blue), none"_s;
    QTest::newRow("layers: repeats") << layers << u"background-repeat"_s << u"no-repeat, repeat, repeat"_s;
    QTest::newRow("layers: positions") << layers << u"background-position"_s << u"0% 0%, center, 0% 0%"_s;
    QTest::newRow("layers: colour") << layers << u"background-color"_s << u"#123"_s;
    QTest::newRow("a variable is a colour") << u"var(--x)"_s << u"background-color"_s << u"var(--x)"_s;
}

void BackgroundTest::shorthandSetsEveryPart()
{
    QFETCH(QString, text);
    QFETCH(QString, property);
    QFETCH(QString, expected);

    QCOMPARE(backgroundDeclarations(text).value(property), expected);
}

void BackgroundTest::pictureNamesAreFound_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QStringList>("names");

    QTest::newRow("plain") << u"a { background: url(img/a.png) }"_s << QStringList{u"img/a.png"_s};
    QTest::newRow("quoted") << u"url(\"a b.png\") url('c.png')"_s << QStringList{u"a b.png"_s, u"c.png"_s};
    QTest::newRow("spaces inside") << u"url(  a.png  )"_s << QStringList{u"a.png"_s};
    QTest::newRow("in a comment") << u"/* url(old.png) */ a { background: url(new.png) }"_s
                                  << QStringList{u"new.png"_s};
    QTest::newRow("none") << u"a { color: red }"_s << QStringList();
}

void BackgroundTest::pictureNamesAreFound()
{
    QFETCH(QString, text);
    QFETCH(QStringList, names);

    QStringList found;
    for (const PictureName &name : pictureNamesIn(text)) {
        found.append(name.name);
    }
    QCOMPARE(found, names);
}

// ---- Where the tiles lie

void BackgroundTest::tilesLieWhereTheStyleSaysItDoes_data()
{
    QTest::addColumn<BackgroundLayer>("layer");
    QTest::addColumn<QRectF>("area");
    QTest::addColumn<QPointF>("origin");
    QTest::addColumn<QSizeF>("tile");
    QTest::addColumn<QSizeF>("gap");
    QTest::addColumn<bool>("repeatsX");
    QTest::addColumn<bool>("repeatsY");

    // The picture is 30 by 20 pixels, and the area 100 by 80 pixels.
    const BackgroundSize own;
    const BackgroundPosition start;
    const BackgroundRepeat across{.x = Repeat::Repeat, .y = Repeat::NoRepeat};
    const BackgroundRepeat down{.x = Repeat::NoRepeat, .y = Repeat::Repeat};
    const auto row
        = [](const char *name, const BackgroundLayer &layer) -> QTestData & { return QTest::newRow(name) << layer; };
    row("repeats everywhere", layerOf(own, start, repeatsBoth))
        << theArea << QPointF(0, 0) << QSizeF(30, 20) << QSizeF(0, 0) << true << true;
    row("only once", layerOf(own, start, repeatsNowhere))
        << QRectF(0, 0, 30, 20) << QPointF(0, 0) << QSizeF(30, 20) << QSizeF(0, 0) << false << false;
    row("across", layerOf(own, start, across))
        << QRectF(0, 0, 100, 20) << QPointF(0, 0) << QSizeF(30, 20) << QSizeF(0, 0) << true << false;
    row("down", layerOf(own, start, down))
        << QRectF(0, 0, 30, 80) << QPointF(0, 0) << QSizeF(30, 20) << QSizeF(0, 0) << false << true;
    row("in the middle", layerOf(own, {.x = percent(50), .y = percent(50)}, repeatsNowhere))
        << QRectF(35, 30, 30, 20) << QPointF(35, 30) << QSizeF(30, 20) << QSizeF(0, 0) << false << false;
    row("at the far corner",
        layerOf(own, {.x = {.isAuto = false, .pixels = -10, .percent = 100}, .y = percent(100)}, repeatsNowhere))
        << QRectF(60, 60, 30, 20) << QPointF(60, 60) << QSizeF(30, 20) << QSizeF(0, 0) << false << false;
    // The first one begins beside the area.
    row("repeating from the middle", layerOf(own, {.x = pixels(10), .y = pixels(0)}, repeatsBoth))
        << theArea << QPointF(-20, 0) << QSizeF(30, 20) << QSizeF(0, 0) << true << true;
    row("cover", layerOf({.kind = BackgroundSize::Kind::Cover, .width = {}, .height = {}}, start, repeatsNowhere))
        << theArea << QPointF(0, 0) << QSizeF(120, 80) << QSizeF(0, 0) << false << false;
    row("contain", layerOf({.kind = BackgroundSize::Kind::Contain, .width = {}, .height = {}}, start, repeatsNowhere))
        << QRectF(0, 0, 100, 200.0 / 3) << QPointF(0, 0) << QSizeF(100, 200.0 / 3) << QSizeF(0, 0) << false << false;
    row("a width alone keeps the proportions", layerOf(lengths(pixels(60), {}), start, repeatsNowhere))
        << QRectF(0, 0, 60, 40) << QPointF(0, 0) << QSizeF(60, 40) << QSizeF(0, 0) << false << false;
    row("percentages of the area", layerOf(lengths(percent(50), percent(25)), start, repeatsNowhere))
        << QRectF(0, 0, 50, 20) << QPointF(0, 0) << QSizeF(50, 20) << QSizeF(0, 0) << false << false;
    row("round fits whole tiles",
        layerOf(lengths(pixels(30), pixels(30)), start, {.x = Repeat::Round, .y = Repeat::Round}))
        << theArea << QPointF(0, 0) << QSizeF(100.0 / 3, 80.0 / 3) << QSizeF(0, 0) << true << true;
    row("round with the other side following", layerOf(own, start, {.x = Repeat::Round, .y = Repeat::NoRepeat}))
        << QRectF(0, 0, 100, 20 * (100.0 / 3) / 30) << QPointF(0, 0) << QSizeF(100.0 / 3, 20 * (100.0 / 3) / 30)
        << QSizeF(0, 0) << true << false;
    row("space puts the rest between the tiles", layerOf(own, start, {.x = Repeat::Space, .y = Repeat::NoRepeat}))
        << QRectF(0, 0, 100, 20) << QPointF(0, 0) << QSizeF(30, 20) << QSizeF(5, 0) << true << false;
    row("space with room for one",
        layerOf(lengths(pixels(60), pixels(10)), {.x = percent(100), .y = pixels(0)},
                {.x = Repeat::Space, .y = Repeat::NoRepeat}))
        << QRectF(40, 0, 60, 10) << QPointF(40, 0) << QSizeF(60, 10) << QSizeF(0, 0) << false << false;
    row("a tile larger than the area needs no repeating",
        layerOf(lengths(pixels(200), pixels(200)), start, repeatsBoth))
        << theArea << QPointF(0, 0) << QSizeF(200, 200) << QSizeF(0, 0) << false << false;
}

void BackgroundTest::tilesLieWhereTheStyleSaysItDoes()
{
    QFETCH(BackgroundLayer, layer);
    QFETCH(QRectF, area);
    QFETCH(QPointF, origin);
    QFETCH(QSizeF, tile);
    QFETCH(QSizeF, gap);
    QFETCH(bool, repeatsX);
    QFETCH(bool, repeatsY);

    const auto tiling
        = placeTiles(layer, {.origin = theArea, .clip = theArea, .clipRadii = {}}, thePicture, veryFineScreen);

    QVERIFY(tiling.has_value());
    constexpr double close = 0.01;
    const auto isNear = [](double a, double b) { return std::abs(a - b) < close; };
    QVERIFY2(isNear(tiling->area.left(), area.left()) && isNear(tiling->area.top(), area.top())
                 && isNear(tiling->area.width(), area.width()) && isNear(tiling->area.height(), area.height()),
             qPrintable(describe(tiling->area)));
    QVERIFY2(isNear(tiling->origin.x(), origin.x()) && isNear(tiling->origin.y(), origin.y()),
             qPrintable(describe(tiling->origin)));
    QVERIFY2(isNear(tiling->tile.width(), tile.width()) && isNear(tiling->tile.height(), tile.height()),
             qPrintable(describe(tiling->tile)));
    QVERIFY2(isNear(tiling->gap.width(), gap.width()) && isNear(tiling->gap.height(), gap.height()),
             qPrintable(describe(tiling->gap)));
    QCOMPARE(tiling->repeatsX, repeatsX);
    QCOMPARE(tiling->repeatsY, repeatsY);
}

// Pictures keep sharp edges when they start and end on the pixels that the screen has.
void BackgroundTest::tilesLieOnWholePixelsOfTheScreen()
{
    constexpr double pixelRatio = 1.5;
    const BackgroundLayer layer
        = layerOf(lengths(pixels(10.2), pixels(10.2)), {.x = pixels(3.1), .y = pixels(0)}, repeatsBoth);

    const auto tiling
        = placeTiles(layer, {.origin = theArea, .clip = theArea, .clipRadii = {}}, thePicture, pixelRatio);

    QVERIFY(tiling.has_value());
    const auto isWhole
        = [](double value) { return std::abs((value * pixelRatio) - std::round(value * pixelRatio)) < 1e-9; };
    QVERIFY(isWhole(tiling->origin.x()));
    QVERIFY(isWhole(tiling->tile.width()));
    QVERIFY(isWhole(tiling->tile.height()));
}

void BackgroundTest::tilesThatCannotBeSeenAreLeftOut_data()
{
    QTest::addColumn<BackgroundSize>("size");
    QTest::addColumn<BackgroundPosition>("position");
    QTest::addColumn<QRectF>("clip");

    constexpr double infinity = std::numeric_limits<double>::infinity();
    constexpr double farAway = 1e12;
    constexpr double nothing = std::numeric_limits<double>::quiet_NaN();
    const BackgroundPosition start;
    QTest::newRow("no width") << lengths(pixels(0), pixels(10)) << start << theArea;
    QTest::newRow("no height") << lengths(pixels(10), pixels(0)) << start << theArea;
    QTest::newRow("a share of nothing") << lengths(percent(50), percent(50)) << start << QRectF();
    QTest::newRow("beyond the area") << lengths(pixels(10), pixels(10))
                                     << BackgroundPosition{.x = pixels(farAway), .y = pixels(0)} << theArea;
    QTest::newRow("infinitely large") << lengths(pixels(infinity), pixels(10)) << start << theArea;
    QTest::newRow("not a number") << lengths(pixels(nothing), pixels(10)) << start << theArea;
    QTest::newRow("an empty clip") << lengths(pixels(10), pixels(10)) << start << QRectF(5, 5, 0, 10);
}

// Pictures that no tile reaches must not be drawn at all, and none of this may fail.
void BackgroundTest::tilesThatCannotBeSeenAreLeftOut()
{
    QFETCH(BackgroundSize, size);
    QFETCH(BackgroundPosition, position);
    QFETCH(QRectF, clip);

    const BackgroundLayer layer = layerOf(size, position, repeatsNowhere);

    QVERIFY(!placeTiles(layer, {.origin = theArea, .clip = clip, .clipRadii = {}}, thePicture, 1).has_value());
}

// ---- Drawing

void BackgroundTest::pictureColors_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<QPoint>("place");
    QTest::addColumn<QColor>("expected");

    const QString tile = u"background-image: url(images/tile.png); "_s;
    const QString once = tile + u"background-repeat: no-repeat; "_s;
    QTest::newRow("once, red half") << once << QPoint(2, 5) << red;
    QTest::newRow("once, green half") << once << QPoint(7, 5) << green;
    QTest::newRow("once, nothing after") << once << QPoint(15, 5) << page;
    QTest::newRow("once, nothing below") << once << QPoint(5, 15) << page;
    QTest::newRow("repeated") << tile << QPoint(52, 85) << red;
    QTest::newRow("repeated, green half") << tile << QPoint(57, 85) << green;
    QTest::newRow("across, in the row") << tile + u"background-repeat: repeat-x"_s << QPoint(52, 5) << red;
    QTest::newRow("across, below the row") << tile + u"background-repeat: repeat-x"_s << QPoint(52, 15) << page;
    QTest::newRow("down, in the column") << tile + u"background-repeat: repeat-y"_s << QPoint(2, 85) << red;
    QTest::newRow("down, beside the column") << tile + u"background-repeat: repeat-y"_s << QPoint(15, 85) << page;
    // Tiles of 30 pixels in 100 leave 10, which go between the three of them.
    const QString spaced = tile + u"background-size: 30px 30px; background-repeat: space no-repeat; "_s;
    QTest::newRow("space, in the first tile") << spaced << QPoint(7, 5) << red;
    QTest::newRow("space, in the first gap") << spaced << QPoint(32, 5) << page;
    QTest::newRow("space, in the second tile") << spaced << QPoint(40, 5) << red;
    QTest::newRow("space, last tile reaches the edge") << spaced << QPoint(96, 5) << green;
    // 100 pixels fit three tiles of 30, which grow to 33.3.
    const QString rounded = tile + u"background-size: 30px 30px; background-repeat: round no-repeat; "_s;
    QTest::newRow("round, third tile reaches the edge") << rounded << QPoint(98, 5) << green;
    QTest::newRow("round, first tile is wider than 30") << rounded << QPoint(31, 5) << green;
    QTest::newRow("position") << once + u"background-position: 40px 50px"_s << QPoint(42, 52) << red;
    QTest::newRow("position, nothing before") << once + u"background-position: 40px 50px"_s << QPoint(35, 52) << page;
    QTest::newRow("position at the far side")
        << once + u"background-position: right bottom"_s << QPoint(97, 97) << green;
    QTest::newRow("size") << once + u"background-size: 50px 50px"_s << QPoint(10, 40) << red;
    QTest::newRow("size, outside") << once + u"background-size: 50px 50px"_s << QPoint(10, 60) << page;
    QTest::newRow("cover") << once + u"background-size: cover"_s << QPoint(90, 90) << green;
    QTest::newRow("contain") << once + u"background-size: contain"_s << QPoint(90, 90) << green;
    // The picture starts inside the padding and stops at it; what lies beyond is cut off.
    const QString inset = u"padding: 20px; "_s + once + u"background-size: 20px 20px; "_s;
    QTest::newRow("origin at the content") << inset + u"background-origin: content-box"_s << QPoint(22, 22) << red;
    QTest::newRow("origin at the content, before it")
        << inset + u"background-origin: content-box"_s << QPoint(10, 10) << page;
    const QString content = u"padding: 20px; "_s + tile + u"background-clip: content-box"_s;
    QTest::newRow("clip at the content") << content << QPoint(10, 10) << page;
    QTest::newRow("clip at the content, inside") << content << QPoint(22, 22) << red;
    const QString border = u"border: 10px solid #ffffff; "_s + tile;
    QTest::newRow("the border over the picture") << border << QPoint(5, 5) << white;
    QTest::newRow("the picture under a see-through border")
        << u"border: 10px solid #0000; "_s + tile << QPoint(2, 2) << red;
    QTest::newRow("the picture inside the border") << border << QPoint(12, 12) << red;
    QTest::newRow("round corners cut the picture") << u"border-radius: 40px; "_s + tile << QPoint(2, 2) << page;
    QTest::newRow("round corners leave the middle") << u"border-radius: 40px; "_s + tile << QPoint(52, 52) << red;
    QTest::newRow("round corners of a single picture")
        << u"border-radius: 40px; "_s + tile + u"background-size: 100px 100px"_s << QPoint(2, 2) << page;
    QTest::newRow("a layer without picture")
        << u"background-image: url(images/tile.png), none"_s << QPoint(2, 2) << red;
    QTest::newRow("a tile without size") << tile + u"background-size: 0 0"_s << QPoint(2, 2) << page;
    QTest::newRow("a tile far away") << tile + u"background-position: 1000000000px 0"_s << QPoint(2, 5) << red;
    QTest::newRow("the other half of a tile far away")
        << tile + u"background-position: 1000000000px 0"_s << QPoint(7, 5) << green;
}

void BackgroundTest::pictureColors()
{
    QFETCH(QString, style);
    QFETCH(QPoint, place);
    QFETCH(QColor, expected);

    writePicture(u"images/tile.png"_s, QSize(10, 10));
    const QImage picture = draw(u".tested { %1 }"_s.arg(style));

    QVERIFY(!picture.isNull());
    const QColor actual = picture.pixelColor(place);
    QVERIFY2(isClose(actual, expected), qPrintable(actual.name()));
}

// Both colours of the picture end up mixed in a tile of a thousandth of a pixel; all that matters is that it shows.
void BackgroundTest::aTileTooSmallToSeeStillShows()
{
    writePicture(u"images/tile.png"_s, QSize(10, 10));

    const QImage picture = draw(u".tested { background: url(images/tile.png) 0 0 / 0.001px 0.001px }"_s);

    QVERIFY(!picture.isNull());
    QVERIFY(picture.pixelColor(50, 50) != page);
}

void BackgroundTest::layersLieInTheOrderTheyAreWritten()
{
    writePicture(u"images/tile.png"_s, QSize(10, 10));
    const QString gradient = u"linear-gradient(#ffffff, #ffffff)"_s;
    const QString picture = u"url(images/tile.png) 0 0 / 50px 50px no-repeat"_s;

    const QImage pictureOnTop = draw(u".tested { background: %1, %2; }"_s.arg(picture, gradient));
    QVERIFY(!pictureOnTop.isNull());
    QVERIFY(isClose(pictureOnTop.pixelColor(10, 10), red));
    QVERIFY(isClose(pictureOnTop.pixelColor(70, 70), white));

    const QImage gradientOnTop = draw(u".tested { background: %2, %1; }"_s.arg(picture, gradient));
    QVERIFY(!gradientOnTop.isNull());
    QVERIFY(isClose(gradientOnTop.pixelColor(10, 10), white));

    // A colour under a picture shows where the picture has no pixels.
    const QImage onColor = draw(u".tested { background: %1, #ff00ff; }"_s.arg(picture));
    QVERIFY(isClose(onColor.pixelColor(10, 10), red));
    QVERIFY(isClose(onColor.pixelColor(70, 70), QColor(255, 0, 255)));
}

// The render thread cannot make it, so it has to be there before anything is drawn.
void BackgroundTest::theWindowGetsItsTexturesBeforeDrawing()
{
    QQuickWindow window;
    const ElementItem child(window.contentItem());

    QCOMPARE(window.findChildren<PictureTextures *>().size(), 1);
}

// A window that is not shown loses everything it draws with after each grab, so textures are counted for one.
void BackgroundTest::sameImagesShareOneTexture()
{
    writePicture(u"images/tile.png"_s, QSize(10, 10));
    writePicture(u"images/other.png"_s, QSize(12, 12));
    const QString css = u".box { width: 30px; height: 30px; } .a, .b { background: url(images/tile.png); }"
                        ".b { left: 35px; } .c { background: url(images/other.png); left: 70px; }"_s;
    const QString boxes = u"<div class=\"box a\"></div><div class=\"box b\"></div><div class=\"box c\"></div>"_s;
    QVERIFY(!draw(css, boxes).isNull());

    // One texture for the two elements with the same picture, and one for the other.
    QCOMPARE(PictureTextures::of(*m_window).made(), std::size_t(2));
}

// Frames that move a picture draw it with the texture that a still frame has.
void BackgroundTest::animatingPositionAndSizeMakesNoTextures()
{
    writePicture(u"images/tile.png"_s, QSize(10, 10));
    const QString css = u".tested { background: url(images/tile.png) 0 0 / 10px 10px no-repeat;"
                        " transition: background-position 100ms linear, background-size 100ms linear; }"
                        ".tested:hover { background-position: 60px 60px; background-size: 30px 30px; }"_s;
    QVERIFY(!draw(css, u"<div id=\"moving\" class=\"box tested\"></div>"_s).isNull());
    const PictureTextures &textures = PictureTextures::of(*m_window);
    const std::size_t first = textures.made();
    (void)m_window->grabWindow();
    const std::size_t forOneFrame = textures.made() - first;
    QVERIFY(forOneFrame <= first);

    ElementItem *item = m_screen->item(u"moving"_s);
    QVERIFY(item != nullptr);
    QHoverEvent enter(QEvent::HoverEnter, {5, 5}, {5, 5}, {-1, -1});
    QCoreApplication::sendEvent(item, &enter);
    // The picture is somewhere else in every frame on the way.
    constexpr int frames = 12;
    constexpr int frameMilliseconds = 25;
    for (int frame = 0; frame < frames; ++frame) {
        QTest::qWait(frameMilliseconds);
        Q_EMIT m_window->afterAnimating();
        m_screen->ensurePolished();
        const std::size_t before = textures.made();
        (void)m_window->grabWindow();
        QCOMPARE(textures.made() - before, forOneFrame);
    }
    const QImage after = m_window->grabWindow().scaled(pictureSize);

    QVERIFY(isClose(after.pixelColor(2, 2), page));
    QVERIFY(isClose(after.pixelColor(65, 65), red));
    QVERIFY(isClose(after.pixelColor(85, 85), green));
}

// Thousands of elements with the same picture are drawn together, and nothing runs out of room for them.
void BackgroundTest::manyElementsAreDrawn()
{
    writePicture(u"images/tile.png"_s, QSize(10, 10));
    constexpr int count = 3000;
    QString boxes;
    for (int i = 0; i < count; ++i) {
        boxes += u"<div class=\"small\"></div>"_s;
    }
    const QImage picture = draw(u".small { width: 10px; height: 10px; background: url(images/tile.png); }"
                                "screen { display: grid; grid-template-columns: repeat(10, 10px); }"_s,
                                boxes);

    QVERIFY(!picture.isNull());
    QVERIFY(isClose(picture.pixelColor(2, 2), red));
    QVERIFY(isClose(picture.pixelColor(97, 97), green));
    // One texture, however many elements draw it.
    QCOMPARE(PictureTextures::of(*m_window).made(), std::size_t(1));
}

// ---- Loading

void BackgroundTest::brokenPicturesNameFileAndLine_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("content");
    QTest::addColumn<QString>("file");
    QTest::addColumn<int>("line");

    const auto css = [](const char *name, const QString &text, int line) {
        QTest::newRow(name) << text << QString() << u"style.css"_s << line;
    };
    css("missing", u"\n\na { background: url(images/none.png) }"_s, 3);
    css("outside the folder", u"a { background-image: url(../secret.png) }"_s, 1);
    css("from anywhere", u"\na { background-image: url(C:/secret.png) }"_s, 2);
    css("from the web", u"a { background-image: url(https://example.com/a.png) }"_s, 1);
    css("through a backslash", u"a { background-image: url(..\\secret.png) }"_s, 1);
    css("in a second layer", u"a {\n background: url(images/tile.png), url(images/none.png) }"_s, 2);
    css("not a picture", u"a { background: url(style.css) }"_s, 1);
    css("in a keyframe", u"@keyframes k {\n to { background-image: url(images/none.png) } }"_s, 2);
    css("in a media rule", u"@media (max-width: 1px) {\n a { background-image: url(images/none.png) } }"_s, 2);
    css("negative size", u"a {\n background: url(images/tile.png) 0 0 / -5px 5px }"_s, 2);
    css("clipped to nothing we know", u"a {\n background-clip: letters }"_s, 2);
    QTest::newRow("in a style attribute")
        << QString() << u"<div style=\"background: url(images/none.png)\"></div>"_s << u"layout.html"_s << 3;
}

void BackgroundTest::brokenPicturesNameFileAndLine()
{
    QFETCH(QString, css);
    QFETCH(QString, content);
    QFETCH(QString, file);
    QFETCH(int, line);

    writePicture(u"images/tile.png"_s, QSize(10, 10));
    QFile secret(m_folder->filePath(u"secret.png"_s));
    QVERIFY(secret.open(QIODevice::WriteOnly));
    write(u"style.css"_s, css.toUtf8());
    write(u"layout.html"_s,
          u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head>\n<body><screen name=\"test\">\n%1\n"
          "</screen></body></html>"_s.arg(content)
              .toUtf8());

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file.section(u'/', -1), file);
    QCOMPARE(theme.error().line, line);
    QVERIFY(!theme.error().message.isEmpty());
}

void BackgroundTest::picturesAreFoundNextToTheirStyleSheet()
{
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/css/pictures"_s));
    writePicture(u"css/pictures/tile.png"_s, QSize(10, 10));
    write(u"css/more.css"_s, ".tested { background: url(pictures/tile.png) no-repeat; }");
    write(u"style.css"_s, ".box { position: absolute; width: 100px; height: 100px; }");
    write(u"layout.html"_s,
          "<html><head><link rel=\"stylesheet\" href=\"style.css\"><link rel=\"stylesheet\" href=\"css/more.css\">"
          "</head><body><screen name=\"test\"><div class=\"box tested\"></div></screen></body></html>");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY2(theme.has_value(), qPrintable(theme.has_value() ? QString() : theme.error().message));
}

// A picture that claims to be larger than any memory is refused when it is read, and never made.
void BackgroundTest::picturesAreNamedInsideOtherRules_data()
{
    QTest::addColumn<QString>("css");

    const QString picture = u"background-image: url(images/half.png)"_s;
    QTest::newRow("in @media") << u"@media (min-width: 1px) { .tested { %1 } }"_s.arg(picture);
    QTest::newRow("in @supports") << u"@supports (color: red) { .tested { %1 } }"_s.arg(picture);
    QTest::newRow("in a nested rule") << u".box { &.tested { %1 } }"_s.arg(picture);
}

void BackgroundTest::picturesAreNamedInsideOtherRules()
{
    QFETCH(QString, css);
    writePicture(u"images/half.png"_s, pictureSize);

    const QImage drawn = draw(css);

    QVERIFY(!drawn.isNull());
    QCOMPARE(drawn.pixelColor(pictureSize.width() * 3 / 4, pictureSize.height() / 2), QColor(green));
}

void BackgroundTest::tooLargePicturesAreRefused()
{
    // The header of a PNG for 100,000 by 100,000 pixels, and nothing else.
    const QByteArray header = QByteArray::fromHex("89504e470d0a1a0a0000000d49484452000186a0000186a00806000000a8520bc8");
    write(u"images/huge.png"_s, header);
    write(u"style.css"_s, "a { background: url(images/huge.png) }");
    write(u"layout.html"_s,
          "<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body><screen name=\"test\"></screen>"
          "</body></html>");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().line, 1);
}

QTEST_MAIN(BackgroundTest)
#include "tst_background.moc"
