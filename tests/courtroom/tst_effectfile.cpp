// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/characterfile.h"
#include "courtroom/effectfile.h"
#include "courtroom/frameevents.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using std::chrono::milliseconds;
using Place = EffectLook::Layer;
using Kind = FrameEvent::Kind;

// The effects a message can bring: effects.ini, and what happens on single frames.
class EffectFileTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void numberedEffects();
    void effectsOfOldFiles();
    void theFirstFileDecides();
    void framesOfPictures();
    void badFramesAreLeftOut();
    void theCharacterSaysWhatFramesDo();
};

void EffectFileTest::numberedEffects()
{
    const EffectFile file("[version]\nmajor=2\n[10]\nname=rain\nloop=true\nlayer=behind\n"
                          "[2]\nname=Hearts\nsound=sfx-hearts\ncull=true\nlayer=character\nstretch=true\n"
                          "respect_flip=true\nrespect_offset=true\nmax_duration=40\nscaling=pixel\n[x]\nname=hidden\n");
    QCOMPARE(file.names(), (QStringList{u"Hearts"_s, u"rain"_s}));
    QCOMPARE(file.property(u"hearts"_s, u"sound"_s), u"sfx-hearts"_s);

    const EffectLook hearts = effectLook({file}, u"hearts"_s);
    QCOMPARE(hearts.layer, Place::BehindDesk);
    QCOMPARE(hearts.scaling, PictureScaling::Pixels);
    QVERIFY(hearts.isStretched && hearts.goesAway && hearts.isMirroredWithSpeaker && hearts.isMovedWithSpeaker);
    QVERIFY(!hearts.loops);
    QCOMPARE(hearts.longestFrame, milliseconds(40));

    const EffectLook rain = effectLook({file}, u"rain"_s);
    QCOMPARE(rain.layer, Place::BehindSpeaker);
    QVERIFY(rain.loops && !rain.goesAway && !rain.isStretched);
    QCOMPARE(effectLook({file}, u"unknown"_s).layer, Place::OverChatbox);
}

void EffectFileTest::effectsOfOldFiles()
{
    const EffectFile file("realization=sfx-realization\nhearts=sfx-squee\nhearts_scaling=smooth\n"
                          "hearts_under_chatbox=true\nrealization_alt=sfx-other\n");
    QCOMPARE(file.names(), (QStringList{u"realization"_s, u"hearts"_s, u"realization_alt"_s}));
    QCOMPARE(file.property(u"hearts"_s, u"sound"_s), u"sfx-squee"_s);
    const EffectLook flash = effectLook({file}, u"realization"_s);
    QCOMPARE(flash.layer, Place::OverChatbox);
    QVERIFY(flash.isStretched && flash.goesAway);
    const EffectLook hearts = effectLook({file}, u"hearts"_s);
    QCOMPARE(hearts.layer, Place::BehindDesk);
    QCOMPARE(hearts.scaling, PictureScaling::Smooth);
}

void EffectFileTest::theFirstFileDecides()
{
    const EffectFile theme("[version]\nmajor=2\n[1]\nname=hearts\nlayer=over\n");
    const EffectFile character("[version]\nmajor=2\n[1]\nname=hearts\nlayer=behind\nsound=sfx-own\n");
    QCOMPARE(effectLook({theme, character}, u"hearts"_s).layer, Place::OverStage);
    QCOMPARE(effectProperty({theme, character}, u"hearts"_s, u"sound"_s), u"sfx-own"_s);
}

void EffectFileTest::framesOfPictures()
{
    const QList<FrameEvent> events = readFrameEffects({.shake = u"point|3=1^(b)normal^(a)normal|0=1^"_s,
                                                       .realization = u"point|4=1^(b)normal^(a)normal^"_s,
                                                       .sound = u"point|3=sfx-stab|9=sfx-slam^(b)normal^"_s});
    QCOMPARE(events,
             (QList<FrameEvent>{{.picture = u"point"_s, .frame = 3, .kind = Kind::Shake, .sound = {}},
                                {.picture = u"(a)normal"_s, .frame = 0, .kind = Kind::Shake, .sound = {}},
                                {.picture = u"point"_s, .frame = 4, .kind = Kind::Flash, .sound = {}},
                                {.picture = u"point"_s, .frame = 3, .kind = Kind::Sound, .sound = u"sfx-stab"_s},
                                {.picture = u"point"_s, .frame = 9, .kind = Kind::Sound, .sound = u"sfx-slam"_s}}));
}

void EffectFileTest::badFramesAreLeftOut()
{
    QVERIFY(readFrameEffects({}).isEmpty());
    QVERIFY(readFrameEffects({.shake = u"^^|||^a|b|=|=1|-1=1|x=1"_s, .realization = {}, .sound = {}}).isEmpty());
    QCOMPARE(
        readFrameEffects({.shake = u"a"_s + QString(u"|1=1"_s).repeated(5000), .realization = {}, .sound = {}}).size(),
        256);
}

void EffectFileTest::theCharacterSaysWhatFramesDo()
{
    const CharacterFile file("[Emotions]\nnumber=1\n1=Normal#point#normal#0#\n"
                             "[point_FrameSFX]\n3=sfx-stab\n9=sfx-slam\n[(b)normal_FrameScreenshake]\n1=1\n");
    const Emote emote = file.emotes().constFirst();
    const FrameEffects effects = file.frameEffects(emote, true);
    QCOMPARE(effects.shake, u"point^(b)normal|1=1^(a)normal^"_s);
    QCOMPARE(effects.realization, u"point^(b)normal^(a)normal^"_s);
    QCOMPARE(effects.sound, u"point|3=sfx-stab|9=sfx-slam^(b)normal^(a)normal^"_s);
    QCOMPARE(file.frameEffects(emote, false).sound, u"point^(b)normal^(a)normal^"_s);
}

QTEST_GUILESS_MAIN(EffectFileTest)

#include "tst_effectfile.moc"
