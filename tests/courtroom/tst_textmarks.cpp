// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/messagetext.h"
#include "courtroom/textmarks.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using ao::look::EffectRange;
using ao::look::LetterEffect;
using ao2::TextColor;

namespace {

// The selection stands between < and >.
Draft draftOf(QString text)
{
    const qsizetype start = text.indexOf(u'<');
    text.remove(u'<');
    const qsizetype length = text.indexOf(u'>') - start;
    text.remove(u'>');
    return {.text = text, .start = start, .length = length, .effects = {}};
}

Draft cursorAt(const QString &text, qsizetype place)
{
    return {.text = text, .start = place, .length = 0, .effects = {}};
}

QString shown(const Draft &draft)
{
    return QString(draft.text).insert(draft.start + draft.length, u'>').insert(draft.start, u'<');
}

QString plain(const QString &text)
{
    return readMessageText(text, TextColor::white, {}).text;
}

} // namespace

// What the buttons for selected words do to the markup of a message.
class TextMarksTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void wordsGetMarks_data();
    void wordsGetMarks();
    void wordsGetColors_data();
    void wordsGetColors();
    void momentsComeToTheCursor();
    void theSelectionTellsItsMarks();
    void effectsStayWithTheirWords();
    void theLettersStayTheSame();
};

void TextMarksTest::wordsGetMarks_data()
{
    QTest::addColumn<QString>("before");
    QTest::addColumn<TextMark>("mark");
    QTest::addColumn<QString>("after");
    const auto row = [](const char *name, const QString &before, TextMark mark, const QString &after) {
        QTest::newRow(name) << before << mark << after;
    };
    row("bold", u"I <am> here"_s, TextMark::Bold, u"I \\b<am>\\b here"_s);
    row("not bold", u"I \\b<am>\\b here"_s, TextMark::Bold, u"I <am> here"_s);
    row("selected with its codes", u"I <\\bam\\b> here"_s, TextMark::Bold, u"I <am> here"_s);
    row("the start of something bold", u"\\b<one> two\\b"_s, TextMark::Bold, u"<one>\\b two\\b"_s);
    row("the middle of something bold", u"\\ba <b> c\\b"_s, TextMark::Bold, u"\\ba \\b<b>\\b c\\b"_s);
    row("partly bold", u"<one \\btwo\\b>"_s, TextMark::Bold, u"\\b<one two>\\b"_s);
    row("over the end of something bold", u"\\bone <two\\b three>"_s, TextMark::Bold, u"\\bone <two three>\\b"_s);
    row("until the end", u"\\b<one> two"_s, TextMark::Bold, u"<one>\\b two"_s);
    row("italic inside bold", u"\\b<one>\\b"_s, TextMark::Italic, u"\\b\\i<one>\\i\\b"_s);
    row("slower", u"a <b> c"_s, TextMark::Slower, u"a {<b>} c"_s);
    row("slower again", u"a {<b>} c"_s, TextMark::Slower, u"a {{<b>}} c"_s);
    row("not slower than that", u"{{{<b>}}}"_s, TextMark::Slower, u"{{{<b>}}}"_s);
    row("less slow", u"a {{<b>}} c"_s, TextMark::Faster, u"a {<b>} c"_s);
    row("less slow through other codes", u"{\\b<b>\\b}"_s, TextMark::Faster, u"\\b<b>\\b"_s);
    row("a part less slow", u"{<a> b}"_s, TextMark::Faster, u"<a>{ b}"_s);
    row("faster", u"a <b> c"_s, TextMark::Faster, u"a }<b>{ c"_s);
    row("a shake", u"a <b> c"_s, TextMark::Shake, u"a \\s<b> c"_s);
    row("no shake", u"a \\s\\b<b>\\b c"_s, TextMark::Shake, u"a \\b<b>\\b c"_s);
    row("a flash", u"<b>"_s, TextMark::Flash, u"\\f<b>"_s);
    row("a pause", u"a <b>"_s, TextMark::Pause, u"a \\p500<b>"_s);
    row("a pause before a number", u"in <3 days>"_s, TextMark::Pause, u"in \\p500{}<3 days>"_s);
    row("no pause before a number", u"in \\p500{}<3 days>"_s, TextMark::Pause, u"in <3 days>"_s);
    row("another pause goes too", u"a \\p<b>"_s, TextMark::Pause, u"a <b>"_s);
    row("brackets are letters", u"<(a)>"_s, TextMark::Bold, u"\\b<(a)>\\b"_s);
    row("a backslash is a letter", u"<\\\\>"_s, TextMark::Bold, u"\\b<\\\\>\\b"_s);
    row("only codes", u"a <\\s> b"_s, TextMark::Bold, u"a <>\\s b"_s);
}

void TextMarksTest::wordsGetMarks()
{
    QFETCH(QString, before);
    QFETCH(TextMark, mark);
    QTEST(shown(withMark(draftOf(before), mark)), "after");
}

void TextMarksTest::wordsGetColors_data()
{
    QTest::addColumn<QString>("before");
    QTest::addColumn<TextColor>("color");
    QTest::addColumn<QString>("after");
    const auto row = [](const char *name, const QString &before, TextColor color, const QString &after) {
        QTest::newRow(name) << before << color << after;
    };
    row("red", u"a <b> c"_s, TextColor::red, u"a ~<b>~ c"_s);
    row("another one", u"a ~<b>~ c"_s, TextColor::green, u"a `<b>` c"_s);
    row("the same one", u"a ~<b>~ c"_s, TextColor::red, u"a ~<b>~ c"_s);
    row("none", u"a ~<b>~ c"_s, TextColor::white, u"a <b> c"_s);
    row("none for a part", u"~<a> b~"_s, TextColor::white, u"<a>~ b~"_s);
    row("none for the middle", u"~a <b> c~"_s, TextColor::white, u"~a ~<b>~ c~"_s);
    row("the same for a part", u"~a <b> c~"_s, TextColor::red, u"~a <b> c~"_s);
    row("another for a part", u"~a <b> c~"_s, TextColor::green, u"~a ~`<b>`~ c~"_s);
    row("over other colors", u"<a ~b~ c>"_s, TextColor::green, u"`<a b c>`"_s);
    row("over the end of another", u"~a <b~ c>"_s, TextColor::green, u"~a ~`<b c>`"_s);
    row("with other codes", u"\\b~<b>~\\b"_s, TextColor::white, u"\\b<b>\\b"_s);
    row("thoughts", u"a <b>"_s, TextColor::blue, u"a (<b>)"_s);
    row("thoughts already", u"a (<b>)"_s, TextColor::blue, u"a (<b>)"_s);
    row("inside thoughts", u"(a <b>)"_s, TextColor::red, u"(a ~<b>~)"_s);
    row("not inside thoughts any more", u"(a ~<b>~)"_s, TextColor::white, u"(a <b>)"_s);
    row("around thoughts", u"<a (b)>"_s, TextColor::red, u"~<a (b)>~"_s);
}

void TextMarksTest::wordsGetColors()
{
    QFETCH(QString, before);
    QFETCH(TextColor, color);
    QTEST(shown(withColor(draftOf(before), color)), "after");
}

void TextMarksTest::momentsComeToTheCursor()
{
    Draft draft = withMark(cursorAt(u"No!"_s, 3), TextMark::Shake);
    QCOMPARE(draft.text, u"No!\\s"_s);
    QCOMPARE(draft.start, 5);
    QCOMPARE(draft.length, 0);
    draft = withMark(draft, TextMark::Shake);
    QCOMPARE(draft.text, u"No!\\s\\s"_s);
    QCOMPARE(withMark(cursorAt(u"ab"_s, 1), TextMark::LineBreak).text, u"a\\nb"_s);
    QCOMPARE(withMark(cursorAt(u"\\sb"_s, 1), TextMark::Flash).text, u"\\s\\fb"_s);
    QCOMPARE(withMark(cursorAt({}, 0), TextMark::Pause).text, u"\\p500"_s);
    // Nothing to give it to.
    QCOMPARE(withMark(cursorAt(u"ab"_s, 1), TextMark::Bold).text, u"ab"_s);
    QCOMPARE(withColor(cursorAt(u"ab"_s, 1), TextColor::red).text, u"ab"_s);
}

void TextMarksTest::theSelectionTellsItsMarks()
{
    SelectedMarks marks = selectedMarks(draftOf(u"\\s{{\\b~<two> words~\\b}}"_s));
    QVERIFY(marks.isBold);
    QVERIFY(!marks.isItalic);
    QCOMPARE(marks.slowness, 2);
    QVERIFY(marks.shakes);
    QVERIFY(!marks.flashes && !marks.pauses);
    QCOMPARE(marks.color, TextColor::red);
    marks = selectedMarks(draftOf(u"<\\bone\\b }two>{"_s));
    QVERIFY(!marks.isBold);
    marks = selectedMarks(draftOf(u"}<two>{"_s));
    QCOMPARE(marks.slowness, -1);
    QCOMPARE(selectedMarks(draftOf(u"<~a~ b>"_s)).color, TextColor::white);
}

void TextMarksTest::effectsStayWithTheirWords()
{
    Draft draft = draftOf(u"one <two> three"_s);
    draft.effects = {{.start = 4, .length = 3, .effect = LetterEffect::Wave},
                     {.start = 8, .length = 5, .effect = LetterEffect::Shake}};
    draft = withMark(draft, TextMark::Bold);
    QCOMPARE(draft.text, u"one \\btwo\\b three"_s);
    QCOMPARE(draft.effects,
             (QList<EffectRange>{{.start = 6, .length = 3, .effect = LetterEffect::Wave},
                                 {.start = 12, .length = 5, .effect = LetterEffect::Shake}}));
    draft = withMark(draft, TextMark::Bold);
    QCOMPARE(draft.effects.constFirst(), (EffectRange{.start = 4, .length = 3, .effect = LetterEffect::Wave}));
}

// Whatever was written, a button changes no word, and most of them can be taken back.
void TextMarksTest::theLettersStayTheSame()
{
    constexpr int tries = 3000;
    constexpr int longest = 14;
    const QStringList parts{u"a"_s, u"b "_s, u"7"_s,   u"\\b"_s,  u"\\i"_s, u"{"_s,  u"}"_s, u"~"_s,    u"`"_s,
                            u"("_s, u")"_s,  u"\\s"_s, u"\\p5"_s, u"\\n"_s, u"\\"_s, u"["_s, u"\\c2"_s, u"é"_s};
    const auto bracketless = [](const QString &text) { return QString(text).remove(u'(').remove(u')'); };
    QRandomGenerator random(1);
    for (int i = 0; i < tries; ++i) {
        Draft draft;
        for (int count = random.bounded(longest); count >= 0; --count) {
            draft.text += parts.at(random.bounded(parts.size()));
        }
        draft.start = random.bounded(draft.text.size() + 1);
        draft.length = random.bounded(draft.text.size() - draft.start + 1);
        for (int number = 0; number <= static_cast<int>(TextMark::Pause); ++number) {
            const auto mark = static_cast<TextMark>(number);
            const Draft changed = withMark(draft, mark);
            QVERIFY(changed.start >= 0 && changed.start + changed.length <= changed.text.size());
            if (draft.length == 0) {
                continue;
            }
            QCOMPARE(plain(changed.text), plain(draft.text));
            if (mark == TextMark::Bold && changed.length > 0) {
                QVERIFY2(selectedMarks(changed).isBold != selectedMarks(draft).isBold, qPrintable(draft.text));
            }
        }
        for (const TextColor color : {TextColor::white, TextColor::red, TextColor::blue}) {
            const Draft changed = withColor(draft, color);
            QCOMPARE(bracketless(plain(changed.text)), bracketless(plain(draft.text)));
        }
    }
}

QTEST_GUILESS_MAIN(TextMarksTest)
#include "tst_textmarks.moc"
