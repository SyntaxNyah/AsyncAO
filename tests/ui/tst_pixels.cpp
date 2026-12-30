// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/screen.h"

#include <QImage>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pageSize(200, 160);
const QColor page(0, 0, 255);

// Graphics cards round differently.
bool isClose(const QColor &a, const QColor &b)
{
    constexpr int tolerance = 3;
    return std::abs(a.red() - b.red()) <= tolerance && std::abs(a.green() - b.green()) <= tolerance
        && std::abs(a.blue() - b.blue()) <= tolerance;
}

// Everything in the picture that differs from the page.
QImage foundIn(const QImage &picture, const QRect &area)
{
    QRect found;
    for (int y = area.top(); y <= area.bottom(); ++y) {
        for (int x = area.left(); x <= area.right(); ++x) {
            if (!isClose(picture.pixelColor(x, y), page)) {
                found |= QRect(x, y, 1, 1);
            }
        }
    }
    return picture.copy(found);
}

} // namespace

// Sharp edges, borders and letters. It runs once for each of several scales of the screen.
class PixelsTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void everyEdgeIsSharp_data();
    void everyEdgeIsSharp();
    void bordersAreWholePixels_data();
    void bordersAreWholePixels();
    void aSoftEdgeTakesNoColorFromOtherBorders();
    void aCircleIsFilledToItsMiddle_data();
    void aCircleIsFilledToItsMiddle();
    void lettersLookTheSameEverywhere();
    void scrolledPagesStaySharp();

private:
    // With as many pixels as the screen has.
    [[nodiscard]] QImage draw(const QString &css, const QString &markup);
    [[nodiscard]] double ratio() const { return m_window->effectiveDevicePixelRatio(); }

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
};

QImage PixelsTest::draw(const QString &css, const QString &markup)
{
    m_window.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QImage green(4, 4, QImage::Format_RGB32);
    green.fill(QColor(0, 255, 0));
    if (!green.save(m_folder->filePath(u"green.png"_s))) {
        return {};
    }
    const auto write = [this](const QString &name, const QString &content) {
        QFile file(m_folder->filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(content.toUtf8()) > 0;
    };
    const QString base = u"screen { display: block; background-color: #0000ff; }\n"_s;
    const QString layout = u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body>"
                           "<screen name=\"test\">%1</screen></body></html>"_s;
    if (!write(u"style.css"_s, base + css) || !write(u"layout.html"_s, layout.arg(markup))) {
        return {};
    }
    const LoadedTheme theme = loadTheme(m_folder->path());
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return {};
    }
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(pageSize);
    auto *screen = new Screen(*theme, u"test"_s, {}, m_window->contentItem());
    screen->setSize(pageSize);
    return m_window->grabWindow();
}

void PixelsTest::everyEdgeIsSharp_data()
{
    QTest::addColumn<QString>("css");
    QTest::newRow("between pixels") << u"#a { margin: 7px 0 0 3px; width: 31px; height: 17px; }"_s;
    QTest::newRow("fractions") << u"#a { margin: 7.3px 0 0 3.7px; width: 31.4px; height: 17.6px; }"_s;
    QTest::newRow("a border below") << u"#a { margin: 7px; height: 21px; border-bottom: 1px solid #ff0000; }"_s;
    QTest::newRow("borders") << u"#a { margin: 3.3px; height: 21px; border: 1.7px solid #ff0000; }"_s;
    QTest::newRow("one in another")
        << u"#a { margin: 3.3px; padding: 5.3px; } #b { height: 9.1px; border: 1px solid #ff0000; }"_s;
    QTest::newRow("thirds") << u"#a { display: grid; width: 100px; grid-template-columns: repeat(3, 1fr); } "
                               "#b, #c, #d { height: 13.3px; background-color: #ff0000; }"_s;
    QTest::newRow("an outline") << u"#a { margin: 9.3px; height: 21.3px; outline: 1.3px solid #ff0000; }"_s;
    QTest::newRow("a gradient") << u"#a { margin: 3.3px; height: 21.3px; border: 1px solid #ff0000; "
                                   "background: linear-gradient(#00ff00, #00ff00); }"_s;
    QTest::newRow("a gradient inside") << u"#a { margin: 3.3px; height: 21.3px; padding: 3.4px; background: "
                                          "linear-gradient(#ff0000, #ff0000) content-box, #00ff00; }"_s;
    QTest::newRow("a picture") << u"#a { margin: 3.3px; height: 21.3px; width: 40.4px; border: 1px solid #ff0000; "
                                  "background: url(green.png) 0 0 / 100% 100%; }"_s;
    QTest::newRow("cut off") << u"#a { margin: 3.3px; height: 21.3px; overflow: hidden; } "
                                "#b { height: 90px; border: 1px solid #ff0000; }"_s;
}

void PixelsTest::everyEdgeIsSharp()
{
    QFETCH(QString, css);

    const QImage picture = draw(u"#a { background-color: #00ff00; }\n"_s + css,
                                u"<div id=\"a\"><div id=\"b\"></div><div id=\"c\"></div><div id=\"d\"></div></div>"_s);

    QVERIFY(!picture.isNull());
    const QList<QColor> known{page, QColor(0, 255, 0), QColor(255, 0, 0)};
    qsizetype mixed = 0;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            const QColor color = picture.pixelColor(x, y);
            if (std::ranges::none_of(known, [&color](const QColor &one) { return isClose(color, one); })) {
                ++mixed;
            }
        }
    }
    QCOMPARE(mixed, 0);
}

void PixelsTest::bordersAreWholePixels_data()
{
    QTest::addColumn<double>("width");
    QTest::newRow("a hair") << 0.2;
    QTest::newRow("one") << 1.0;
    QTest::newRow("two") << 2.0;
    QTest::newRow("in between") << 2.7;
}

void PixelsTest::bordersAreWholePixels()
{
    QFETCH(double, width);

    const QImage picture = draw(u"#a { margin: 5.3px; height: 30px; border-top: %1px solid #ff0000; }"_s.arg(width),
                                u"<div id=\"a\"></div>"_s);

    QVERIFY(!picture.isNull());
    int rows = 0;
    for (int y = 0; y < picture.height(); ++y) {
        rows += isClose(picture.pixelColor(picture.width() / 2, y), Qt::red) ? 1 : 0;
    }
    QCOMPARE(rows, std::max(1, static_cast<int>(width * ratio())));
}

// What moves by itself can still lie between two pixels.
void PixelsTest::aSoftEdgeTakesNoColorFromOtherBorders()
{
    const QImage picture = draw(u"#a { width: 60px; height: 30px; background-color: #0000ff; "
                                "border-bottom: 4px solid #ff0000; transform: translate(10.3px, 10.3px); }"_s,
                                u"<div id=\"a\"></div>"_s);

    QVERIFY(!picture.isNull());
    const int middle = static_cast<int>(25 * ratio());
    for (int y = 0; y < middle; ++y) {
        QVERIFY(isClose(picture.pixelColor(middle, y), page));
    }
    QVERIFY(!foundIn(picture, picture.rect()).isNull());
}

void PixelsTest::aCircleIsFilledToItsMiddle_data()
{
    QTest::addColumn<int>("size");
    // One of them has a pixel in its very middle at every scale.
    for (const int size : {12, 13, 14, 15}) {
        QTest::newRow(qPrintable(QString::number(size))) << size;
    }
}

void PixelsTest::aCircleIsFilledToItsMiddle()
{
    QFETCH(int, size);

    const QImage picture = draw(u"#a { margin: 8px; width: %1px; height: %1px; border: 1px solid #ff0000; "
                                "border-radius: 999px; background-color: #00ff00; }"_s.arg(size),
                                u"<div id=\"a\"></div>"_s);

    QVERIFY(!picture.isNull());
    const QPoint middle = (QPointF(8 + size / 2.0, 8 + size / 2.0) * ratio()).toPoint();
    for (int y = -2; y <= 2; ++y) {
        for (int x = -2; x <= 2; ++x) {
            QCOMPARE(picture.pixelColor(middle + QPoint(x, y)), QColor(0, 255, 0));
        }
    }
}

void PixelsTest::lettersLookTheSameEverywhere()
{
    const QImage picture = draw(u"div { position: absolute; left: 10px; color: #ffffff; font-size: 12px; } "
                                "#a { top: 10px; } #b { top: 50.3px; } #c { top: 91px; } #d { top: 130.6px; }"_s,
                                u"<div id=\"a\">HOTKEYS</div><div id=\"b\">HOTKEYS</div>"
                                "<div id=\"c\">HOTKEYS</div><div id=\"d\">HOTKEYS</div>"_s);

    QVERIFY(!picture.isNull());
    const int part = picture.height() / 4;
    const auto lettersIn = [&](int index) {
        return foundIn(picture, {0, part * index, picture.width(), part}).convertToFormat(QImage::Format_RGB32);
    };
    const QImage first = lettersIn(0);
    QVERIFY(!first.isNull());
    for (int i = 1; i < 4; ++i) {
        QCOMPARE(lettersIn(i), first);
    }
}

void PixelsTest::scrolledPagesStaySharp()
{
    const QImage before = draw(u"#a { height: 100px; overflow-y: scroll; } "
                               ".row { height: 10.3px; border-bottom: 1px solid #ff0000; }"_s,
                               u"<div id=\"a\">%1</div>"_s.arg(u"<div class=\"row\"></div>"_s.repeated(60)));
    QVERIFY(!before.isNull());

    // Enough to scroll in, without showing it.
    m_window->create();
    constexpr QPoint step(0, -120);
    QTest::wheelEvent(m_window.get(), QPointF(50, 50), step);

    // Also while it is on its way.
    constexpr int pictures = 12;
    bool hasMoved = false;
    for (int i = 0; i < pictures; ++i) {
        // Windows asks for no frames while there is no monitor.
        Q_EMIT m_window->afterAnimating();
        const QImage picture = m_window->grabWindow();
        hasMoved = hasMoved || picture.convertToFormat(before.format()) != before;
        for (int y = 0; y < picture.height(); ++y) {
            const QColor color = picture.pixelColor(picture.width() / 2, y);
            QVERIFY2(isClose(color, page) || isClose(color, Qt::red), qPrintable(color.name()));
        }
        constexpr int pause = 20;
        QTest::qWait(pause);
    }
    QVERIFY(hasMoved);
}

QTEST_MAIN(PixelsTest)

#include "tst_pixels.moc"
