// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "drawtheme.h"

#include <QTest>

using namespace Qt::StringLiterals;

namespace {

// Where pixels of about this colour lie; empty when there are none.
QRect areaOf(const QImage &picture, const QColor &color)
{
    QRect area;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            if (isClose(picture.pixelColor(x, y), color)) {
                area |= QRect(x, y, 1, 1);
            }
        }
    }
    return area;
}

QImage drawText(const QString &style, const QString &text)
{
    return draw(u".tested { color: #ffffff; font-size: 20px; line-height: 30px; %1 }"_s.arg(style),
                u"<div class=\"box tested\">%1</div>"_s.arg(text));
}

} // namespace

// How text is laid out and drawn. The page is blue and the letters are white.
class TextTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void linesFollowTheirStyle_data();
    void linesFollowTheirStyle();
    void aBlurredShadowIsSoft();
    void aStrokeLiesAroundTheLetters();
    void theFillColorIsThatOfTheLetters();
    void theFirstLineIsIndented();
    void balancedLinesAreEquallyLong();
};

void TextTest::linesFollowTheirStyle_data()
{
    QTest::addColumn<QString>("style");
    QTest::addColumn<int>("fewest");
    QTest::addColumn<int>("most");

    // How many rows of pixels are red.
    const QString red = u"text-decoration: underline #ff0000 "_s;
    QTest::newRow("thin") << red + u"2px"_s << 1 << 3;
    QTest::newRow("thick") << red + u"8px"_s << 7 << 9;
    QTest::newRow("double") << red + u"3px double"_s << 8 << 10;
    QTest::newRow("wavy") << red + u"3px wavy"_s << 5 << 14;
    QTest::newRow("dotted") << red + u"8px dotted"_s << 4 << 8;
    QTest::newRow("over and under") << u"text-decoration: underline overline #ff0000 2px"_s << 16 << 30;
    QTest::newRow("through") << u"text-decoration: line-through #ff0000 4px"_s << 3 << 5;
    QTest::newRow("none") << u"text-decoration: none #ff0000 4px"_s << 0 << 0;
}

void TextTest::linesFollowTheirStyle()
{
    QFETCH(QString, style);
    QFETCH(int, fewest);
    QFETCH(int, most);

    const QRect red = areaOf(drawText(style, u"nnnn"_s), Qt::red);

    QVERIFY2(red.height() >= fewest && red.height() <= most, qPrintable(QString::number(red.height())));
}

void TextTest::aBlurredShadowIsSoft()
{
    // The shadow is far enough away to be seen on its own.
    const QImage sharp = drawText(u"text-shadow: 0 50px #ff0000"_s, u"MMMM"_s).copy(0, 40, 100, 50);
    const QImage soft = drawText(u"text-shadow: 0 50px 12px #ff0000"_s, u"MMMM"_s).copy(0, 40, 100, 50);

    QVERIFY(!areaOf(sharp, Qt::red).isEmpty());
    QVERIFY(areaOf(soft, Qt::red).isEmpty());
    int reddest = 0;
    for (int x = 0; x < soft.width(); ++x) {
        reddest = std::max(reddest, soft.pixelColor(x, 25).red());
    }
    constexpr int faint = 60;
    QVERIFY2(reddest > faint, qPrintable(QString::number(reddest)));
}

void TextTest::aStrokeLiesAroundTheLetters()
{
    const QImage plain = drawText({}, u"I"_s);
    const QImage stroked = drawText(u"-webkit-text-stroke: 6px #ff0000"_s, u"I"_s);

    QVERIFY(areaOf(plain, Qt::red).isEmpty());
    // Half of it lies outside the letter.
    QVERIFY(areaOf(stroked, Qt::red).height() >= areaOf(plain, Qt::white).height() + 4);
}

void TextTest::theFillColorIsThatOfTheLetters()
{
    const QImage picture = drawText(u"-webkit-text-fill-color: #ff0000"_s, u"MMM"_s);

    QVERIFY(!areaOf(picture, Qt::red).isEmpty());
    QVERIFY(areaOf(picture, Qt::white).isEmpty());
}

void TextTest::theFirstLineIsIndented()
{
    const QImage picture = drawText(u"text-indent: 40px"_s, u"MMM MMM"_s);

    const QRect first = areaOf(picture.copy(0, 0, 100, 30), Qt::white);
    const QRect second = areaOf(picture.copy(0, 30, 100, 30), Qt::white);
    QVERIFY(first.left() >= 40);
    QVERIFY(second.left() >= 0 && second.left() < 5);
}

void TextTest::balancedLinesAreEquallyLong()
{
    const auto widthOf = [](const QImage &picture, int line) {
        return areaOf(picture.copy(0, line * 30, 100, 30), Qt::white).width();
    };
    // As many words as put a single one in the second line, whatever font this computer has.
    constexpr int mostWords = 50;
    QString text = u"i"_s;
    QImage plain = drawText({}, text);
    for (int words = 1; words < mostWords && widthOf(plain, 1) <= 0; ++words) {
        text += u" i"_s;
        plain = drawText({}, text);
    }
    const QImage balanced = drawText(u"text-wrap: balance"_s, text);

    QVERIFY(widthOf(plain, 0) - widthOf(plain, 1) > widthOf(balanced, 0) - widthOf(balanced, 1));
    QVERIFY(widthOf(balanced, 1) > 0);
    QVERIFY(std::abs(widthOf(balanced, 0) - widthOf(balanced, 1)) < 15);
}

QTEST_MAIN(TextTest)
#include "tst_text.moc"
