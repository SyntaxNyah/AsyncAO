// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/borderimage.h"
#include "ui/picturenode.h"
#include "ui/screen.h"
#include "ui/tiling.h"

#include <QImage>
#include <QPainter>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

#include <array>
#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pageSize(100, 100);
// The frame picture has three by three cells of this size, each with its own colour. The cells on the edges are
// split: their second half along the edge is white.
constexpr int cell = 10;
constexpr int cells = 3;
// Graphics cards round differently.
constexpr int tolerance = 3;

const QColor page(0, 0, 255);
const QColor white(255, 255, 255);
const QColor topLeft(255, 0, 0);
const QColor top(0, 255, 0);
const QColor topRight(255, 255, 0);
const QColor left(255, 0, 255);
const QColor middle(0, 255, 255);
const QColor right(128, 0, 0);
const QColor bottomLeft(0, 128, 0);
const QColor bottom(128, 128, 0);
const QColor bottomRight(128, 0, 128);

bool isClose(const QColor &a, const QColor &b)
{
    return std::abs(a.red() - b.red()) <= tolerance && std::abs(a.green() - b.green()) <= tolerance
        && std::abs(a.blue() - b.blue()) <= tolerance;
}

const Units someUnits{.fontSize = 16, .rootFontSize = 16, .viewport = {1000, 1000}};

QImage framePicture()
{
    const std::array<std::array<QColor, cells>, cells> colors{
        {{topLeft, top, topRight}, {left, middle, right}, {bottomLeft, bottom, bottomRight}}};
    QImage picture(cells * cell, cells * cell, QImage::Format_RGB32);
    QPainter painter(&picture);
    for (int row = 0; row < cells; ++row) {
        for (int column = 0; column < cells; ++column) {
            const QRect area(column * cell, row * cell, cell, cell);
            painter.fillRect(area, colors.at(static_cast<std::size_t>(row)).at(static_cast<std::size_t>(column)));
            if (column == 1 && row != 1) {
                painter.fillRect(area.adjusted(cell / 2, 0, 0, 0), white);
            }
        }
    }
    return picture;
}

} // namespace

// Border pictures: what themes can write, how they are cut up, and how they are drawn.
class BorderImageTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void init();

    void shorthandSetsEveryPart_data();
    void shorthandSetsEveryPart();
    void wrongValuesAreRefused_data();
    void wrongValuesAreRefused();
    void hostileSizesMakeAtMostNinePieces_data();
    void hostileSizesMakeAtMostNinePieces();

    void frameColors_data();
    void frameColors();
    void oneTextureDrawsAllFrames();
    void aMissingPictureNamesFileAndLine();

private:
    void write(const QString &name, const QByteArray &content);
    [[nodiscard]] LoadedTheme load(const QString &css, const QString &markup);
    QImage draw(const QString &css, const QString &markup);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
};

void BorderImageTest::init()
{
    m_window.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme"_s));
    QVERIFY(framePicture().save(m_folder->filePath(u"theme/frame.png"_s)));
}

void BorderImageTest::write(const QString &name, const QByteArray &content)
{
    QFile file(m_folder->filePath(u"theme/"_s + name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

LoadedTheme BorderImageTest::load(const QString &css, const QString &markup)
{
    const QString base = u"screen { display: block; background-color: #0000ff; }"
                         ".box { position: absolute; left: 0; top: 0; width: 100px; height: 100px; }\n"_s;
    write(u"style.css"_s, (base + css).toUtf8());
    write(u"layout.html"_s,
          u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body><screen name=\"test\">%1</screen>"
          "</body></html>"_s.arg(markup)
              .toUtf8());
    return loadTheme(m_folder->filePath(u"theme"_s));
}

QImage BorderImageTest::draw(const QString &css, const QString &markup)
{
    const LoadedTheme theme = load(css, markup);
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return {};
    }
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(pageSize);
    auto *screen = new Screen(*theme, u"test"_s, {}, m_window->contentItem());
    screen->setSize(pageSize);
    return m_window->grabWindow().scaled(pageSize);
}

void BorderImageTest::shorthandSetsEveryPart_data()
{
    QTest::addColumn<QString>("value");
    QTest::addColumn<QString>("source");
    QTest::addColumn<QString>("slice");
    QTest::addColumn<QString>("width");
    QTest::addColumn<QString>("outset");
    QTest::addColumn<QString>("repeat");

    const QString picture = u"url(a.png)"_s;
    QTest::newRow("nothing") << u"none"_s << u"none"_s << u"100%"_s << u"1"_s << u"0"_s << u"stretch"_s;
    QTest::newRow("picture and slice") << u"url(a.png) 10"_s << picture << u"10"_s << u"1"_s << u"0"_s << u"stretch"_s;
    QTest::newRow("all of it") << u"url(a.png) 10 20% fill / 5px 2 / 1 2px round space"_s << picture << u"10 20% fill"_s
                               << u"5px 2"_s << u"1 2px"_s << u"round space"_s;
    QTest::newRow("another order") << u"repeat 12/auto url(a.png)"_s << picture << u"12"_s << u"auto"_s << u"0"_s
                                   << u"repeat"_s;
    QTest::newRow("no width") << u"url(a.png) 12 // 3px"_s << picture << u"12"_s << u"1"_s << u"3px"_s << u"stretch"_s;
}

void BorderImageTest::shorthandSetsEveryPart()
{
    QFETCH(QString, value);
    QFETCH(QString, source);
    QFETCH(QString, slice);
    QFETCH(QString, width);
    QFETCH(QString, outset);
    QFETCH(QString, repeat);

    const QHash<QString, QString> declarations = borderImageDeclarations(value);

    QCOMPARE(declarations.value(u"border-image-source"_s), source);
    QCOMPARE(declarations.value(u"border-image-slice"_s), slice);
    QCOMPARE(declarations.value(u"border-image-width"_s), width);
    QCOMPARE(declarations.value(u"border-image-outset"_s), outset);
    QCOMPARE(declarations.value(u"border-image-repeat"_s), repeat);
}

void BorderImageTest::wrongValuesAreRefused_data()
{
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("text");

    QTest::newRow("gradient as source") << u"source"_s << u"linear-gradient(red, blue)"_s;
    QTest::newRow("negative slice") << u"slice"_s << u"-1"_s;
    QTest::newRow("slice with a unit") << u"slice"_s << u"10px"_s;
    QTest::newRow("endless slice") << u"slice"_s << u"inf"_s;
    QTest::newRow("no slice") << u"slice"_s << u"fill"_s;
    QTest::newRow("five slices") << u"slice"_s << u"1 2 3 4 5"_s;
    QTest::newRow("negative width") << u"width"_s << u"-2px"_s;
    QTest::newRow("outset in percent") << u"outset"_s << u"10%"_s;
    QTest::newRow("automatic outset") << u"outset"_s << u"auto"_s;
    QTest::newRow("three repeats") << u"repeat"_s << u"round round round"_s;
    QTest::newRow("unknown repeat") << u"repeat"_s << u"mirror"_s;
}

void BorderImageTest::wrongValuesAreRefused()
{
    QFETCH(QString, property);
    QFETCH(QString, text);

    BorderImage frame;
    const bool isRead = property == u"source" ? readBorderImageSource(text, frame)
        : property == u"slice"                ? readBorderImageSlice(text, frame)
        : property == u"width"                ? readBorderImageWidth(text, someUnits, frame)
        : property == u"outset"               ? readBorderImageOutset(text, someUnits, frame)
                                              : readBorderImageRepeat(text, frame);

    QVERIFY(!isRead);
    QCOMPARE(frame, BorderImage{});
}

void BorderImageTest::hostileSizesMakeAtMostNinePieces_data()
{
    QTest::addColumn<QString>("slice");
    QTest::addColumn<QString>("width");
    QTest::addColumn<QSizeF>("box");

    const QSizeF usual(100, 100);
    QTest::newRow("huge slices") << u"1e300 fill"_s << u"10px"_s << usual;
    QTest::newRow("huge widths") << u"10 fill"_s << u"999999999999px"_s << usual;
    QTest::newRow("tiny slices") << u"1e-300 fill"_s << u"40px"_s << usual;
    QTest::newRow("tiny widths") << u"10 fill"_s << u"0.000001px"_s << usual;
    QTest::newRow("no size") << u"10 fill"_s << u"10px"_s << QSizeF(0, 0);
    QTest::newRow("a huge element") << u"1 fill"_s << u"1px"_s << QSizeF(1e9, 1e9);
}

void BorderImageTest::hostileSizesMakeAtMostNinePieces()
{
    QFETCH(QString, slice);
    QFETCH(QString, width);
    QFETCH(QSizeF, box);
    constexpr qsizetype mostPieces = 9;

    ComputedStyle style;
    style.borderImage.picture = u"a.png"_s;
    style.borderImage.repeatX = BorderImageRepeat::Round;
    style.borderImage.repeatY = BorderImageRepeat::Space;
    QVERIFY(readBorderImageSlice(slice, style.borderImage));
    QVERIFY(readBorderImageWidth(width, someUnits, style.borderImage));

    const QList<BorderSlice> pieces = sliceBorderImage(style, box, {30, 30}, 1);

    QVERIFY(pieces.size() <= mostPieces);
    for (const BorderSlice &piece : pieces) {
        QVERIFY(std::isfinite(piece.tiling.tile.width()) && std::isfinite(piece.tiling.tile.height()));
        QVERIFY(std::isfinite(piece.tiling.origin.x()) && std::isfinite(piece.tiling.origin.y()));
    }
}

void BorderImageTest::frameColors_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QList<QPoint>>("points");
    QTest::addColumn<QList<QColor>>("colors");

    const auto row = [](const char *name, const QString &css, const QList<QPoint> &points,
                        const QList<QColor> &colors) { QTest::newRow(name) << css << points << colors; };
    const QString frame = u".tested { border: 20px solid black; border-image: url(frame.png) 10%1; }"_s;
    // Right next to the cuts, where a neighbouring cell would show if pictures were read too far.
    row("stretched", frame.arg(u""_s),
        {{1, 1},
         {19, 19},
         {21, 1},
         {45, 19},
         {55, 1},
         {81, 1},
         {1, 21},
         {98, 50},
         {19, 81},
         {55, 99},
         {99, 99},
         {50, 50}},
        {topLeft, topLeft, top, top, white, topRight, left, right, bottomLeft, white, bottomRight, page});
    row("filled", frame.arg(u" fill"_s), {{50, 50}, {21, 21}, {78, 78}}, {middle, middle, middle});
    // Three whole tiles of 20 by 20 fit between the corners.
    row("round", frame.arg(u" round"_s), {{22, 5}, {32, 5}, {42, 5}, {52, 5}, {62, 5}, {72, 5}},
        {top, white, top, white, top, white});
    row("repeat", frame.arg(u" repeat; width: 90px"_s), {{22, 5}, {32, 5}, {40, 5}, {50, 5}, {62, 5}},
        {top, white, top, white, top});
    row("space", frame.arg(u" space; width: 90px"_s), {{21, 5}, {26, 5}, {39, 5}, {45, 5}, {49, 5}, {68, 5}},
        {page, top, white, page, top, page});
    row("own widths", u".tested { border-image: url(frame.png) 10 / 10px 30px; }"_s,
        {{29, 9}, {31, 5}, {5, 11}, {50, 50}}, {topLeft, top, left, page});
    row("automatic width", u".tested { border-image: url(frame.png) 10 / auto; }"_s, {{9, 9}, {11, 5}}, {topLeft, top});
    row("outset",
        u".tested { left: 10px; top: 10px; width: 80px; height: 80px; border-image: url(frame.png) 10 / "
        "20px / 10px; }"_s,
        {{1, 1}, {98, 98}, {19, 19}, {21, 21}}, {topLeft, bottomRight, topLeft, page});
    // Widths that would run into each other are made narrower.
    row("too wide", u".tested { border-image: url(frame.png) 10 / 200px; }"_s, {{25, 25}, {75, 75}},
        {topLeft, bottomRight});
    row("nothing without a border width", u".tested { border-image: url(frame.png) 10; }"_s, {{1, 1}}, {page});
    row("over the background",
        u".tested { border: 20px solid black; background: #ffffff; "
        "border-image: url(frame.png) 10; }"_s,
        {{10, 10}, {50, 50}}, {topLeft, white});
}

void BorderImageTest::frameColors()
{
    QFETCH(QString, css);
    QFETCH(QList<QPoint>, points);
    QFETCH(QList<QColor>, colors);

    const QImage picture = draw(css, u"<div class=\"box tested\"></div>"_s);

    QVERIFY(!picture.isNull());
    for (qsizetype i = 0; i < points.size(); ++i) {
        const QColor found = picture.pixelColor(points.at(i));
        QVERIFY2(isClose(found, colors.at(i)),
                 qPrintable(u"%1 at %2, %3"_s.arg(found.name()).arg(points.at(i).x()).arg(points.at(i).y())));
    }
}

void BorderImageTest::oneTextureDrawsAllFrames()
{
    constexpr int count = 3000;
    const QString css = u"screen { display: grid; grid-template-columns: repeat(10, 10px); }"
                        ".small { width: 10px; height: 10px; border-image: url(frame.png) 10 fill / 2px; }"_s;

    const QImage picture = draw(css, u"<div class=\"small\"></div>"_s.repeated(count));

    QVERIFY(!picture.isNull());
    QVERIFY(isClose(picture.pixelColor(1, 1), topLeft));
    QVERIFY(isClose(picture.pixelColor(95, 95), middle));
    QCOMPARE(PictureTextures::of(*m_window).made(), std::size_t(1));
}

void BorderImageTest::aMissingPictureNamesFileAndLine()
{
    const LoadedTheme theme = load(u"\n.box { border-image: url(none.png) 10 }"_s, {});

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file.section(u'/', -1), u"style.css"_s);
    QCOMPARE(theme.error().line, 3);
}

QTEST_MAIN(BorderImageTest)

#include "tst_borderimage.moc"
