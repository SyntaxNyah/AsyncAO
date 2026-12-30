// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/messagetext.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using ao2::TextColor;

namespace {

MessageText read(const QString &message, const TextSpeed &speed = {})
{
    return readMessageText(message, TextColor::white, speed);
}

QList<int> letterTimes(const MessageText &text)
{
    QList<int> times;
    for (const Letter &letter : text.letters) {
        times.append(static_cast<int>(letter.time.count()));
    }
    return times;
}

QList<int> blipTimes(const MessageText &text)
{
    QList<int> times;
    for (const std::chrono::milliseconds time : text.blips) {
        times.append(static_cast<int>(time.count()));
    }
    return times;
}

// The text with the number of its color before each part; X stands for an exact one.
QString colored(const MessageText &text)
{
    QString result;
    qsizetype start = 0;
    for (const StyledPart &part : text.styles) {
        const auto *color = std::get_if<TextColor>(&part.style.color);
        result += u'<' + (color != nullptr ? QString::number(static_cast<int>(*color)) : u"X"_s) + u'>';
        result += QStringView(text.text).sliced(start, part.length);
        start += part.length;
    }
    return result;
}

} // namespace

// What a message says and when each letter of it appears, as AO2-Client plays it.
class MessageTextTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void markupIsTakenOut_data();
    void markupIsTakenOut();
    void writtenTextKeepsItsColors_data();
    void writtenTextKeepsItsColors();
    void colorsCanBeWritten();
    void colorsNest_data();
    void colorsNest();
    void alignmentIsReadFromTheStart();
    void boldAndItalicAreToggled();
    void lettersFollowTheSpeed_data();
    void lettersFollowTheSpeed();
    void blipsComeEverySoManyLetters_data();
    void blipsComeEverySoManyLetters();
    void effectsHaveTheirMoment();
    void thoughtsAreNotSpoken();
    void combinedCharactersAppearAtOnce();
    void anyTextIsRead();
};

void MessageTextTest::markupIsTakenOut_data()
{
    QTest::addColumn<QString>("message");
    QTest::addColumn<QString>("text");

    QTest::newRow("plain") << u"Hello."_s << u"Hello."_s;
    QTest::newRow("empty") << QString() << QString();
    QTest::newRow("speed") << u"a{b}}c"_s << u"abc"_s;
    QTest::newRow("escaped") << u"\\\\ \\{ \\~ \\x"_s << u"\\ { ~ x"_s;
    QTest::newRow("line break") << u"one\\ntwo"_s << u"one\ntwo"_s;
    QTest::newRow("effects and pauses") << u"a\\sb\\fc\\pd\\p250e"_s << u"abcde"_s;
    QTest::newRow("brackets stay") << u"(a) [b] `c`"_s << u"(a) [b] c"_s;
    QTest::newRow("bad exact color") << u"\\c#12zz00a"_s << u"c#12zz00a"_s;
    QTest::newRow("backslash at the end") << u"a\\"_s << u"a"_s;
}

void MessageTextTest::markupIsTakenOut()
{
    QFETCH(const QString, message);
    QFETCH(const QString, text);
    QCOMPARE(read(message).text, text);
}

void MessageTextTest::colorsNest_data()
{
    QTest::addColumn<QString>("message");
    QTest::addColumn<QString>("expected");

    QTest::newRow("one") << u"a`b`c"_s << u"<0>a<1>b<0>c"_s;
    QTest::newRow("inside another") << u"`a~b~c`d"_s << u"<1>a<2>b<1>c<0>d"_s;
    QTest::newRow("crossed") << u"`a~b`c"_s << u"<1>a<2>b<1>c"_s;
    QTest::newRow("brackets have their color") << u"a(b)c"_s << u"<0>a<4>(b)<0>c"_s;
    QTest::newRow("end without a start") << u"a)b"_s << u"<0>a)b"_s;
    QTest::newRow("by number") << u"a\\c2b`c`d"_s << u"<0>a<2>b<1>c<2>d"_s;
    QTest::newRow("rainbow, named and exact") << u"\\cra\\cpb\\c#102030c"_s << u"<9>a<X>b<X>c"_s;
}

void MessageTextTest::colorsNest()
{
    QFETCH(const QString, message);
    QFETCH(const QString, expected);
    QCOMPARE(colored(read(message)), expected);
}

void MessageTextTest::alignmentIsReadFromTheStart()
{
    QCOMPARE(read(u"~~a"_s).alignment, Qt::AlignHCenter);
    QCOMPARE(read(u"~>a"_s).alignment, Qt::AlignRight);
    QCOMPARE(read(u"<>a"_s).alignment, Qt::AlignJustify);
    QCOMPARE(read(u"~~a"_s).text, u"a"_s);
    QCOMPARE(read(u"a~~"_s).alignment, Qt::AlignLeft);
}

void MessageTextTest::boldAndItalicAreToggled()
{
    const MessageText text = read(u"a\\bb\\ic\\bd"_s);
    QCOMPARE(text.styles.size(), 4);
    QVERIFY(!text.styles.at(0).style.isBold);
    QVERIFY(text.styles.at(1).style.isBold && !text.styles.at(1).style.isItalic);
    QVERIFY(text.styles.at(2).style.isBold && text.styles.at(2).style.isItalic);
    QVERIFY(!text.styles.at(3).style.isBold && text.styles.at(3).style.isItalic);
}

void MessageTextTest::lettersFollowTheSpeed_data()
{
    QTest::addColumn<QString>("message");
    QTest::addColumn<QList<int>>("times");
    QTest::addColumn<int>("length");

    QTest::newRow("usual") << u"abc"_s << QList{0, 40, 80} << 120;
    QTest::newRow("slower") << u"{abc"_s << QList{0, 50, 100} << 150;
    QTest::newRow("no slower than the slowest") << u"{{{{{{ab"_s << QList{0, 90} << 180;
    QTest::newRow("all at once") << u"}}}}abc"_s << QList{0, 0, 0} << 0;
    QTest::newRow("punctuation") << u"a.b"_s << QList{0, 40, 160} << 200;
    QTest::newRow("punctuation has a longest pause") << u"{{{.b"_s << QList{0, 135} << 225;
    QTest::newRow("fast punctuation") << u"}}.b"_s << QList{0, 10} << 20;
    QTest::newRow("line breaks take no time") << u"a\\nb"_s << QList{0, 40, 40} << 80;
    QTest::newRow("pause") << u"a\\pb"_s << QList{0, 1040} << 1080;
    QTest::newRow("pause with a length") << u"a\\p250b"_s << QList{0, 290} << 330;
    QTest::newRow("longest pause") << u"a\\p99999999999b"_s << QList{0, 10040} << 10080;
}

void MessageTextTest::lettersFollowTheSpeed()
{
    QFETCH(const QString, message);
    QFETCH(const QList<int>, times);
    QFETCH(const int, length);
    const MessageText text = read(message);
    QCOMPARE(letterTimes(text), times);
    QCOMPARE(text.length.count(), length);
}

void MessageTextTest::blipsComeEverySoManyLetters_data()
{
    QTest::addColumn<QString>("message");
    QTest::addColumn<int>("lettersPerBlip");
    QTest::addColumn<bool>("onSpaces");
    QTest::addColumn<QList<int>>("times");

    QTest::newRow("every second") << u"abcde"_s << 2 << false << QList{0, 80, 160};
    // AO2-Client's own example: "I am you" blips on I, a, y and u.
    QTest::newRow("spaces are passed over") << u"I am you"_s << 2 << false << QList{0, 80, 200, 280};
    QTest::newRow("spaces count") << u"a b"_s << 1 << true << QList{0, 40, 80};
    QTest::newRow("only once") << u"abc"_s << 0 << false << QList{0};
    // 10 ms a letter: a blip every 40 ms.
    QTest::newRow("fast letters") << u"}}abcdefgh"_s << 2 << false << QList{0, 40};
    QTest::newRow("all at once") << u"}}}abc"_s << 1 << false << QList{0};
}

void MessageTextTest::blipsComeEverySoManyLetters()
{
    QFETCH(const QString, message);
    QFETCH(const int, lettersPerBlip);
    QFETCH(const bool, onSpaces);
    QFETCH(const QList<int>, times);
    QCOMPARE(blipTimes(read(message, {.lettersPerBlip = lettersPerBlip, .hasBlipsOnSpaces = onSpaces})), times);
}

void MessageTextTest::effectsHaveTheirMoment()
{
    const MessageText text = read(u"ab\\sc\\f"_s);
    QCOMPARE(text.effects.size(), 2);
    QCOMPARE(text.effects.at(0).effect, TextEffect::Shake);
    QCOMPARE(text.effects.at(0).time.count(), 80);
    QCOMPARE(text.effects.at(1).effect, TextEffect::Flash);
    QCOMPARE(text.effects.at(1).time.count(), 120);
}

void MessageTextTest::thoughtsAreNotSpoken()
{
    const MessageText text = read(u"a(b)c"_s);
    QList<bool> spoken;
    for (const Letter &letter : text.letters) {
        spoken.append(letter.isSpoken);
    }
    QCOMPARE(spoken, (QList{true, false, false, false, true}));
}

void MessageTextTest::combinedCharactersAppearAtOnce()
{
    // A family of three, and an e with an accent of its own.
    const MessageText text = read(u"\U0001F468\u200D\U0001F469\u200D\U0001F467e\u0301"_s);
    QCOMPARE(text.letters.size(), 2);
    QCOMPARE(text.letters.constLast().end, text.text.size());
}

void MessageTextTest::anyTextIsRead()
{
    constexpr int rounds = 5000;
    constexpr int longest = 40;
    const QString characters = u"ab .\\\\\\\\{}~~>><`|()[]nsfpcri#0189\u00ba\u2116\u221a\u0301\u200d\xd83d\xde00"_s;
    QRandomGenerator random(3);
    for (int round = 0; round < rounds; ++round) {
        QString message;
        for (int i = random.bounded(longest); i > 0; --i) {
            message += characters.at(random.bounded(static_cast<int>(characters.size())));
        }
        const MessageText text = read(message, {.lettersPerBlip = random.bounded(4)});
        qsizetype styled = 0;
        for (const StyledPart &part : text.styles) {
            QVERIFY(part.length > 0);
            styled += part.length;
        }
        QCOMPARE(styled, text.text.size());
        Letter last;
        for (const Letter &letter : text.letters) {
            QVERIFY(letter.end > last.end && letter.time >= last.time);
            last = letter;
        }
        QCOMPARE(last.end, text.text.size());
        QVERIFY(text.length >= last.time);
        QVERIFY(text.blips.size() <= text.letters.size());
    }
}

void MessageTextTest::writtenTextKeepsItsColors_data()
{
    QTest::addColumn<QString>("message");
    QTest::addColumn<QString>("expected");
    QTest::newRow("nothing") << QString() << QString();
    QTest::newRow("plain") << u"Hello"_s << u"<0>Hello"_s;
    QTest::newRow("the characters around it") << u"a ~b~ c"_s << u"<0>a <2>~b~<0> c"_s;
    QTest::newRow("one in another") << u"(a `b` c)"_s << u"<4>(a <1>`b`<4> c)"_s;
    QTest::newRow("open") << u"a |b"_s << u"<0>a <3>|b"_s;
    QTest::newRow("alignment and speed") << u"~~{a}\\s"_s << u"<0>~~{a}\\s"_s;
    QTest::newRow("from there on") << u"a\\c2b"_s << u"<0>a<2>\\c2b"_s;
}

void MessageTextTest::writtenTextKeepsItsColors()
{
    QFETCH(QString, message);
    QString result;
    qsizetype start = 0;
    std::optional<LetterColor> last;
    for (const WrittenPiece &part : read(message).written) {
        if (std::exchange(last, part.color) != part.color) {
            result += u'<' + QString::number(static_cast<int>(std::get<TextColor>(part.color))) + u'>';
        }
        result += message.sliced(start, part.length);
        start += part.length;
    }
    QCOMPARE(start, message.size());
    QTEST(result, "expected");
}

void MessageTextTest::colorsCanBeWritten()
{
    for (int number = 1; number <= static_cast<int>(TextColor::grey); ++number) {
        const auto color = static_cast<TextColor>(number);
        const auto marks = colorMarksOf(color);
        QVERIFY(marks.has_value());
        const QList<StyledPart> styles = read(marks->start + u"word"_s + marks->end).styles;
        QCOMPARE(styles.size(), 1);
        QCOMPARE(styles.constFirst().style.color, LetterColor(color));
    }
    QVERIFY(!colorMarksOf(TextColor::white));
}

QTEST_GUILESS_MAIN(MessageTextTest)

#include "tst_messagetext.moc"
