// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "look/look.h"
#include "look/texteffects.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::look;

class LookTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void looksAreReadAndWritten_data();
    void looksAreReadAndWritten();
    void whatIsNotKnownIsLeftOut_data();
    void whatIsNotKnownIsLeftOut();
    void optionsAreSetOneByOne();
    void effectsCountWholeCharacters();
    void badEffectsAreLeftOut();
    void rangesFollowEdits_data();
    void rangesFollowEdits();
};

void LookTest::looksAreReadAndWritten_data()
{
    QTest::addColumn<QString>("text");
    QTest::newRow("usual") << QString();
    QTest::newRow("painted") << u"tint=ff8800;filter=grayscale;split=40.0000ff"_s;
    QTest::newRow("numbers") << u"opacity=80;brightness=150;scale=60;rotate=359"_s;
    QTest::newRow("switches") << u"rainbow;mirror;glow;wobble;spin;shadow"_s;
    QTest::newRow("colored outline") << u"outline=00ff00"_s;
    QTest::newRow("motion") << u"motion=pendulum"_s;
    QTest::newRow("path") << u"path=4888c800ff"_s;
    QTest::newRow("glitch") << u"glitch=classic"_s;
    QTest::newRow("colored glitch") << u"glitch=heavy.ff0000.0000ff"_s;
}

void LookTest::looksAreReadAndWritten()
{
    QFETCH(const QString, text);
    const Look look = readLook(text);
    QCOMPARE(writeLook(look), text);
    QCOMPARE(look.isUsual(), text.isEmpty());
}

void LookTest::whatIsNotKnownIsLeftOut_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QString>("known");
    QTest::newRow("options") << u"hologram;spin;size=3"_s << u"spin"_s;
    QTest::newRow("empty ones") << u";;=;tint;tint=;spin;"_s << u"spin"_s;
    QTest::newRow("colors") << u"tint=red;split=40.12345g;outline=nonsense"_s << u"outline=ffffff"_s;
    QTest::newRow("numbers out of range")
        << u"opacity=0;brightness=999;scale=-5;rotate=999999999999"_s << u"opacity=25;brightness=200;scale=50"_s;
    QTest::newRow("names") << u"filter=;motion=fly;glitch=new"_s << u"glitch=classic"_s;
    QTest::newRow("paths") << u"path=48"_s << QString();
    QTest::newRow("half a point") << u"path=48888"_s << QString();
    QTest::newRow("no point") << u"path=488g"_s << QString();
    QTest::newRow("too many points") << u"path="_s + QString(34, u'8') << QString();
}

void LookTest::whatIsNotKnownIsLeftOut()
{
    QFETCH(const QString, text);
    QFETCH(const QString, known);
    QCOMPARE(writeLook(readLook(text)), known);
}

void LookTest::optionsAreSetOneByOne()
{
    Look look = readLook(u"tint=ff8800;glow;scale=60"_s);
    QCOMPARE(optionOf(look, u"tint"_s), u"ff8800"_s);
    QCOMPARE(optionOf(look, u"glow"_s), u"true"_s);
    QCOMPARE(optionOf(look, u"spin"_s), QString());
    QCOMPARE(optionOf(look, u"opacity"_s), u"100"_s);
    look = withOption(look, u"glow"_s, u"false"_s);
    look = withOption(look, u"spin"_s, u"true"_s);
    look = withOption(look, u"scale"_s, u"70"_s);
    look = withOption(look, u"tint"_s, {});
    QCOMPARE(writeLook(look), u"spin;scale=70"_s);
}

void LookTest::effectsCountWholeCharacters()
{
    const QString message = u"  a\U0001F600bc"_s;
    const QList<EffectRange> ranges = readTextEffects(u"1.2.wave;3.99.blink"_s, message);
    QCOMPARE(ranges,
             (QList<EffectRange>{{.start = 3, .length = 3, .effect = LetterEffect::Wave},
                                 {.start = 6, .length = 1, .effect = LetterEffect::Blink}}));
    QCOMPARE(writeTextEffects(ranges, message), u"1.2.wave;3.1.blink"_s);
    // The spaces at the start do not count.
    QCOMPARE(writeTextEffects({{.start = 0, .length = message.size(), .effect = LetterEffect::Shake}}, message),
             u"0.4.shake"_s);
}

void LookTest::badEffectsAreLeftOut()
{
    QVERIFY(readTextEffects(u"0.1;x.1.shake;0.0.shake;-1.2.shake;9.1.shake;0.1.dance;;0.1."_s, u"abc"_s).isEmpty());
    QVERIFY(readTextEffects(u"0.1.shake"_s, u"   "_s).isEmpty());
    QStringList many;
    for (int i = 0; i < 20; ++i) {
        many.append(u"0.1.shake"_s);
    }
    QCOMPARE(readTextEffects(many.join(u';'), u"abc"_s).size(), 8);
}

void LookTest::rangesFollowEdits_data()
{
    // The range is on "big" of "a big cat".
    QTest::addColumn<QString>("after");
    QTest::addColumn<QString>("inside");
    QTest::newRow("nothing") << u"a big cat"_s << u"big"_s;
    QTest::newRow("before") << u"it is a big cat"_s << u"big"_s;
    QTest::newRow("after") << u"a big cat!"_s << u"big"_s;
    QTest::newRow("right before") << u"a xbig cat"_s << u"big"_s;
    QTest::newRow("right after") << u"a bigx cat"_s << u"big"_s;
    QTest::newRow("inside") << u"a biiig cat"_s << u"biiig"_s;
    QTest::newRow("its end") << u"a bi cat"_s << u"bi"_s;
    QTest::newRow("over its end") << u"a bicat"_s << u"bi"_s;
    QTest::newRow("over its start") << u"g cat"_s << u"g"_s;
    QTest::newRow("all of it") << u"a cat"_s << QString();
    QTest::newRow("everything") << QString() << QString();
}

void LookTest::rangesFollowEdits()
{
    QFETCH(const QString, after);
    QFETCH(const QString, inside);
    const QList<EffectRange> ranges
        = afterEdit({{.start = 2, .length = 3, .effect = LetterEffect::Wave}}, u"a big cat"_s, after);
    QCOMPARE(ranges.isEmpty() ? QString() : after.sliced(ranges.constFirst().start, ranges.constFirst().length),
             inside);
}

QTEST_GUILESS_MAIN(LookTest)

#include "tst_look.moc"
