#include "ui/motion.h"
#include "ui/style.h"
#include "ui/stylesheet.h"
#include "ui/values.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr Units units{.fontSize = 10, .rootFontSize = 16, .viewport = {1000, 500}};

ComputedStyle styleFrom(const QString &css, const ComputedStyle &parent = {})
{
    QStringList problems;
    ComputedStyle style = computeStyle(parseDeclarations(css).value(), parent, units, problems);
    if (!problems.isEmpty()) {
        qWarning() << problems;
    }
    return style;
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
    void selectorsSeeAttributes_data();
    void selectorsSeeAttributes();
    void selectorsSeeTheStateOfOtherElements();
    void transitionsRunEachWithTheirOwnTiming();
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
    QTest::newRow("grid line from the end") << u"grid-column-start"_s << u"-1"_s;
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
}

void CssTest::circularVariablesAreEmpty()
{
    QStringList problems;

    (void)computeStyle(parseDeclarations(u"--a: var(--b); --b: var(--a); width: var(--a)"_s).value(), {}, units,
                       problems);

    QCOMPARE(problems, QStringList{u"width: "_s});
}

void CssTest::unreadableValuesAreReported()
{
    QStringList problems;

    (void)computeStyle(parseDeclarations(u"width: 12parsecs; height: 5px"_s).value(), {}, units, problems);

    QCOMPARE(problems, QStringList{u"width: 12parsecs"_s});
}

void CssTest::loadErrorsNameTheLine_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<int>("line");

    QTest::newRow("unknown property") << u"a {\n  color: red;\n  colour: red;\n}"_s << 3;
    QTest::newRow("unknown selector") << u"a { }\n\nb:has(c) { }"_s << 3;
    QTest::newRow("missing brace") << u"a {\n color: red;"_s << 1;
    QTest::newRow("unknown at-rule") << u"@media print { }"_s << 1;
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

    QCOMPARE(sheet.declarationsFor(element, 0).value(u"color"_s), u"green"_s);
    element.id = u"one"_s;
    QCOMPARE(sheet.declarationsFor(element, 0).value(u"color"_s), u"red"_s);
}

void CssTest::hoveredElementsKeepTheirOtherRules()
{
    StyleSheet sheet;
    QVERIFY(sheet.add({}, u"div { width: 1px } div:hover { height: 2px }"_s));
    Element element;
    element.tag = u"div"_s;

    QCOMPARE(sheet.declarationsFor(element, 0).size(), 1);
    element.states = State::Hover;
    QCOMPARE(sheet.declarationsFor(element, 0).size(), 2);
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
    QCOMPARE(sheet.declarationsFor(field, 0).size(), 0);
    QCOMPARE(sheet.declarationsFor(field, 0, placeholderBox).size(), 3);
    // The state of the field is for the second rule to see.
    field.states = State::PlaceholderShown;
    const Declarations declarations = sheet.declarationsFor(field, 0, placeholderBox);
    QCOMPARE(declarations.size(), 4);
    const ComputedStyle style = styleFrom(u"color: #f00; font-style: italic; opacity: 0.25"_s);
    QVERIFY(style.font.italic());
    QCOMPARE(style.opacity, 0.25);
    QCOMPARE(style.color, QColor(Qt::red));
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

    QCOMPARE(sheet.declarationsFor(element, 0).size(), matches ? 1 : 0);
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
    QCOMPARE(sheet.declarationsFor(option, 0).size(), 0);
    select.states = State::Open;
    QCOMPARE(sheet.declarationsFor(option, 0).size(), 1);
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
