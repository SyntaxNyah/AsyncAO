// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/style.h"
#include "ui/stylesheet.h"

#include <QRegularExpression>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::ui;

// One property that stands for others, or for one with another name.
class ShorthandsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theyStandForTheirParts_data();
    void theyStandForTheirParts();
    void wordsForSizesAndWeights();
    void harmlessPropertiesAreLeftOut_data();
    void harmlessPropertiesAreLeftOut();
    void mistakesAreStillErrors_data();
    void mistakesAreStillErrors();
    void theSelectionHasColors();
};

void ShorthandsTest::theyStandForTheirParts_data()
{
    QTest::addColumn<QString>("shorthand");
    QTest::addColumn<QString>("parts");

    QTest::newRow("font") << u"font: italic 700 12px/1.5 Arial, 'Two Words'"_s
                          << u"font-style: italic; font-weight: 700; font-size: 12px; line-height: 1.5; "
                             "font-family: Arial, 'Two Words'"_s;
    QTest::newRow("font with spaces around the slash")
        << u"font: 12px / 20px Arial"_s
        << u"font-style: normal; font-weight: normal; font-size: 12px; line-height: 20px; font-family: Arial"_s;
    QTest::newRow("inherited font") << u"font: inherit"_s
                                    << u"font-style: inherit; font-weight: inherit; font-size: inherit; "
                                       "line-height: inherit"_s;
    QTest::newRow("flex-flow") << u"flex-flow: column wrap"_s << u"flex-direction: column; flex-wrap: wrap"_s;
    QTest::newRow("flex-flow with one") << u"flex-flow: wrap"_s << u"flex-direction: row; flex-wrap: wrap"_s;
    QTest::newRow("grid-template") << u"grid-template: 10px 1fr / 2fr 20px"_s
                                   << u"grid-template-areas: none; grid-template-rows: 10px 1fr; "
                                      "grid-template-columns: 2fr 20px"_s;
    QTest::newRow("grid-template with areas")
        << u"grid-template: 'a a' 40px 'b c' / 1fr 2fr"_s
        << u"grid-template-areas: 'a a' 'b c'; grid-template-rows: 40px auto; grid-template-columns: 1fr 2fr"_s;
    QTest::newRow("margin-inline") << u"margin-inline: 1px 2px"_s << u"margin-left: 1px; margin-right: 2px"_s;
    QTest::newRow("padding-block") << u"padding-block: 3px"_s << u"padding-top: 3px; padding-bottom: 3px"_s;
    QTest::newRow("inset-inline-end") << u"inset-inline-end: 3px"_s << u"right: 3px"_s;
    QTest::newRow("border-block-start") << u"border-block-start: 2px solid red"_s << u"border-top: 2px solid red"_s;
    QTest::newRow("border-inline-color") << u"border-inline-color: red blue"_s
                                         << u"border-left-color: red; border-right-color: blue"_s;
    QTest::newRow("inline-size") << u"max-inline-size: 5px"_s << u"max-width: 5px"_s;
    QTest::newRow("text-decoration") << u"text-decoration: underline wavy red 2px"_s
                                     << u"text-decoration-line: underline; text-decoration-style: wavy; "
                                        "text-decoration-color: red; text-decoration-thickness: 2px"_s;
    QTest::newRow("text-decoration with a variable")
        << u"text-decoration: underline var(--c)"_s
        << u"text-decoration-line: underline; text-decoration-style: solid; text-decoration-color: var(--c); "
           "text-decoration-thickness: auto"_s;
    QTest::newRow("line clamp of old browsers") << u"-webkit-line-clamp: 3"_s << u"line-clamp: 3"_s;
}

void ShorthandsTest::theyStandForTheirParts()
{
    QFETCH(QString, shorthand);
    QFETCH(QString, parts);

    const auto actual = parseDeclarations(shorthand);
    const auto expected = parseDeclarations(parts);

    QVERIFY(actual && expected);
    for (const auto &[property, value] : expected->normal.asKeyValueRange()) {
        QCOMPARE(actual->normal.value(property), value);
        QVERIFY2(isKnownProperty(property) && isReadable(property, value), qPrintable(property));
    }
    QVERIFY(actual->normal.size() >= expected->normal.size());
}

void ShorthandsTest::wordsForSizesAndWeights()
{
    constexpr Units units{.fontSize = 10, .rootFontSize = 16, .viewport = {1000, 500}};
    ComputedStyle parent;
    parent.font.setPixelSize(20);
    parent.font.setWeight(QFont::Bold);
    QStringList problems;
    const auto sizeOf = [&](const QString &size) {
        const auto block = parseDeclarations(u"font-size: "_s + size);
        return computeStyle(block.value().normal, parent, units, problems).font.pixelSize();
    };
    QCOMPARE(sizeOf(u"large"_s), 18);
    QCOMPARE(sizeOf(u"larger"_s), 24);
    QCOMPARE(sizeOf(u"smaller"_s), 17);
    const auto weightOf = [&](const QString &weight) {
        const auto block = parseDeclarations(u"font-weight: "_s + weight);
        return static_cast<int>(computeStyle(block.value().normal, parent, units, problems).font.weight());
    };
    QCOMPARE(weightOf(u"bolder"_s), 900);
    QCOMPARE(weightOf(u"lighter"_s), 400);
    QCOMPARE(problems, QStringList());
}

void ShorthandsTest::harmlessPropertiesAreLeftOut_data()
{
    QTest::addColumn<QString>("css");

    QTest::newRow("will-change") << u"will-change: transform"_s;
    QTest::newRow("touch-action") << u"touch-action: none"_s;
    QTest::newRow("scrollbar-width") << u"scrollbar-width: thin"_s;
    QTest::newRow("of one browser") << u"-moz-osx-font-smoothing: grayscale"_s;
}

void ShorthandsTest::harmlessPropertiesAreLeftOut()
{
    QFETCH(QString, css);
    Element element;
    element.tag = u"div"_s;
    StyleSheet sheet;

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"does nothing in"_s));
    QVERIFY(sheet.add(u"style.css"_s, u"div { %1; color: red; }"_s.arg(css)).has_value());

    QCOMPARE(sheet.declarationsFor(element, {}).keys(), QStringList{u"color"_s});
    QVERIFY(sheet.add({}, u"@supports (%1) { div { top: 0; } }"_s.arg(css)).has_value());
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 1);
}

void ShorthandsTest::mistakesAreStillErrors_data()
{
    QTest::addColumn<QString>("css");

    QTest::newRow("typing mistake") << u"colour: red"_s;
    QTest::newRow("font without a family") << u"font: 12px"_s;
    QTest::newRow("font without a size") << u"font: Arial"_s;
    QTest::newRow("unknown line") << u"text-decoration-line: sideways"_s;
    QTest::newRow("unknown direction") << u"flex-flow: sideways"_s;
    QTest::newRow("margin of a colour") << u"margin-inline-color: red"_s;
}

void ShorthandsTest::mistakesAreStillErrors()
{
    QFETCH(QString, css);
    StyleSheet sheet;

    QVERIFY(!sheet.add({}, u"div { %1; }"_s.arg(css)).has_value());
}

void ShorthandsTest::theSelectionHasColors()
{
    Element element;
    element.tag = u"input"_s;
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"input::selection { background: red; color: blue; }"_s).has_value());

    const Declarations declarations = sheet.declarationsFor(element, {});

    QCOMPARE(declarations.value(u"--selection-bg"_s), u"red"_s);
    QCOMPARE(declarations.value(u"--selection-color"_s), u"blue"_s);
    QCOMPARE(declarations.size(), 2);
    QVERIFY(!sheet.add({}, u"input::selection { width: 5px; }"_s).has_value());
}

QTEST_MAIN(ShorthandsTest)
#include "tst_shorthands.moc"
