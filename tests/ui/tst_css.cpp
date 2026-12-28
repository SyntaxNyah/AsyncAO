// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/markup.h"
#include "ui/motion.h"
#include "ui/style.h"
#include "ui/stylesheet.h"
#include "ui/values.h"

#include <QElapsedTimer>
#include <QFontMetricsF>
#include <QTest>

#include <array>
#include <numbers>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr Units units{.fontSize = 10, .rootFontSize = 16, .viewport = {1000, 500}};

ComputedStyle styleFrom(const QString &css, const ComputedStyle &parent = {})
{
    QStringList problems;
    ComputedStyle style = computeStyle(parseDeclarations(css).value().normal, parent, units, problems);
    if (!problems.isEmpty()) {
        qWarning() << problems;
    }
    return style;
}

// The elements of a page for the selector tests; Edge answered the same questions for the same markup.
QString selectorPage()
{
    return QStringLiteral(
        "<div id=\"root\">"
        "<div id=\"a\" class=\"x y\" data-k=\"alpha beta\" lang=\"en-US\">"
        "<p id=\"a1\" class=\"x\">one</p>"
        "<span id=\"a2\"></span>"
        "<p id=\"a3\" data-k=\"Beta\" lang=\"en\">three</p>"
        "<p id=\"a4\" class=\"y\"></p>"
        "<b id=\"a5\">five</b>"
        "<p id=\"a6\" data-k=\"alphabet\" lang=\"english\">six</p>"
        "<i id=\"a7\">seven</i>"
        "</div>"
        "<div id=\"b\" data-k=\"\">"
        "<i id=\"b1\" class=\"x\">only</i>"
        "</div>"
        "<div id=\"c\" class=\"y\">"
        "<ul id=\"c0\"><li id=\"c1\">1</li><li id=\"c2\" class=\"x\">2</li><li id=\"c3\">3</li><li id=\"c4\" "
        "class=\"x\">4</li><li id=\"c5\">5</li><li id=\"c6\">6</li><li id=\"c7\" class=\"x\">7</li></ul>"
        "<p id=\"c8\" data-k=\"a-b\">text <em id=\"c9\">em</em> more</p>"
        "<em id=\"c10\">text first</em>"
        "<section id=\"c11\"><div id=\"c12\"></div><div id=\"c13\" class=\"x\"></div></section>"
        "</div>"
        "</div>");
}

void collectIds(const Element &element, QList<const Element *> &found)
{
    for (const auto &child : element.children) {
        if (!child->id.isEmpty()) {
            found.append(child.get());
        }
        collectIds(*child, found);
    }
}

// The ids, in the order of the page, of the elements that a selector reaches.
QString reachedBy(const QString &selector, const Element &page)
{
    StyleSheet sheet;
    if (const auto added = sheet.add({}, selector + u" { color: red }"_s); !added) {
        return u"ERROR "_s + added.error().message;
    }
    QList<const Element *> elements;
    collectIds(page, elements);
    QStringList ids;
    for (const Element *element : std::as_const(elements)) {
        if (element->id != u"root" && sheet.declarationsFor(*element, {}).contains(u"color"_s)) {
            ids.append(element->id);
        }
    }
    return ids.join(u',');
}

QPointF moved(const ComputedStyle &style)
{
    return toMatrix(style.transform, {100, 100}).map(QPointF(0, 0));
}

} // namespace

class CssTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void lengths_data();
    void lengths();
    void colors_data();
    void colors();
    void transforms_data();
    void transforms();
    void nonsenseIsNotRead_data();
    void nonsenseIsNotRead();
    void variablesCanNameEachOther();
    void circularVariablesAreEmpty();
    void unreadableValuesAreReported();
    void loadErrorsNameTheLine_data();
    void loadErrorsNameTheLine();
    void theMoreSpecificRuleWins();
    void hoveredElementsKeepTheirOtherRules();
    void aPlaceholderHasItsOwnRules();
    void theCaretColorIsInherited();
    void childrenAreStyledAgainWhenWhatTheyTakeChanges_data();
    void childrenAreStyledAgainWhenWhatTheyTakeChanges();
    void selectorsSeeAttributes_data();
    void selectorsSeeAttributes();
    void selectorsSeeTheStateOfOtherElements();
    void selectorsMatchLikeABrowser_data();
    void selectorsMatchLikeABrowser();
    void selectorsCountTheirSpecificity_data();
    void selectorsCountTheirSpecificity();
    void focusSelectorsNeedTheirStates();
    void hasLooksInside_data();
    void hasLooksInside();
    void layersComeInOrder_data();
    void layersComeInOrder();
    void containersAnswerForTheirSize_data();
    void containersAnswerForTheirSize();
    void selectorsWithStatesAreFound_data();
    void selectorsWithStatesAreFound();
    void emptinessCountsText();
    void manySiblingsAreCountedOnce();
    void selectorsOfHostileThemesAreRefused_data();
    void selectorsOfHostileThemesAreRefused();
    void brokenSelectorsAreErrors_data();
    void brokenSelectorsAreErrors();
    void theCascadeFollowsABrowser_data();
    void theCascadeFollowsABrowser();
    void theStyleAttributeKeepsItsPlace_data();
    void theStyleAttributeKeepsItsPlace();
    void revertGivesWhatOurOwnRulesSay();
    void brokenNestingIsAnError_data();
    void brokenNestingIsAnError();
    void mediaQueriesMatchLikeABrowser_data();
    void mediaQueriesMatchLikeABrowser();
    void mediaQueriesAskAboutTheEnvironment();
    void supportsAsksWhatWeCanDo_data();
    void supportsAsksWhatWeCanDo();
    void conditionsInsideRules();
    void brokenConditionsAreErrors_data();
    void brokenConditionsAreErrors();
    void colorsAreTheOnesOfABrowser_data();
    void colorsAreTheOnesOfABrowser();
    void sizesThatMixAreWorkedOutLater_data();
    void sizesThatMixAreWorkedOutLater();
    void letterUnitsFollowTheFont();
    void numbersCanBeWorkedOut();
    void lightDarkFollowsTheScheme();
    void valuesThatCannotBeWorkedOut_data();
    void valuesThatCannotBeWorkedOut();
    void textPropertiesAreRead();
    void bordersAndOutlinesAreRead();
    void linearTimingGoesThroughItsPoints_data();
    void linearTimingGoesThroughItsPoints();
    void transformsWithOtherFunctionsMoveThroughMatrices();
    void aKeyframeCanHaveItsOwnTiming();
    void transitionsRunEachWithTheirOwnTiming();
    void filtersAndShapesChangeSmoothly();
    void aTransitionTurnsAroundWhereItIs();
    void animationsFollowTheirKeyframes_data();
    void animationsFollowTheirKeyframes();
};

void CssTest::lengths_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<double>("pixels");

    // Percentages are of 200 pixels here.
    QTest::newRow("px") << u"12.5px"_s << 12.5;
    QTest::newRow("em") << u"2em"_s << 20.0;
    QTest::newRow("rem") << u"2rem"_s << 32.0;
    QTest::newRow("vw") << u"10vw"_s << 100.0;
    QTest::newRow("vmin") << u"10vmin"_s << 50.0;
    QTest::newRow("percent") << u"25%"_s << 50.0;
    QTest::newRow("calc with percent") << u"calc(100% - 2 * 8px)"_s << 184.0;
    QTest::newRow("nested calc") << u"calc((10px + 1em) / 2)"_s << 10.0;
    QTest::newRow("clamp") << u"clamp(160px, 14vw, 240px)"_s << 160.0;
    QTest::newRow("max") << u"max(1px, 3px, 2px)"_s << 3.0;
}

void CssTest::lengths()
{
    QFETCH(QString, text);
    QFETCH(double, pixels);
    constexpr double whole = 200;

    const auto length = readLength(text, units);

    QVERIFY(length.has_value());
    QCOMPARE(length->resolveOrZero(whole), pixels);
}

void CssTest::colors_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QColor>("color");

    QTest::newRow("short") << u"#f80"_s << QColor(0xff, 0x88, 0x00);
    QTest::newRow("alpha last") << u"#11223344"_s << QColor(0x11, 0x22, 0x33, 0x44);
    QTest::newRow("name") << u"rebeccapurple"_s << QColor(0x66, 0x33, 0x99);
    QTest::newRow("rgb") << u"rgb(255, 0, 0)"_s << QColor(0xff, 0, 0);
    QTest::newRow("rgb with alpha") << u"rgb(0 255 0 / 100%)"_s << QColor(0, 0xff, 0);
    QTest::newRow("hsl") << u"hsl(240, 100%, 50%)"_s << QColor(0, 0, 0xff);
    QTest::newRow("hue turned back") << u"hsl(-480deg, 100%, 50%)"_s << QColor(0, 0, 0xff);
}

void CssTest::colors()
{
    QFETCH(QString, text);
    QFETCH(QColor, color);

    const auto read = readColor(text);

    QVERIFY(read.has_value());
    QCOMPARE(read->rgba(), color.rgba());
}

void CssTest::transforms_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QPointF>("expected");

    // Where the point (10, 0) of a box of 100 by 100 pixels ends up.
    QTest::newRow("translate") << u"translate(5px, 50%)"_s << QPointF(15, 50);
    QTest::newRow("rotate") << u"rotate(90deg)"_s << QPointF(0, 10);
    QTest::newRow("turn") << u"rotate(0.5turn)"_s << QPointF(-10, 0);
    QTest::newRow("scale") << u"scale(2, 3)"_s << QPointF(20, 0);
    QTest::newRow("skew") << u"skewY(45deg)"_s << QPointF(10, 10);
    QTest::newRow("matrix") << u"matrix(1, 1, 0, 1, 7, 8)"_s << QPointF(17, 18);
    QTest::newRow("right to left") << u"translateX(5px) scale(2)"_s << QPointF(25, 0);
    QTest::newRow("3d") << u"rotateY(180deg)"_s << QPointF(-10, 0);
    QTest::newRow("none") << u"none"_s << QPointF(10, 0);
}

void CssTest::transforms()
{
    QFETCH(QString, text);
    QFETCH(QPointF, expected);

    const auto transform = readTransform(text, units);

    QVERIFY(transform.has_value());
    const QPointF actual = toMatrix(*transform, {100, 100}).map(QPointF(10, 0));
    QVERIFY2((actual - expected).manhattanLength() < 0.001, QTest::toString(actual));
}

void CssTest::nonsenseIsNotRead_data()
{
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("value");

    QTest::newRow("no numbers in a colour") << u"color"_s << u"rgb(a, b, c)"_s;
    QTest::newRow("lengths in a colour") << u"color"_s << u"rgb(1px, 2px, 3px)"_s;
    QTest::newRow("no caret colour") << u"caret-color"_s << u"rgb(a, b, c)"_s;
    QTest::newRow("unknown colour function") << u"color"_s << u"rgbfoo(1, 2, 3)"_s;
    QTest::newRow("length times length") << u"width"_s << u"calc(10px * 10px)"_s;
    QTest::newRow("two values in calc") << u"width"_s << u"calc(1px, 2px)"_s;
    QTest::newRow("divided by a length") << u"width"_s << u"calc(10px / 2px)"_s;
    QTest::newRow("unknown transform") << u"transform"_s << u"translatefoo(1px)"_s;
    QTest::newRow("too many values to move") << u"transform"_s << u"translateX(1px, 2px)"_s;
    QTest::newRow("scaled by no number") << u"transform"_s << u"scale(nan)"_s;
    QTest::newRow("no distance") << u"transform"_s << u"perspective(0)"_s;
    QTest::newRow("shadow in percent") << u"box-shadow"_s << u"10% 10% red"_s;
    QTest::newRow("shadow with two colours") << u"box-shadow"_s << u"1px 1px red blue"_s;
    QTest::newRow("negative blur") << u"filter"_s << u"blur(-1px)"_s;
    QTest::newRow("two circles") << u"clip-path"_s << u"circle(10px, 20px)"_s;
    QTest::newRow("unknown jump") << u"transition-timing-function"_s << u"steps(2, sometimes)"_s;
    QTest::newRow("longer than time") << u"transition-duration"_s << u"99999999999999999999s"_s;
    QTest::newRow("negative duration") << u"transition-duration"_s << u"-1s"_s;
    QTest::newRow("no lines") << u"line-clamp"_s << u"0"_s;
    QTest::newRow("grid line without a number") << u"grid-column-start"_s << u"-"_s;
}

void CssTest::nonsenseIsNotRead()
{
    QFETCH(QString, property);
    QFETCH(QString, value);

    QVERIFY(!isReadable(property, value));
}

void CssTest::variablesCanNameEachOther()
{
    const ComputedStyle parent = styleFrom(u"--space: 4px; --double: calc(2 * var(--space))"_s);

    const ComputedStyle style = styleFrom(u"padding: var(--double) var(--missing, 3px)"_s, parent);

    QCOMPARE(style.padding.top.pixels, 8.0);
    QCOMPARE(style.padding.left.pixels, 3.0);

    // What stands in for a variable can have brackets of its own.
    const QString height = u"height: clamp(1px, var(--%1, calc(9px - var(--space))), 50px)"_s;
    QCOMPARE(styleFrom(height.arg(u"double"_s), parent).height.pixels, 8);
    QCOMPARE(styleFrom(height.arg(u"missing"_s), parent).height.pixels, 5);

    // A bracket inside quotes is only a letter.
    const QHash<QString, QString> none;
    QCOMPARE(ao::ui::withVariables(u"var(--missing, \")\") a"_s, none), u"\")\" a"_s);
}

void CssTest::circularVariablesAreEmpty()
{
    QStringList problems;

    (void)computeStyle(parseDeclarations(u"--a: var(--b); --b: var(--a); width: var(--a)"_s).value().normal, {}, units,
                       problems);

    QCOMPARE(problems, QStringList{u"width: "_s});
}

void CssTest::unreadableValuesAreReported()
{
    QStringList problems;

    (void)computeStyle(parseDeclarations(u"width: 12parsecs; height: 5px"_s).value().normal, {}, units, problems);

    QCOMPARE(problems, QStringList{u"width: 12parsecs"_s});
}

void CssTest::loadErrorsNameTheLine_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<int>("line");

    QTest::newRow("unknown property") << u"a {\n  color: red;\n  colour: red;\n}"_s << 3;
    QTest::newRow("unknown selector") << u"a { }\n\nb:visited { }"_s << 3;
    QTest::newRow("missing brace") << u"a {\n color: red;"_s << 1;
    QTest::newRow("unknown at-rule") << u"@page { }"_s << 1;
}

void CssTest::loadErrorsNameTheLine()
{
    QFETCH(QString, css);
    QFETCH(int, line);
    StyleSheet sheet;

    const auto loaded = sheet.add(u"theme.css"_s, css);

    QVERIFY(!loaded.has_value());
    QCOMPARE(loaded.error().file, u"theme.css"_s);
    QCOMPARE(loaded.error().line, line);
}

void CssTest::theMoreSpecificRuleWins()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"#one { color: red } .box { color: green } div { color: blue } .box { width: 1px }"_s));
    sheet.sortBySpecificity();
    Element element;
    element.tag = u"div"_s;
    element.classes = {u"box"_s};

    QCOMPARE(sheet.declarationsFor(element, {}).value(u"color"_s), u"green"_s);
    element.id = u"one"_s;
    QCOMPARE(sheet.declarationsFor(element, {}).value(u"color"_s), u"red"_s);
}

void CssTest::hoveredElementsKeepTheirOtherRules()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"div { width: 1px } div:hover { height: 2px }"_s));
    Element element;
    element.tag = u"div"_s;

    QCOMPARE(sheet.declarationsFor(element, {}).size(), 1);
    element.states = State::Hover;
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 2);
}

void CssTest::aPlaceholderHasItsOwnRules()
{
    Element field;
    field.tag = u"input"_s;
    StyleSheet sheet;
    QVERIFY(sheet
                .add({},
                     u"input::placeholder { color: #f00; font-style: italic; opacity: 0.25; }"
                     "input:placeholder-shown::placeholder { display: block; }"_s)
                .has_value());

    QVERIFY(sheet.hasGeneratedBox(field, placeholderBox));
    QCOMPARE(sheet.declarationsFor(field, {}).size(), 0);
    QCOMPARE(sheet.declarationsFor(field, {}, placeholderBox).size(), 3);
    // The state of the field is for the second rule to see.
    field.states = State::PlaceholderShown;
    const Declarations declarations = sheet.declarationsFor(field, {}, placeholderBox);
    QCOMPARE(declarations.size(), 4);
    const ComputedStyle style = styleFrom(u"color: #f00; font-style: italic; opacity: 0.25"_s);
    QVERIFY(style.font.italic());
    QCOMPARE(style.opacity, 0.25);
    QCOMPARE(style.color, QColor(Qt::red));
}

void CssTest::childrenAreStyledAgainWhenWhatTheyTakeChanges_data()
{
    QTest::addColumn<QString>("style");

    QTest::newRow("white-space") << u"white-space: pre-line"_s;
    QTest::newRow("overflow-wrap") << u"overflow-wrap: normal"_s;
    QTest::newRow("word-break") << u"word-break: break-all"_s;
    QTest::newRow("text-shadow") << u"text-shadow: 1px 1px red"_s;
    QTest::newRow("cursor") << u"cursor: grab"_s;
    QTest::newRow("pointer-events") << u"pointer-events: none"_s;
}

void CssTest::childrenAreStyledAgainWhenWhatTheyTakeChanges()
{
    QFETCH(QString, style);

    QVERIFY(passOnTheSame(styleFrom({}), styleFrom({})));
    QVERIFY(!passOnTheSame(styleFrom({}), styleFrom(style)));
}

void CssTest::theCaretColorIsInherited()
{
    const ComputedStyle plain = styleFrom(u"color: #0f0"_s);
    QVERIFY(!plain.caretColor.has_value());

    const ComputedStyle parent = styleFrom(u"caret-color: #f00"_s);
    const ComputedStyle child = styleFrom(u"color: #0f0"_s, parent);
    QCOMPARE(child.caretColor, QColor(Qt::red));
    QCOMPARE(styleFrom(u"caret-color: auto"_s, parent).caretColor, std::nullopt);
    QVERIFY(!passOnTheSame(parent, plain));
}

void CssTest::selectorsSeeAttributes_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<bool>("matches");

    QTest::newRow("there") << u"[type]"_s << true;
    QTest::newRow("not there") << u"[size]"_s << false;
    QTest::newRow("value") << u"input[type=checkbox]"_s << true;
    QTest::newRow("quoted value") << u"[type=\"checkbox\"].big"_s << true;
    QTest::newRow("other value") << u"[type=text]"_s << false;
    QTest::newRow("empty value") << u"[type=\"\"]"_s << false;
}

void CssTest::selectorsSeeAttributes()
{
    QFETCH(QString, selector);
    QFETCH(bool, matches);
    Element element;
    element.tag = u"input"_s;
    element.classes = QStringList{u"big"_s};
    element.attributes.insert(u"type"_s, u"checkbox"_s);
    StyleSheet sheet;
    QVERIFY(sheet.add({}, selector + u" { color: red; }").has_value());

    QCOMPARE(sheet.declarationsFor(element, {}).size(), matches ? 1 : 0);
}

void CssTest::selectorsSeeTheStateOfOtherElements()
{
    Element select;
    select.tag = u"select"_s;
    Element &option = select.append(std::make_unique<Element>());
    option.tag = u"option"_s;
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"select:open option { color: red; }"_s).has_value());

    QVERIFY(sheet.hasStateRulesForOthers(select));
    QVERIFY(!sheet.hasStateRules(option));
    QCOMPARE(sheet.declarationsFor(option, {}).size(), 0);
    select.states = State::Open;
    QCOMPARE(sheet.declarationsFor(option, {}).size(), 1);
}

void CssTest::selectorsMatchLikeABrowser_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<QString>("ids");

    // What Edge's matches() said for every element of the page.
    QTest::newRow(":not(.x)") << u":not(.x)"_s << u"a2,a3,a4,a5,a6,a7,b,c,c0,c1,c3,c5,c6,c8,c9,c10,c11,c12"_s;
    QTest::newRow(":not(.x):not(.y)") << u":not(.x):not(.y)"_s
                                      << u"a2,a3,a5,a6,a7,b,c0,c1,c3,c5,c6,c8,c9,c10,c11,c12"_s;
    QTest::newRow(":not(.x, .y)") << u":not(.x, .y)"_s << u"a2,a3,a5,a6,a7,b,c0,c1,c3,c5,c6,c8,c9,c10,c11,c12"_s;
    QTest::newRow(":not(p)") << u":not(p)"_s << u"a,a2,a5,a7,b,b1,c,c0,c1,c2,c3,c4,c5,c6,c7,c9,c10,c11,c12,c13"_s;
    QTest::newRow("div:not(#a)") << u"div:not(#a)"_s << u"b,c,c12,c13"_s;
    QTest::newRow(":is(.x, .y)") << u":is(.x, .y)"_s << u"a,a1,a4,b1,c,c2,c4,c7,c13"_s;
    QTest::newRow(":is(p, i) > b") << u":is(p, i) > b"_s << u""_s;
    QTest::newRow(":is(#a, #c) p") << u":is(#a, #c) p"_s << u"a1,a3,a4,a6,c8"_s;
    QTest::newRow(":where(.x, #a1)") << u":where(.x, #a1)"_s << u"a,a1,b1,c2,c4,c7,c13"_s;
    QTest::newRow("p:is(.x, .y)") << u"p:is(.x, .y)"_s << u"a1,a4"_s;
    QTest::newRow(":is(.x) :is(.y)") << u":is(.x) :is(.y)"_s << u"a4"_s;
    QTest::newRow(":not(:is(.x, p))") << u":not(:is(.x, p))"_s << u"a2,a5,a7,b,c,c0,c1,c3,c5,c6,c9,c10,c11,c12"_s;
    QTest::newRow(":not(:not(.x))") << u":not(:not(.x))"_s << u"a,a1,b1,c2,c4,c7,c13"_s;
    QTest::newRow(":is(:not(.x), #a1)") << u":is(:not(.x), #a1)"_s
                                        << u"a1,a2,a3,a4,a5,a6,a7,b,c,c0,c1,c3,c5,c6,c8,c9,c10,c11,c12"_s;
    QTest::newRow("#a > :nth-child(2)") << u"#a > :nth-child(2)"_s << u"a2"_s;
    QTest::newRow(":nth-child(odd)") << u":nth-child(odd)"_s << u"a,a1,a3,a5,a7,b1,c,c0,c1,c3,c5,c7,c9,c10,c12"_s;
    QTest::newRow(":nth-child(even)") << u":nth-child(even)"_s << u"a2,a4,a6,b,c2,c4,c6,c8,c11,c13"_s;
    QTest::newRow("li:nth-child(3)") << u"li:nth-child(3)"_s << u"c3"_s;
    QTest::newRow("li:nth-child(2n+1)") << u"li:nth-child(2n+1)"_s << u"c1,c3,c5,c7"_s;
    QTest::newRow("li:nth-child(-n+3)") << u"li:nth-child(-n+3)"_s << u"c1,c2,c3"_s;
    QTest::newRow("li:nth-child(n+5)") << u"li:nth-child(n+5)"_s << u"c5,c6,c7"_s;
    QTest::newRow("li:nth-child(3n)") << u"li:nth-child(3n)"_s << u"c3,c6"_s;
    QTest::newRow("li:nth-child(-2n+6)") << u"li:nth-child(-2n+6)"_s << u"c2,c4,c6"_s;
    QTest::newRow("li:nth-child(+3)") << u"li:nth-child(+3)"_s << u"c3"_s;
    QTest::newRow("li:nth-child( 2n + 1 )") << u"li:nth-child( 2n + 1 )"_s << u"c1,c3,c5,c7"_s;
    QTest::newRow("li:nth-last-child(2)") << u"li:nth-last-child(2)"_s << u"c6"_s;
    QTest::newRow("li:nth-last-child(odd)") << u"li:nth-last-child(odd)"_s << u"c1,c3,c5,c7"_s;
    QTest::newRow("li:nth-last-child(-n+2)") << u"li:nth-last-child(-n+2)"_s << u"c6,c7"_s;
    QTest::newRow("p:nth-of-type(2)") << u"p:nth-of-type(2)"_s << u"a3"_s;
    QTest::newRow("p:nth-of-type(odd)") << u"p:nth-of-type(odd)"_s << u"a1,a4,c8"_s;
    QTest::newRow("p:nth-of-type(n+3)") << u"p:nth-of-type(n+3)"_s << u"a4,a6"_s;
    QTest::newRow("p:nth-last-of-type(1)") << u"p:nth-last-of-type(1)"_s << u"a6,c8"_s;
    QTest::newRow("#a > :nth-of-type(1)") << u"#a > :nth-of-type(1)"_s << u"a1,a2,a5,a7"_s;
    QTest::newRow(":first-of-type") << u":first-of-type"_s << u"a,a1,a2,a5,a7,b1,c0,c1,c8,c9,c10,c11,c12"_s;
    QTest::newRow(":last-of-type") << u":last-of-type"_s << u"a2,a5,a6,a7,b1,c,c0,c7,c8,c9,c10,c11,c13"_s;
    QTest::newRow(":only-child") << u":only-child"_s << u"b1,c9"_s;
    QTest::newRow(":only-of-type") << u":only-of-type"_s << u"a2,a5,a7,b1,c0,c8,c9,c10,c11"_s;
    QTest::newRow(":first-child") << u":first-child"_s << u"a,a1,b1,c0,c1,c9,c12"_s;
    QTest::newRow(":last-child") << u":last-child"_s << u"a7,b1,c,c7,c9,c11,c13"_s;
    QTest::newRow("p:first-of-type") << u"p:first-of-type"_s << u"a1,c8"_s;
    QTest::newRow("em:first-of-type") << u"em:first-of-type"_s << u"c9,c10"_s;
    QTest::newRow("em:last-of-type") << u"em:last-of-type"_s << u"c9,c10"_s;
    QTest::newRow("em:only-child") << u"em:only-child"_s << u"c9"_s;
    QTest::newRow(":empty") << u":empty"_s << u"a2,a4,c12,c13"_s;
    QTest::newRow("p:empty") << u"p:empty"_s << u"a4"_s;
    QTest::newRow("div:empty") << u"div:empty"_s << u"c12,c13"_s;
    QTest::newRow("[data-k~=beta]") << u"[data-k~=beta]"_s << u"a"_s;
    QTest::newRow("[data-k~=alpha]") << u"[data-k~=alpha]"_s << u"a"_s;
    QTest::newRow("[data-k~=\"alpha beta\"]") << u"[data-k~=\"alpha beta\"]"_s << u""_s;
    QTest::newRow("[data-k~=\"\"]") << u"[data-k~=\"\"]"_s << u""_s;
    QTest::newRow("[data-k~=Beta]") << u"[data-k~=Beta]"_s << u"a3"_s;
    QTest::newRow("[data-k~=beta i]") << u"[data-k~=beta i]"_s << u"a,a3"_s;
    QTest::newRow("[lang|=en]") << u"[lang|=en]"_s << u"a,a3"_s;
    QTest::newRow("[lang|=\"en\"]") << u"[lang|=\"en\"]"_s << u"a,a3"_s;
    QTest::newRow("[lang|=en i]") << u"[lang|=en i]"_s << u"a,a3"_s;
    QTest::newRow("[lang|=EN i]") << u"[lang|=EN i]"_s << u"a,a3"_s;
    QTest::newRow("[data-k^=alpha]") << u"[data-k^=alpha]"_s << u"a,a6"_s;
    QTest::newRow("[data-k^=\"\"]") << u"[data-k^=\"\"]"_s << u""_s;
    QTest::newRow("[data-k^=ALPHA i]") << u"[data-k^=ALPHA i]"_s << u"a,a6"_s;
    QTest::newRow("[data-k$=bet]") << u"[data-k$=bet]"_s << u"a6"_s;
    QTest::newRow("[data-k$=beta]") << u"[data-k$=beta]"_s << u"a"_s;
    QTest::newRow("[data-k$=BETA i]") << u"[data-k$=BETA i]"_s << u"a,a3"_s;
    QTest::newRow("[data-k*=lph]") << u"[data-k*=lph]"_s << u"a,a6"_s;
    QTest::newRow("[data-k*=\"\"]") << u"[data-k*=\"\"]"_s << u""_s;
    QTest::newRow("[data-k*=LPH i]") << u"[data-k*=LPH i]"_s << u"a,a6"_s;
    QTest::newRow("[data-k*=b]") << u"[data-k*=b]"_s << u"a,a6,c8"_s;
    QTest::newRow("[data-k=alpha]") << u"[data-k=alpha]"_s << u""_s;
    QTest::newRow("[data-k=ALPHA i]") << u"[data-k=ALPHA i]"_s << u""_s;
    QTest::newRow("[data-k=\"\"]") << u"[data-k=\"\"]"_s << u"b"_s;
    QTest::newRow("[data-k]") << u"[data-k]"_s << u"a,a3,a6,b,c8"_s;
    QTest::newRow("[data-k=\"a-b\"]") << u"[data-k=\"a-b\"]"_s << u"c8"_s;
    QTest::newRow("p[data-k]:not([lang])") << u"p[data-k]:not([lang])"_s << u"c8"_s;
    QTest::newRow("li:nth-child(2n+1):not(.x)") << u"li:nth-child(2n+1):not(.x)"_s << u"c1,c3,c5"_s;
    QTest::newRow("li:not(.x):nth-child(even)") << u"li:not(.x):nth-child(even)"_s << u"c6"_s;
    QTest::newRow("ul > li:nth-child(3) ~ li") << u"ul > li:nth-child(3) ~ li"_s << u"c4,c5,c6,c7"_s;
    QTest::newRow("ul > li:nth-child(3) + li") << u"ul > li:nth-child(3) + li"_s << u"c4"_s;
    QTest::newRow("li:first-child + li:nth-child(2)") << u"li:first-child + li:nth-child(2)"_s << u"c2"_s;
    QTest::newRow("#c :is(li, em):nth-last-child(1)") << u"#c :is(li, em):nth-last-child(1)"_s << u"c7,c9"_s;
    QTest::newRow(":is(ul, section) > :first-child") << u":is(ul, section) > :first-child"_s << u"c1,c12"_s;
    QTest::newRow(":where(ul, section) > :last-child") << u":where(ul, section) > :last-child"_s << u"c7,c13"_s;
    QTest::newRow("div :not(.x) .x") << u"div :not(.x) .x"_s << u"b1,c2,c4,c7,c13"_s;
    QTest::newRow("div:not(.y) > p:nth-of-type(odd)") << u"div:not(.y) > p:nth-of-type(odd)"_s << u""_s;
    QTest::newRow("em:not(:first-child)") << u"em:not(:first-child)"_s << u"c10"_s;
}

void CssTest::selectorsMatchLikeABrowser()
{
    QFETCH(QString, selector);
    QFETCH(QString, ids);
    const auto page = parseMarkup({}, selectorPage());
    QVERIFY(page.has_value());

    QCOMPARE(reachedBy(selector, **page), ids);
}

void CssTest::selectorsCountTheirSpecificity_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("winner");

    // The element is <p id="t" class="k">; Edge says which of the two rules wins.
    QTest::newRow("where counts nothing") << u":where(.k) { color: red } p { color: blue }"_s << u"blue"_s;
    QTest::newRow("is counts its strongest") << u":is(#t, .k) { color: red } p.k { color: blue }"_s << u"red"_s;
    QTest::newRow("not counts its argument") << u"p:not(#zz) { color: red } p.k { color: blue }"_s << u"red"_s;
    QTest::newRow("not is a class at most") << u"p:not(.z) { color: red } .k.k { color: blue }"_s << u"blue"_s;
    QTest::newRow("nth-child is a class") << u"p:nth-child(1) { color: red } p.k { color: blue }"_s << u"blue"_s;
    QTest::newRow("later wins when equal") << u"p:first-child { color: red } p.k { color: blue }"_s << u"blue"_s;
    QTest::newRow("is with a list") << u":is(.k, #zz) { color: red } p.k { color: blue }"_s << u"red"_s;
}

void CssTest::selectorsCountTheirSpecificity()
{
    QFETCH(QString, css);
    QFETCH(QString, winner);
    StyleSheet sheet;
    QVERIFY(sheet.add({}, css).has_value());
    sheet.sortBySpecificity();
    Element element;
    element.tag = u"p"_s;
    element.id = u"t"_s;
    element.classes = {u"k"_s};

    QCOMPARE(sheet.declarationsFor(element, {}).value(u"color"_s), winner == u"red" ? u"red"_s : u"blue"_s);
}

void CssTest::hasLooksInside_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<bool>("matches");

    // The element is <div id="t" class="k"> in a <p>, with <b class="x"><i class="y"></i></b><u></u> inside and
    // <a class="n"><s></s></a><em></em> after it.
    QTest::newRow("inside") << u"div:has(i)"_s << true;
    QTest::newRow("nothing like it") << u"div:has(img)"_s << false;
    QTest::newRow("child") << u"div:has(> b)"_s << true;
    QTest::newRow("no child") << u"div:has(> i)"_s << false;
    QTest::newRow("child of a child") << u"div:has(> b > i.y)"_s << true;
    QTest::newRow("several parts") << u"div:has(.x .y)"_s << true;
    QTest::newRow("only from the element on") << u"div:has(p i)"_s << false;
    QTest::newRow("next") << u"div:has(+ a)"_s << true;
    QTest::newRow("not the next") << u"div:has(+ em)"_s << false;
    QTest::newRow("later") << u"div:has(~ em)"_s << true;
    QTest::newRow("inside the next") << u"div:has(+ a > s)"_s << true;
    QTest::newRow("one of a list") << u"div:has(img, u)"_s << true;
    QTest::newRow("not") << u"div:not(:has(img))"_s << true;
    QTest::newRow("not that") << u"div:not(:has(i))"_s << false;
    QTest::newRow("around") << u"p:has(+ x) div, p:has(em) .k"_s << true;
    QTest::newRow("in a list inside") << u"div:has(:is(i, img))"_s << true;
    QTest::newRow("siblings inside") << u"div:has(b + u)"_s << true;
}

void CssTest::hasLooksInside()
{
    QFETCH(QString, selector);
    QFETCH(bool, matches);
    const auto make = [](const QString &tag, const QString &name) {
        auto element = std::make_unique<Element>();
        element->tag = tag;
        element->classes = {name};
        return element;
    };
    Element around;
    around.tag = u"p"_s;
    Element &element = around.append(make(u"div"_s, u"k"_s));
    element.id = u"t"_s;
    element.append(make(u"b"_s, u"x"_s)).append(make(u"i"_s, u"y"_s));
    element.append(make(u"u"_s, {}));
    around.append(make(u"a"_s, u"n"_s)).append(make(u"s"_s, {}));
    around.append(make(u"em"_s, {}));

    StyleSheet sheet;
    QVERIFY(sheet.add({}, selector + u" { color: red }"_s).has_value());
    QCOMPARE(sheet.declarationsFor(element, {}).size(), matches ? 1 : 0);
}

void CssTest::layersComeInOrder_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("winner");

    QTest::newRow("later wins") << u"@layer a { #t { color: red } } @layer b { p { color: blue } }"_s << u"blue"_s;
    QTest::newRow("in the order given")
        << u"@layer b, a; @layer a { p { color: red } } @layer b { #t { color: blue } }"_s << u"red"_s;
    QTest::newRow("outside wins") << u"p { color: blue } @layer a { #t { color: red } }"_s << u"blue"_s;
    QTest::newRow("important turns it round")
        << u"@layer a { p { color: red !important } } @layer b { p { color: blue !important } } "
           "p { color: green !important }"_s
        << u"red"_s;
    QTest::newRow("inside a layer") << u"@layer a { @layer x { #t { color: red } } p { color: blue } }"_s << u"blue"_s;
    QTest::newRow("full names")
        << u"@layer a.x, a.y; @layer a.y { p { color: blue } } @layer a.x { #t { color: red } }"_s << u"blue"_s;
    QTest::newRow("without a name") << u"@layer { #t { color: red } } @layer { p { color: blue } }"_s << u"blue"_s;
    QTest::newRow("specificity inside") << u"@layer a { #t { color: red } p { color: blue } }"_s << u"red"_s;
    QTest::newRow("in @media") << u"@media (min-width: 0px) { @layer a { #t { color: red } } } p { color: blue }"_s
                               << u"blue"_s;
}

void CssTest::layersComeInOrder()
{
    QFETCH(QString, css);
    QFETCH(QString, winner);
    StyleSheet sheet;
    const auto added = sheet.add({}, css);
    QVERIFY2(added.has_value(), added ? "" : qPrintable(added.error().message));
    sheet.sortBySpecificity();
    Element element;
    element.tag = u"p"_s;
    element.id = u"t"_s;
    QCOMPARE(sheet.declarationsFor(element, {}).value(u"color"_s), winner);
}

void CssTest::containersAnswerForTheirSize_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<bool>("matches");

    // The nearest container is 300 pixels wide and has no height to ask for; "page" is 800 x 600.
    QTest::newRow("nearest") << u"@container (min-width: 300px) { p { color: red } }"_s << true;
    QTest::newRow("too small") << u"@container (width > 300px) { p { color: red } }"_s << false;
    QTest::newRow("named") << u"@container page (width > 300px) { p { color: red } }"_s << true;
    QTest::newRow("no such name") << u"@container other (width > 1px) { p { color: red } }"_s << false;
    QTest::newRow("height") << u"@container (height: 600px) { p { color: red } }"_s << true;
    QTest::newRow("not") << u"@container not (width > 300px) { p { color: red } }"_s << true;
    QTest::newRow("both") << u"@container (width > 1px) { @container page (width > 900px) { p { color: red } } }"_s
                          << false;
    QTest::newRow("in a rule") << u"p { @container (width > 1px) { color: red } }"_s << true;
}

void CssTest::containersAnswerForTheirSize()
{
    QFETCH(QString, css);
    QFETCH(bool, matches);
    StyleSheet sheet;
    const auto added = sheet.add({}, css);
    QVERIFY2(added.has_value(), added ? "" : qPrintable(added.error().message));
    Element element;
    element.tag = u"p"_s;
    const auto sizes = [](const ao::ui::ContainerQuery &query) -> std::optional<QSizeF> {
        if (query.name.isEmpty() && !query.asksForHeight) {
            return QSizeF(300, 0);
        }
        return query.name.isEmpty() || query.name == u"page" ? std::optional(QSizeF(800, 600)) : std::nullopt;
    };
    QCOMPARE(sheet.declarationsOf(sheet.matchingRules(element, {}, {}, {}, sizes)).size(), matches ? 1 : 0);
    QVERIFY(sheet.declarationsFor(element, {}).isEmpty());
}

void CssTest::focusSelectorsNeedTheirStates()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"a:focus-visible { color: red } a:focus-within { width: 1px }"_s).has_value());
    Element element;
    element.tag = u"a"_s;

    QCOMPARE(sheet.declarationsFor(element, {}).size(), 0);
    element.states = State::FocusVisible;
    QCOMPARE(sheet.declarationsFor(element, {}).keys(), QStringList{u"color"_s});
    element.states = State::FocusWithin;
    QCOMPARE(sheet.declarationsFor(element, {}).keys(), QStringList{u"width"_s});
    QVERIFY(sheet.hasStateRules(element));
}

void CssTest::selectorsWithStatesAreFound_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<bool>("hasStateRules");
    QTest::addColumn<bool>("hasStateRulesForOthers");

    QTest::newRow("plain") << u"a"_s << false << false;
    QTest::newRow("hover") << u"a:hover"_s << true << false;
    QTest::newRow("inside not") << u"a:not(:hover)"_s << true << false;
    QTest::newRow("inside is") << u"a:is(.b, :focus)"_s << true << false;
    QTest::newRow("of an ancestor") << u"a:hover b"_s << true << true;
    QTest::newRow("inside is of an ancestor") << u":is(a:hover) b"_s << true << true;
    QTest::newRow("of an ancestor inside is") << u"a:is(a:hover *)"_s << true << true;
    QTest::newRow("no state in not") << u"a:not(.b)"_s << false << false;
}

void CssTest::selectorsWithStatesAreFound()
{
    QFETCH(QString, selector);
    QFETCH(bool, hasStateRules);
    QFETCH(bool, hasStateRulesForOthers);
    StyleSheet sheet;
    QVERIFY(sheet.add({}, selector + u" { color: red }"_s).has_value());
    Element element;
    element.tag = u"a"_s;

    // The element matches the first part, whatever its states are.
    QCOMPARE(sheet.hasStateRulesForOthers(element), hasStateRulesForOthers);
    QCOMPARE(sheet.hasStateRules(element), hasStateRules || hasStateRulesForOthers);
}

void CssTest::emptinessCountsText()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"div:empty { color: red }"_s).has_value());
    Element element;
    element.tag = u"div"_s;
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 1);

    Element &text = element.append(std::make_unique<Element>());
    text.text = u"words"_s;
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 0);

    (void)element.takeChildren({0});
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 1);
    element.append(std::make_unique<Element>()).tag = u"span"_s;
    QCOMPARE(sheet.declarationsFor(element, {}).size(), 0);
}

// Counting the siblings of each of them again would take as long as the square of their number.
void CssTest::manySiblingsAreCountedOnce()
{
#ifdef QT_DEBUG
    constexpr int siblings = 20'000;
#else
    constexpr int siblings = 100'000;
#endif
    constexpr qint64 mostMilliseconds = 3000;
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"li:nth-child(odd) { color: red } li:nth-last-of-type(3) { width: 1px }"_s).has_value());
    Element list;
    list.tag = u"ul"_s;
    for (int i = 0; i < siblings; ++i) {
        list.append(std::make_unique<Element>()).tag = u"li"_s;
    }

    QElapsedTimer timer;
    timer.start();
    int red = 0;
    int wide = 0;
    for (const auto &item : list.children) {
        const Declarations declarations = sheet.declarationsFor(*item, {});
        red += declarations.contains(u"color"_s) ? 1 : 0;
        wide += declarations.contains(u"width"_s) ? 1 : 0;
    }

    QCOMPARE(red, siblings / 2);
    QCOMPARE(wide, 1);
    QVERIFY2(timer.elapsed() < mostMilliseconds, qPrintable(QString::number(timer.elapsed())));
}

void CssTest::selectorsOfHostileThemesAreRefused_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<bool>("isRefused");

    const QString wide = u":is(a, b, c, d, e, f, g, h) "_s;
    QTest::newRow("a long chain of lists") << wide.repeated(20) << false;
    QTest::newRow("a longer chain of lists") << wide.repeated(40) << true;
    QTest::newRow("lists in lists") << u":is("_s.repeated(10) + u"a"_s + u")"_s.repeated(10) << false;
    QTest::newRow("lists in lists in lists") << u":is("_s.repeated(40) + u"a"_s + u")"_s.repeated(40) << true;
    QTest::newRow("nots in nots") << u":not("_s.repeated(20) + u"a"_s + u")"_s.repeated(20) << true;
}

void CssTest::selectorsOfHostileThemesAreRefused()
{
    QFETCH(QString, selector);
    QFETCH(bool, isRefused);
    StyleSheet sheet;

    const auto added = sheet.add(u"hostile.css"_s, u"\n\n"_s + selector + u" { color: red }"_s);

    QCOMPARE(!added.has_value(), isRefused);
    if (isRefused) {
        QCOMPARE(added.error().file, u"hostile.css"_s);
        QCOMPARE(added.error().line, 3);
    }
}

void CssTest::brokenSelectorsAreErrors_data()
{
    QTest::addColumn<QString>("selector");
    QTest::addColumn<QString>("message");

    QTest::newRow("has") << u"a:has(b:has(c))"_s << u":has() is not supported inside :has()"_s;
    QTest::newRow("unknown") << u"a:nope"_s << u":nope is not supported"_s;
    QTest::newRow("unknown with argument") << u"a:nope(1)"_s << u":nope is not supported"_s;
    QTest::newRow("nth without a formula") << u"a:nth-child(x)"_s << u":nth-child(x) is not supported"_s;
    QTest::newRow("nth with of") << u"a:nth-child(2 of b)"_s << u":nth-child(2 of b) is not supported"_s;
    QTest::newRow("open bracket") << u"a:not(b"_s << u"missing )"_s;
    QTest::newRow("empty list") << u"a:is()"_s << u"the selector '' is incomplete"_s;
    QTest::newRow("hole in a list") << u"a:is(b,,c)"_s << u"the selector '' is incomplete"_s;
    QTest::newRow("a box has no place") << u"a::thumb:first-child"_s << u"::thumb:first-child is not supported"_s;
    QTest::newRow("pseudo-element inside") << u"a:not(::before)"_s << u"::before is not supported"_s;
    QTest::newRow("attribute operator") << u"a[b!=c]"_s << u"the attribute test [b!=c] is not supported"_s;
    QTest::newRow("class attribute") << u"a[class~=b]"_s << u"[class] is not supported; write #name or .name"_s;
    QTest::newRow("combinator at the end") << u"a >"_s << u"the selector 'a >' is incomplete"_s;
}

void CssTest::brokenSelectorsAreErrors()
{
    QFETCH(QString, selector);
    QFETCH(QString, message);
    StyleSheet sheet;

    const auto added = sheet.add({}, selector + u" { color: red }"_s);

    QVERIFY(!added.has_value());
    QCOMPARE(added.error().message, message);
}

void CssTest::theCascadeFollowsABrowser_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("id");
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("expected");

    QTest::newRow("important beats specificity")
        << u"#t { order: 1 } .title { order: 2 !important }"_s << u"t"_s << u"order"_s << u"2"_s;
    QTest::newRow("specificity among important ones")
        << u"#t { order: 3 !important } .title { order: 2 !important }"_s << u"t"_s << u"order"_s << u"3"_s;
    QTest::newRow("important in any case")
        << u".title { order: 4 ! IMPORTANT } #t { order: 1 }"_s << u"t"_s << u"order"_s << u"4"_s;
    QTest::newRow("important shorthand") << u".title { margin: 1px 2px !important } #t { margin-left: 9px }"_s << u"t"_s
                                         << u"margin-left"_s << u"2"_s;
    QTest::newRow("nested with &") << u".card { order: 1; & .title { order: 2 } }"_s << u"t"_s << u"order"_s << u"2"_s;
    QTest::newRow("nested without &") << u".card { .title { order: 5 } }"_s << u"t"_s << u"order"_s << u"5"_s;
    QTest::newRow("nested with a combinator") << u".card { > a { order: 3 } }"_s << u"l"_s << u"order"_s << u"3"_s;
    QTest::newRow("nested sibling") << u".title { + a { order: 3 } }"_s << u"l"_s << u"order"_s << u"3"_s;
    QTest::newRow("& compounded") << u".card { order: 1; &.card { order: 4 } }"_s << u"o"_s << u"order"_s << u"4"_s;
    QTest::newRow("& after another part") << u"p { .card > & { order: 6 } }"_s << u"t"_s << u"order"_s << u"6"_s;
    QTest::newRow("& twice as deep") << u".card { .title { & { order: 6 } } }"_s << u"t"_s << u"order"_s << u"6"_s;
    QTest::newRow("& counts as much as the most specific")
        << u".card, #nothing { .title { order: 7 } } .card .title { order: 8 }"_s << u"t"_s << u"order"_s << u"7"_s;
    QTest::newRow("declarations after a nested rule")
        << u".title { order: 1; & { order: 2 } order: 3 }"_s << u"t"_s << u"order"_s << u"3"_s;
    QTest::newRow("@media inside a rule")
        << u".title { order: 1; @media (max-width: 5000px) { order: 9 } }"_s << u"t"_s << u"order"_s << u"9"_s;
    QTest::newRow("rules in @media inside a rule")
        << u".card { @media (max-width: 5000px) { .title { order: 9 } } }"_s << u"t"_s << u"order"_s << u"9"_s;
    QTest::newRow("inherit") << u"div { order: 5 } p { order: inherit }"_s << u"t"_s << u"order"_s << u"5"_s;
    QTest::newRow("inherit a shorthand") << u"div { margin: 1px 2px } p { margin: inherit }"_s << u"t"_s
                                         << u"margin-left"_s << u"2"_s;
    QTest::newRow("initial") << u"p { order: 4 } .title { order: initial }"_s << u"t"_s << u"order"_s << u"0"_s;
    QTest::newRow("initial of an inherited one")
        << u"div { color: #ff0000 } .title { color: initial }"_s << u"t"_s << u"color"_s << u"#000000"_s;
    QTest::newRow("unset of an inherited one")
        << u"div { color: #ff0000 } p { color: #0000ff } .title { color: unset }"_s << u"t"_s << u"color"_s
        << u"#ff0000"_s;
    QTest::newRow("unset of another") << u"div { order: 5 } p { order: 4 } .title { order: unset }"_s << u"t"_s
                                      << u"order"_s << u"0"_s;
    QTest::newRow("revert") << u"p { order: 4 } .title { order: revert }"_s << u"t"_s << u"order"_s << u"0"_s;
    QTest::newRow("a keyword as a variable is not one")
        << u"div { order: 5 } p { --how: inherit; order: var(--how, 3) }"_s << u"t"_s << u"order"_s << u"3"_s;
    QTest::newRow("important variable") << u"p { order: var(--n) } .title { --n: 2 !important } #t { --n: 1 }"_s
                                        << u"t"_s << u"order"_s << u"2"_s;
}

// Edge gave the same answers for the same markup and rules.
void CssTest::theCascadeFollowsABrowser()
{
    QFETCH(QString, css);
    QFETCH(QString, id);
    QFETCH(QString, property);
    QFETCH(QString, expected);
    StyleSheet sheet;
    const auto added = sheet.add({}, css);
    QVERIFY2(added.has_value(), qPrintable(added ? QString() : added.error().message));
    sheet.sortBySpecificity();
    const auto page = parseMarkup(u"page.html"_s,
                                  u"<div id=\"o\" class=\"card\"><p id=\"t\" class=\"title\">x</p>"
                                  "<a id=\"l\" class=\"x\">y</a></div>"_s);
    QVERIFY(page.has_value());
    QList<const Element *> elements;
    collectIds(**page, elements);
    const Element *element = *std::ranges::find_if(elements, [&id](const Element *each) { return each->id == id; });

    ComputedStyle computed;
    QList<const Element *> chain;
    for (const Element *each = element; each != nullptr; each = each->parent) {
        chain.prepend(each);
    }
    QStringList problems;
    for (const Element *each : std::as_const(chain)) {
        computed = computeStyle(sheet.declarationsFor(*each, {.viewport = units.viewport}), computed, units, problems);
    }

    const QString actual = property == u"order" ? QString::number(computed.order)
        : property == u"color"                  ? computed.color.name()
                                                : QString::number(computed.margin.left.pixels);
    QCOMPARE(problems, QStringList());
    QCOMPARE(actual, expected);
}

void CssTest::theStyleAttributeKeepsItsPlace_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("own");
    QTest::addColumn<QString>("expected");

    QTest::newRow("over a rule") << u"#t { order: 1 }"_s << u"order: 2"_s << u"2"_s;
    QTest::newRow("under an important rule") << u"a { order: 1 !important }"_s << u"order: 2"_s << u"1"_s;
    QTest::newRow("important over an important rule")
        << u"#t { order: 1 !important }"_s << u"order: 2 !important"_s << u"2"_s;
}

void CssTest::theStyleAttributeKeepsItsPlace()
{
    QFETCH(QString, css);
    QFETCH(QString, own);
    QFETCH(QString, expected);
    StyleSheet sheet;
    QVERIFY(sheet.add({}, css).has_value());
    Element element;
    element.tag = u"a"_s;
    element.id = u"t"_s;

    const Declarations declarations
        = sheet.declarationsOf(sheet.matchingRules(element, {}), parseDeclarations(own).value());

    QCOMPARE(declarations.value(u"order"_s), expected);
}

void CssTest::revertGivesWhatOurOwnRulesSay()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"a { width: 3px }"_s).has_value());
    sheet.useAsBase();
    QVERIFY(sheet.add({}, u"a { width: 5px; height: 5px } a { width: revert; height: revert }"_s).has_value());
    sheet.sortBySpecificity();
    Element element;
    element.tag = u"a"_s;

    const Declarations declarations = sheet.declarationsFor(element, {});

    QCOMPARE(declarations.value(u"width"_s), u"3px"_s);
    QCOMPARE(declarations.value(u"height"_s), u"revert"_s);
    QCOMPARE(styleFrom(u"height: revert"_s).height, Length());
}

void CssTest::brokenNestingIsAnError_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<int>("line");

    QTest::newRow("& outside a rule") << u"a { }\n& b { }"_s << 2;
    QTest::newRow("bad selector inside") << u"a {\n  color: red;\n  b:visited { }\n}"_s << 3;
    QTest::newRow("bad value inside") << u"a {\n  b {\n    width: red;\n  }\n}"_s << 3;
    QTest::newRow("inner block left open") << u"a {\n  b { }\n"_s << 1;
    QTest::newRow("other at-rule inside") << u"a {\n  @keyframes x { }\n}"_s << 2;
    QTest::newRow("blocks without end") << u"a {"_s.repeated(1000) << 1;
    QTest::newRow("& that doubles each time") << u"a, b { "_s + u"& & { "_s.repeated(20) << 1;
}

void CssTest::brokenNestingIsAnError()
{
    QFETCH(QString, css);
    QFETCH(int, line);
    StyleSheet sheet;

    const auto added = sheet.add(u"t.css"_s, css);

    QVERIFY(!added.has_value());
    QCOMPARE(added.error().line, line);
}

void CssTest::mediaQueriesMatchLikeABrowser_data()
{
    QTest::addColumn<QString>("query");
    QTest::addColumn<bool>("matches");

    QTest::newRow("max-width") << u"(max-width: 1000px)"_s << true;
    QTest::newRow("max-width below") << u"(max-width: 999.5px)"_s << false;
    QTest::newRow("min-width") << u"(min-width: 1000px)"_s << true;
    QTest::newRow("min-width above") << u"(min-width: 1001px)"_s << false;
    QTest::newRow("min-height") << u"(min-height: 500px)"_s << true;
    QTest::newRow("max-height") << u"(max-height: 499px)"_s << false;
    QTest::newRow("exact width") << u"(width: 1000px)"_s << true;
    QTest::newRow("em") << u"(min-width: 62.5em)"_s << true;
    QTest::newRow("em above") << u"(min-width: 63em)"_s << false;
    QTest::newRow("landscape") << u"(orientation: landscape)"_s << true;
    QTest::newRow("portrait") << u"(orientation: portrait)"_s << false;
    QTest::newRow("at least") << u"(width >= 1000px)"_s << true;
    QTest::newRow("more than") << u"(width > 1000px)"_s << false;
    QTest::newRow("value first in brackets") << u"(900px < width)"_s << true;
    QTest::newRow("between") << u"(900px < width <= 1000px)"_s << true;
    QTest::newRow("outside") << u"(1000px < width < 1200px)"_s << false;
    QTest::newRow("downwards") << u"(600px >= height >= 500px)"_s << true;
    QTest::newRow("and") << u"(min-width: 900px) and (max-height: 600px)"_s << true;
    QTest::newRow("or") << u"(max-width: 100px) or (min-height: 100px)"_s << true;
    QTest::newRow("not") << u"not (max-width: 100px)"_s << true;
    QTest::newRow("brackets") << u"((max-width: 100px) or (min-width: 100px)) and (not (orientation: portrait))"_s
                              << true;
    QTest::newRow("list") << u"(max-width: 100px), (orientation: landscape)"_s << true;
    QTest::newRow("list without any") << u"(max-width: 100px), print"_s << false;
    QTest::newRow("screen") << u"screen and (min-width: 100px)"_s << true;
    QTest::newRow("only screen") << u"only screen"_s << true;
    QTest::newRow("all") << u"all"_s << true;
    QTest::newRow("print") << u"print"_s << false;
    QTest::newRow("not print") << u"not print"_s << true;
    QTest::newRow("not screen and") << u"not screen and (min-width: 100px)"_s << false;
    QTest::newRow("a name alone") << u"(width)"_s << true;
    QTest::newRow("motion") << u"(prefers-reduced-motion: reduce)"_s << false;
    QTest::newRow("no motion preference") << u"(prefers-reduced-motion: no-preference)"_s << true;
    QTest::newRow("dark") << u"(prefers-color-scheme: dark)"_s << false;
    QTest::newRow("light") << u"(prefers-color-scheme: light)"_s << true;
}

// Edge gave the same answers in a window of this size, light and without a wish for less motion.
void CssTest::mediaQueriesMatchLikeABrowser()
{
    QFETCH(QString, query);
    QFETCH(bool, matches);
    StyleSheet sheet;
    const auto added = sheet.add({}, u"@media "_s + query + u" { a { color: red } }"_s);
    QVERIFY2(added.has_value(), qPrintable(added ? QString() : added.error().message));
    Element element;
    element.tag = u"a"_s;

    QCOMPARE(sheet.declarationsFor(element, {.viewport = units.viewport}).size(), matches ? 1 : 0);
}

void CssTest::mediaQueriesAskAboutTheEnvironment()
{
    StyleSheet sheet;
    QVERIFY(sheet
                .add({},
                     u"@media (prefers-color-scheme: dark) { a { color: red } } "
                     "a { @media (prefers-reduced-motion) { width: 1px } }"_s)
                .has_value());
    Element element;
    element.tag = u"a"_s;
    const MediaEnvironment plain{.viewport = units.viewport};
    const MediaEnvironment dark{.viewport = units.viewport, .isDark = true};
    const MediaEnvironment still{.viewport = units.viewport, .prefersReducedMotion = true};

    QCOMPARE(sheet.declarationsFor(element, plain).size(), 0);
    QCOMPARE(sheet.declarationsFor(element, dark).keys(), QStringList{u"color"_s});
    QCOMPARE(sheet.declarationsFor(element, still).keys(), QStringList{u"width"_s});
    QVERIFY(sheet.changesBetween(plain, dark));
    QVERIFY(!sheet.changesBetween(plain, {.viewport = {10, 10}}));
}

void CssTest::supportsAsksWhatWeCanDo_data()
{
    QTest::addColumn<QString>("condition");
    QTest::addColumn<bool>("matches");

    QTest::newRow("a property") << u"(color: red)"_s << true;
    QTest::newRow("an unknown property") << u"(colour: red)"_s << false;
    QTest::newRow("an unknown value") << u"(width: red)"_s << false;
    QTest::newRow("a shorthand") << u"(margin: 1px 2px)"_s << true;
    QTest::newRow("a keyword") << u"(width: inherit)"_s << true;
    QTest::newRow("not") << u"not (colour: red)"_s << true;
    QTest::newRow("and") << u"(color: red) and (colour: red)"_s << false;
    QTest::newRow("or") << u"(color: red) or (colour: red)"_s << true;
    QTest::newRow("brackets") << u"((color: red) and (not (colour: red)))"_s << true;
    QTest::newRow("a selector") << u"selector(a > b:not(.c))"_s << true;
    QTest::newRow("an unknown selector") << u"selector(a:visited)"_s << false;
    QTest::newRow("not a selector") << u"not selector(a:visited)"_s << true;
}

// What is inside an untrue one may be anything.
void CssTest::supportsAsksWhatWeCanDo()
{
    QFETCH(QString, condition);
    QFETCH(bool, matches);
    StyleSheet sheet;
    const auto added = sheet.add({}, u"@supports "_s + condition + u" { a { color: red } }"_s);
    QVERIFY2(added.has_value(), qPrintable(added ? QString() : added.error().message));
    Element element;
    element.tag = u"a"_s;

    QCOMPARE(sheet.declarationsFor(element, {}).size(), matches ? 1 : 0);
}

void CssTest::conditionsInsideRules()
{
    StyleSheet sheet;
    const auto added = sheet.add({},
                                 u"@supports (colour: red) { a:visited { nonsense } @x { \"}\" } } "
                                 "a { @supports (colour: red) { nonsense: 1 } @supports (color: red) { width: 1px } } "
                                 "@media screen { @media (min-width: 10px) { a { height: 1px } } }"_s);
    QVERIFY2(added.has_value(), qPrintable(added ? QString() : added.error().message));
    Element element;
    element.tag = u"a"_s;

    QCOMPARE(sheet.declarationsFor(element, {}).keys(), QStringList{u"width"_s});
    QCOMPARE(sheet.declarationsFor(element, {.viewport = {10, 10}}).size(), 2);
}

void CssTest::brokenConditionsAreErrors_data()
{
    QTest::addColumn<QString>("css");

    QTest::newRow("unknown feature") << u"@media (hover: hover) { }"_s;
    QTest::newRow("unknown value") << u"@media (orientation: up) { }"_s;
    QTest::newRow("unknown type") << u"@media tv { }"_s;
    QTest::newRow("and with or") << u"@media (width) and (height) or (width) { }"_s;
    QTest::newRow("nothing") << u"@media { }"_s;
    QTest::newRow("a percentage") << u"@media (min-width: 50%) { }"_s;
    QTest::newRow("ranges that point apart") << u"@media (10px < width > 20px) { }"_s;
    QTest::newRow("too many brackets") << u"@media "_s + u"("_s.repeated(5000) + u"width"_s + u")"_s.repeated(5000)
            + u" { }"_s;
    QTest::newRow("too many blocks") << u"@media screen { "_s.repeated(1000);
    QTest::newRow("supports without brackets") << u"@supports color: red { }"_s;
    QTest::newRow("untrue supports left open") << u"@supports (colour: red) { a {"_s;
}

void CssTest::brokenConditionsAreErrors()
{
    QFETCH(QString, css);
    StyleSheet sheet;

    QVERIFY(!sheet.add(u"t.css"_s, css).has_value());
}

void CssTest::colorsAreTheOnesOfABrowser_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<int>("red");
    QTest::addColumn<int>("green");
    QTest::addColumn<int>("blue");
    QTest::addColumn<int>("alpha");

    QTest::newRow("hwb(120 10% 20%)") << u"hwb(120 10% 20%)"_s << 26 << 204 << 26 << 255;
    QTest::newRow("hwb(0 60% 60%)") << u"hwb(0 60% 60%)"_s << 128 << 128 << 128 << 255;
    QTest::newRow("hwb(200deg 0% 0% / 50%)") << u"hwb(200deg 0% 0% / 50%)"_s << 0 << 169 << 255 << 128;
    QTest::newRow("lab(50% 40 -30)") << u"lab(50% 40 -30)"_s << 165 << 91 << 171 << 255;
    QTest::newRow("lab(80 -20% 30%)") << u"lab(80 -20% 30%)"_s << 169 << 211 << 126 << 255;
    QTest::newRow("lch(60% 40 200)") << u"lch(60% 40 200)"_s << 0 << 163 << 167 << 255;
    QTest::newRow("lch(40 30% 0.5turn)") << u"lch(40 30% 0.5turn)"_s << 0 << 112 << 93 << 255;
    QTest::newRow("oklab(0.6 0.1 -0.1)") << u"oklab(0.6 0.1 -0.1)"_s << 159 << 99 << 186 << 255;
    QTest::newRow("oklab(60% -20% 10%)") << u"oklab(60% -20% 10%)"_s << 83 << 144 << 103 << 255;
    QTest::newRow("oklch(70% 0.15 150)") << u"oklch(70% 0.15 150)"_s << 76 << 184 << 106 << 255;
    QTest::newRow("oklch(0.5 30% none)") << u"oklch(0.5 30% none)"_s << 152 << 66 << 96 << 255;
    QTest::newRow("color-mix(in srgb, red, blue)") << u"color-mix(in srgb, red, blue)"_s << 128 << 0 << 128 << 255;
    QTest::newRow("color-mix(in srgb, red 25%, blue)")
        << u"color-mix(in srgb, red 25%, blue)"_s << 64 << 0 << 191 << 255;
    QTest::newRow("color-mix(in srgb, red, blue 25%)")
        << u"color-mix(in srgb, red, blue 25%)"_s << 191 << 0 << 64 << 255;
    QTest::newRow("color-mix(in srgb, red 20%, blue 20%)")
        << u"color-mix(in srgb, red 20%, blue 20%)"_s << 128 << 0 << 128 << 102;
    QTest::newRow("color-mix(in srgb-linear, red, lime)")
        << u"color-mix(in srgb-linear, red, lime)"_s << 188 << 188 << 0 << 255;
    QTest::newRow("color-mix(in oklab, white, black 40%)")
        << u"color-mix(in oklab, white, black 40%)"_s << 128 << 128 << 128 << 255;
    QTest::newRow("color-mix(in oklch, red, blue)") << u"color-mix(in oklch, red, blue)"_s << 186 << 0 << 194 << 255;
    QTest::newRow("color-mix(in oklch, white, blue)")
        << u"color-mix(in oklch, white, blue)"_s << 115 << 163 << 255 << 255;
    QTest::newRow("color-mix(in hsl, red, lime 30%)")
        << u"color-mix(in hsl, red, lime 30%)"_s << 255 << 153 << 0 << 255;
    QTest::newRow("color-mix(in hsl shorter hue, hsl(10 80% 50%), hsl(350 80% 50%))")
        << u"color-mix(in hsl shorter hue, hsl(10 80% 50%), hsl(350 80% 50%))"_s << 230 << 25 << 25 << 255;
    QTest::newRow("color-mix(in hwb, red, white)") << u"color-mix(in hwb, red, white)"_s << 255 << 128 << 128 << 255;
    QTest::newRow("color-mix(in lab, red, white)") << u"color-mix(in lab, red, white)"_s << 255 << 159 << 128 << 255;
    QTest::newRow("color-mix(in lch, yellow, purple)")
        << u"color-mix(in lch, yellow, purple)"_s << 255 << 89 << 80 << 255;
    QTest::newRow("color-mix(in srgb, transparent, red)")
        << u"color-mix(in srgb, transparent, red)"_s << 255 << 0 << 0 << 128;
    QTest::newRow("color-mix(in srgb, rgb(0 0 0 / 50%) 30%, color-mix(in srgb, red, blue))")
        << u"color-mix(in srgb, rgb(0 0 0 / 50%) 30%, color-mix(in srgb, red, blue))"_s << 105 << 0 << 105 << 217;
    QTest::newRow("color-mix(in oklab, #336699, transparent 40%)")
        << u"color-mix(in oklab, #336699, transparent 40%)"_s << 52 << 102 << 153 << 153;
}

// Edge painted these colours; it rounds in its own way, so each channel may be one off.
void CssTest::colorsAreTheOnesOfABrowser()
{
    QFETCH(QString, text);
    QFETCH(int, red);
    QFETCH(int, green);
    QFETCH(int, blue);
    QFETCH(int, alpha);

    const auto color = readColor(text);

    QVERIFY(color.has_value());
    const std::array wanted{red, green, blue, alpha};
    const std::array actual{color->red(), color->green(), color->blue(), color->alpha()};
    for (std::size_t i = 0; i < wanted.size(); ++i) {
        QVERIFY2(std::abs(actual[i] - wanted[i]) <= 1,
                 qPrintable(u"channel %1 is %2 instead of %3"_s.arg(i).arg(actual[i]).arg(wanted[i])));
    }
}

void CssTest::sizesThatMixAreWorkedOutLater_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<double>("pixels");

    QTest::newRow("min(50%, 80px)") << u"min(50%, 80px)"_s << 80.0;
    QTest::newRow("max(50%, 80px)") << u"max(50%, 80px)"_s << 100.0;
    QTest::newRow("clamp(50px, 50%, 80px)") << u"clamp(50px, 50%, 80px)"_s << 80.0;
    QTest::newRow("clamp(90px, 10%, 100px)") << u"clamp(90px, 10%, 100px)"_s << 90.0;
    QTest::newRow("calc(min(50%, 80px) + 10px)") << u"calc(min(50%, 80px) + 10px)"_s << 90.0;
    QTest::newRow("calc(100% - min(50%, 80px))") << u"calc(100% - min(50%, 80px))"_s << 120.0;
    QTest::newRow("calc(2 * max(10%, 15px))") << u"calc(2 * max(10%, 15px))"_s << 40.0;
    QTest::newRow("calc(max(10%, 15px) / 2)") << u"calc(max(10%, 15px) / 2)"_s << 10.0;
    QTest::newRow("min(50%, max(30px, 20%), 200px)") << u"min(50%, max(30px, 20%), 200px)"_s << 40.0;
    QTest::newRow("calc(-1 * min(50%, 80px) + 100px)") << u"calc(-1 * min(50%, 80px) + 100px)"_s << 20.0;
    QTest::newRow("min(2em, 10%)") << u"min(2em, 10%)"_s << 20.0;
    QTest::newRow("max(25% - 10px, 5em)") << u"max(25% - 10px, 5em)"_s << 50.0;
    QTest::newRow("a clamp in a clamp") << u"clamp(24px, calc(98% - clamp(12%, 60px, 60%) - 34px), 97%)"_s << 102.0;
    QTest::newRow("calc((10px + 5%) * 2)") << u"calc((10px + 5%) * 2)"_s << 40.0;
    QTest::newRow("calc(100% - (2 * calc(8px + 1%)))") << u"calc(100% - (2 * calc(8px + 1%)))"_s << 180.0;
}

// Edge measured the same, with a font of 10px in a box 200px wide.
void CssTest::sizesThatMixAreWorkedOutLater()
{
    QFETCH(QString, text);
    QFETCH(double, pixels);
    constexpr double whole = 200;

    const auto length = readLength(text, units);

    QVERIFY(length.has_value());
    QCOMPARE(length->resolveOrZero(whole), pixels);
    QVERIFY(!length->resolve(std::nullopt).has_value());
}

void CssTest::letterUnitsFollowTheFont()
{
    const ComputedStyle style = styleFrom(u"width: 10ch; height: 10ex; font-family: monospace; font-size: 40px"_s);
    const QFontMetricsF metrics(style.font);

    QCOMPARE(style.width.pixels, 10 * metrics.horizontalAdvance(u'0'));
    QCOMPARE(style.height.pixels, 10 * metrics.xHeight());
}

void CssTest::numbersCanBeWorkedOut()
{
    const ComputedStyle style
        = styleFrom(u"order: calc(2 * 3); opacity: calc(1 / 4); flex-grow: max(2, 3); color: rgb(calc(10 * 10) 0 0)"_s);

    QCOMPARE(style.order, 6);
    QCOMPARE(style.opacity, 0.25);
    QCOMPARE(style.grow, 3.0);
    QCOMPARE(style.color, QColor(100, 0, 0));
}

void CssTest::lightDarkFollowsTheScheme()
{
    const QString css = u"--paper: light-dark(#fff, #000); background-color: var(--paper); "
                        "border-top-color: light-dark(rgb(1, 2, 3), rgb(4, 5, 6))"_s;
    Units dark = units;
    dark.isDark = true;
    QStringList problems;

    const ComputedStyle inLight = styleFrom(css);
    const ComputedStyle inDark = computeStyle(parseDeclarations(css).value().normal, {}, dark, problems);

    QCOMPARE(problems, QStringList());
    QCOMPARE(inLight.background, QColor(255, 255, 255));
    QCOMPARE(inDark.background, QColor(0, 0, 0));
    QCOMPARE(inLight.borderColor.top, QColor(1, 2, 3));
    QCOMPARE(inDark.borderColor.top, QColor(4, 5, 6));
    // It has to be worked out again when the system changes its mind.
    QVERIFY(inDark.dependsOnViewport);
}

void CssTest::valuesThatCannotBeWorkedOut_data()
{
    QTest::addColumn<QString>("property");
    QTest::addColumn<QString>("value");

    QTest::newRow("two that mix, added") << u"width"_s << u"calc(min(1px, 1%) + max(1px, 1%))"_s;
    QTest::newRow("too many to compare later") << u"width"_s << u"min(1%"_s + u", 1px"_s.repeated(100) + u")"_s;
    QTest::newRow("a mix where pixels are needed") << u"border-top-width"_s << u"min(1px, 1%)"_s;
    QTest::newRow("a length as a number") << u"order"_s << u"calc(1px * 2)"_s;
    QTest::newRow("colour mixed with itself without end")
        << u"color"_s << u"color-mix(in srgb, "_s.repeated(5000) + u"red"_s + u", red)"_s.repeated(5000);
    QTest::newRow("mix in an unknown space") << u"color"_s << u"color-mix(in cmyk, red, blue)"_s;
    QTest::newRow("mix with nothing of both") << u"color"_s << u"color-mix(in srgb, red 0%, blue 0%)"_s;
    QTest::newRow("one colour for two schemes") << u"color"_s << u"light-dark(red)"_s;
    QTest::newRow("a bad colour for the dark") << u"color"_s << u"light-dark(red, nothing)"_s;
    QTest::newRow("only one scheme") << u"color-scheme"_s << u"dark"_s;
    QTest::newRow("too few parts") << u"color"_s << u"oklch(0.5 0.1)"_s;
}

void CssTest::valuesThatCannotBeWorkedOut()
{
    QFETCH(QString, property);
    QFETCH(QString, value);

    QVERIFY(!isReadable(property, value));
}

void CssTest::textPropertiesAreRead()
{
    const ComputedStyle style = styleFrom(u"white-space: pre-line; overflow-wrap: normal; word-break: break-all; "
                                          "text-transform: uppercase; text-shadow: 1px 2px red, 3px 4px 5px blue"_s);

    QVERIFY(style.wrapsText);
    QCOMPARE(style.spaces, Spaces::PreserveLines);
    QVERIFY(!style.breaksLongWords);
    QCOMPARE(style.wordBreak, WordBreak::BreakAll);
    QCOMPARE(style.font.capitalization(), QFont::AllUppercase);
    QCOMPARE(style.textShadows.size(), 2);
    QCOMPARE(style.textShadows.first().offset, QPointF(1, 2));

    const ComputedStyle inside = styleFrom({}, style);
    QCOMPARE(inside.spaces, Spaces::PreserveLines);
    QCOMPARE(inside.textShadows, style.textShadows);
    QCOMPARE(styleFrom(u"white-space: initial"_s, style).spaces, Spaces::Collapse);
}

void CssTest::bordersAndOutlinesAreRead()
{
    const ComputedStyle style = styleFrom(u"color: red; border: 2px solid; border-style: solid none hidden; "
                                          "outline: solid 3px; outline-offset: 4px"_s);

    QCOMPARE(style.borderWidth, (Sides<double>{.top = 2, .right = 0, .bottom = 0, .left = 0}));
    QCOMPARE(style.outlineWidth, 3.0);
    QCOMPARE(style.outlineOffset, 4.0);
    QCOMPARE(style.outlineColor, QColor(Qt::red));
    QCOMPARE(styleFrom(u"outline-width: 3px"_s).outlineWidth, 0.0);
    QCOMPARE(styleFrom(u"outline: 2px solid blue"_s).outlineColor, QColor(Qt::blue));

    const ComputedStyle lines = styleFrom(u"border: dashed red 2px; border-left: double; outline: dotted"_s);
    QCOMPARE(lines.borderStyle.top, LineStyle::Dashed);
    QCOMPARE(lines.borderStyle.left, LineStyle::Double);
    QCOMPARE(lines.borderWidth.left, 3.0);
    QCOMPARE(lines.outlineStyle, LineStyle::Dotted);
    QCOMPARE(lines.outlineWidth, 3.0);
    const ComputedStyle named = styleFrom(u"--w: 2px; --c: blue; border: var(--w) solid var(--c)"_s);
    QCOMPARE(named.borderWidth.top, 2.0);
    QCOMPARE(named.borderColor.top, QColor(Qt::blue));
    const ComputedStyle shadows = styleFrom(u"box-shadow: inset 1px 2px 3px, 4px 5px; isolation: isolate"_s);
    QVERIFY(shadows.shadows.at(0).isInset);
    QVERIFY(!shadows.shadows.at(1).isInset);
    QVERIFY(shadows.isIsolated);
}

// Edge gives the same values for these stops.
void CssTest::linearTimingGoesThroughItsPoints_data()
{
    QTest::addColumn<QString>("stops");
    QTest::addColumn<double>("time");
    QTest::addColumn<double>("expected");

    QTest::newRow("evenly spread") << u"0, 1, 0"_s << 0.25 << 0.5;
    QTest::newRow("placed") << u"0, 1 20%, 0"_s << 0.1 << 0.5;
    QTest::newRow("after a placed one") << u"0, 1 20%, 0"_s << 0.6 << 0.5;
    QTest::newRow("held") << u"0, 0.5 30% 70%, 1"_s << 0.5 << 0.5;
    QTest::newRow("jump") << u"0, 0 50%, 1 50%, 1"_s << 0.75 << 1.0;
    QTest::newRow("overshoot") << u"0, 1.5, 1"_s << 0.5 << 1.5;
    QTest::newRow("before the first stop") << u"0 20%, 1"_s << 0.0 << -0.25;
}

void CssTest::linearTimingGoesThroughItsPoints()
{
    QFETCH(QString, stops);
    QFETCH(double, time);
    QFETCH(double, expected);

    const ComputedStyle style = styleFrom(u"animation: move 1s linear(%1)"_s.arg(stops));

    QCOMPARE(style.animations.size(), 1);
    QCOMPARE(style.animations.constFirst().timing.at(time), expected);
}

void CssTest::transformsWithOtherFunctionsMoveThroughMatrices()
{
    const auto from = readTransform(u"translateX(10px)"_s, units);
    const auto to = readTransform(u"rotate(90deg) scale(2)"_s, units);
    QVERIFY(from && to);
    const auto at = [&from, &to](double progress) {
        return toMatrix(between(*from, *to, progress), {100, 100}).map(QPointF(10, 0));
    };
    const auto isAt = [](QPointF actual, QPointF expected) { return (actual - expected).manhattanLength() < 0.001; };

    QVERIFY(isAt(at(0), {20, 0}));
    QVERIFY(isAt(at(1), {0, 20}));
    // Half the move, half the turn and one and a half times the size.
    const double half = 15 * std::numbers::sqrt2 / 2;
    QVERIFY(isAt(at(0.5), {5 + half, half}));
}

void CssTest::aKeyframeCanHaveItsOwnTiming()
{
    const ComputedStyle style = styleFrom(u"animation: move 100ms linear"_s);
    QList<StyledKeyframe> keyframes{
        {.position = 0, .properties = {u"opacity"_s}, .style = styleFrom(u"opacity: 0"_s)},
        {.position = 0.5, .properties = {u"opacity"_s}, .style = styleFrom(u"opacity: 0.5"_s)},
        {.position = 1, .properties = {u"opacity"_s}, .style = styleFrom(u"opacity: 1"_s)},
    };
    keyframes.first().timing = styleFrom(u"animation: move 1s steps(1)"_s).animations.constFirst().timing;
    Motion motion;
    motion.setTarget(style, ScreenTime(0));
    motion.addAnimation(style.animations.constFirst(), keyframes, ScreenTime(0));

    QCOMPARE(motion.styleAt(ScreenTime(25)).opacity, 0.0);
    QCOMPARE(motion.styleAt(ScreenTime(75)).opacity, 0.75);
}

void CssTest::transitionsRunEachWithTheirOwnTiming()
{
    const QString timing = u"transition: opacity 100ms linear, width 200ms linear 100ms;"_s;
    Motion motion;
    motion.setTarget(styleFrom(timing + u"opacity: 0; width: 0px; height: 0px"_s), ScreenTime(0));

    motion.setTarget(styleFrom(timing + u"opacity: 1; width: 100px; height: 100px"_s), ScreenTime(1000));

    const ComputedStyle early = motion.styleAt(ScreenTime(1050));
    QCOMPARE(early.opacity, 0.5);
    QCOMPARE(early.width.pixels, 0.0);
    // Without a transition of its own, a property changes at once.
    QCOMPARE(early.height.pixels, 100.0);
    QCOMPARE(motion.styleAt(ScreenTime(1200)).width.pixels, 50.0);
    QVERIFY(motion.removeEnded(ScreenTime(1299)));
    QVERIFY(!motion.removeEnded(ScreenTime(1300)));
}

void CssTest::filtersAndShapesChangeSmoothly()
{
    const QString timing = u"transition: all 100ms linear;"_s;
    const auto halfway = [&timing](const QString &from, const QString &to) {
        Motion motion;
        motion.setTarget(styleFrom(timing + from), ScreenTime(0));
        motion.setTarget(styleFrom(timing + to), ScreenTime(0));
        return motion.styleAt(ScreenTime(50));
    };

    QCOMPARE(halfway(u"filter: blur(2px)"_s, u"filter: blur(6px)"_s).filter.constFirst().amount, 4.0);
    // From nothing it begins with what changes nothing.
    QCOMPARE(halfway({}, u"filter: brightness(2)"_s).filter.constFirst().amount, 1.5);
    QCOMPARE(halfway({}, u"filter: blur(6px)"_s).filter.constFirst().amount, 3.0);
    const ClipShape shape
        = halfway(u"clip-path: inset(10px round 2px)"_s, u"clip-path: inset(30px round 6px)"_s).clipPath;
    QCOMPARE(shape.lengths.constFirst().pixels, 20.0);
    QCOMPARE(shape.radius.pixels, 4.0);
    QCOMPARE(halfway(u"font-size: 10px"_s, u"font-size: 20px"_s).font.pixelSize(), 15);
    QCOMPARE(halfway(u"border-radius: 4px"_s, u"border-radius: 8px"_s).radius.topLeft.across.pixels, 6.0);
}

void CssTest::aTransitionTurnsAroundWhereItIs()
{
    const QString timing = u"transition: all 100ms linear;"_s;
    Motion motion;
    motion.setTarget(styleFrom(timing + u"opacity: 0"_s), ScreenTime(0));
    motion.setTarget(styleFrom(timing + u"opacity: 1"_s), ScreenTime(0));

    motion.setTarget(styleFrom(timing + u"opacity: 0"_s), ScreenTime(50));

    QCOMPARE(motion.styleAt(ScreenTime(50)).opacity, 0.5);
    QCOMPARE(motion.styleAt(ScreenTime(100)).opacity, 0.25);
}

void CssTest::animationsFollowTheirKeyframes_data()
{
    QTest::addColumn<QString>("animation");
    QTest::addColumn<double>("time");
    QTest::addColumn<double>("expected");

    // The keyframes go to 100 pixels at 40 % and to 0 at the end; without any effect it is 7.
    QTest::newRow("first part") << u"move 1000ms linear"_s << 200.0 << 50.0;
    QTest::newRow("second part") << u"move 1000ms linear"_s << 700.0 << 50.0;
    QTest::newRow("ended") << u"move 1000ms linear"_s << 1500.0 << 7.0;
    QTest::newRow("stays at the end") << u"move 400ms linear 0s 1 reverse forwards"_s << 1500.0 << 0.0;
    QTest::newRow("waits") << u"move 1000ms linear 500ms"_s << 100.0 << 7.0;
    QTest::newRow("fills while waiting") << u"move 1000ms linear 500ms both"_s << 100.0 << 0.0;
    QTest::newRow("repeats") << u"move 1000ms linear infinite"_s << 5400.0 << 100.0;
    QTest::newRow("turns back") << u"move 1000ms linear 2 alternate"_s << 1600.0 << 100.0;
    QTest::newRow("paused") << u"move 1000ms linear -200ms paused"_s << 900.0 << 50.0;
    QTest::newRow("endless without duration") << u"move 0s linear infinite forwards"_s << 300.0 << 0.0;
    QTest::newRow("in steps") << u"move 1000ms steps(2)"_s << 300.0 << 50.0;
}

void CssTest::animationsFollowTheirKeyframes()
{
    QFETCH(QString, animation);
    QFETCH(double, time);
    QFETCH(double, expected);
    StyleSheet sheet;
    QVERIFY(sheet.add({},
                      u"@keyframes move { from, to { transform: translateX(0px) }"
                      "40% { transform: translateX(100px) } }"_s));
    const ComputedStyle style = styleFrom(u"transform: translateX(7px); animation: "_s + animation);
    QList<StyledKeyframe> keyframes;
    const auto frames = sheet.keyframes(u"move"_s);
    for (const Keyframe &keyframe : frames) {
        keyframes.append(
            {.position = keyframe.position,
             .properties = keyframe.declarations.keys(),
             .style = computeStyle(keyframe.declarations, style, units, *std::make_unique<QStringList>())});
    }
    Motion motion;
    motion.setTarget(style, ScreenTime(0));
    motion.addAnimation(style.animations.constFirst(), keyframes, ScreenTime(0));

    QCOMPARE(moved(motion.styleAt(ScreenTime(time))).x(), expected);
}

QTEST_MAIN(CssTest)
#include "tst_css.moc"
