// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <cstdint>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

namespace {

const QString allFeatures = u"cccc_ic_support#deskmod#flipping#looping_sfx#additive#effects#custom_blips"_s;

// The places of these in the message to the server.
enum Field : std::uint8_t {
    Flash = 13,
    Shake = 20,
    ShakeFrames = 21,
    FlashFrames,
    SoundFrames,
    Effect = 25,
    Slide = 27
};

} // namespace

// Flash, shake, slide and the effects that go with the next message.
class EffectPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theNextMessageDoesIt();
    void effectsComeFromTheServerAndTheCharacter();
    void framesAreSentWithTheMessage();
    void aServerThatKnowsNoneOfIt();

private:
    void play(const QByteArray &character = {});
    // What the server gets when the player presses Enter.
    [[nodiscard]] QStringList said();
};

void EffectPartTest::play(const QByteArray &character)
{
    m_web->serve(u"/base/characters/phoenix/char.ini"_s,
                 "[Options]\nshowname=Nick\neffects=fire\n[Emotions]\nnumber=1\n1=Normal#point#normal#0#1\n"
                     + character);
    m_web->serve(u"/base/themes/default/effects/effects.ini"_s, "realization=sfx-realization\nhearts=sfx-squee\n");
    m_web->serve(u"/base/misc/fire/effects.ini"_s,
                 "[version]\nmajor=2\n[1]\nname=flames\nsound=sfx-fire\nsticky=true\n");
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_screen->ensurePolished();
}

QStringList EffectPartTest::said()
{
    const qsizetype before = m_received->size();
    // Longer than the pause in which a second Enter is the same one.
    QTest::qWait(350);
    Q_EMIT m_screen->actionRequested(written(u"say"_s));
    return QTest::qWaitFor([this, before] { return m_received->size() > before; }) ? lastSaid() : QStringList();
}

void EffectPartTest::theNextMessageDoesIt()
{
    enter(allFeatures);
    play();
    click(u"effects-list"_s);
    click(u"effects-flash"_s);
    click(u"effects-shake"_s);
    click(u"effects-slide"_s);
    QCOMPARE(text(u"effects.any"_s), u"true"_s);
    const QStringList message = said();
    QCOMPARE(message.value(Field::Flash), u"1"_s);
    QCOMPARE(message.value(Field::Shake), u"1"_s);
    QCOMPARE(message.value(Field::Slide), u"1"_s);
    // Somebody has to hear of it before it is over.
    QCOMPARE(text(u"effects.any"_s), u"true"_s);
    send(u"MS#1#-#Phoenix#normal#No#wit#1#0#0#0#0#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"effects.any"_s), QString());
    QCOMPARE(said().value(Field::Shake), u"0"_s);
}

void EffectPartTest::effectsComeFromTheServerAndTheCharacter()
{
    enter(allFeatures);
    play();
    QTRY_COMPARE(m_courtroom->effects(), (QStringList{u"realization"_s, u"hearts"_s, u"flames"_s}));
    m_screen->ensurePolished();
    click(u"effects-list"_s);
    click(u"effect-3"_s);
    QCOMPARE(text(u"effects.open"_s), QString());
    QCOMPARE(said().value(Field::Effect), u"flames|fire|sfx-fire"_s);
    // Its file says that it stays.
    send(u"MS#1#-#Phoenix#normal#No#wit#1#0#0#0#0#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"chat.name"_s), u"Nick"_s);
    QCOMPARE(text(u"effects.chosen"_s), u"flames"_s);
    // The same one again takes it back; a flash is an effect too.
    click(u"effects-list"_s);
    click(u"effect-3"_s);
    QCOMPARE(text(u"effects.chosen"_s), QString());
    // From none to the last and on to the first.
    for (const QString &expected : {u"flames"_s, u"hearts"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"effects.previous"_s));
        QCOMPARE(text(u"effects.chosen"_s), expected);
    }
    for (const QString &expected : {u"flames"_s, QString(), u"realization"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"effects.next"_s));
        QCOMPARE(text(u"effects.chosen"_s), expected);
    }
    Q_EMIT m_screen->actionRequested(written(u"effects.previous"_s));
    Q_EMIT m_screen->valueEdited(u"effects.flash"_s, typed(u"true"_s));
    QCOMPARE(said().value(Field::Effect), u"realization|fire|sfx-realization"_s);
}

void EffectPartTest::framesAreSentWithTheMessage()
{
    enter(allFeatures);
    play("[point_FrameSFX]\n3=sfx-stab\n");
    QCOMPARE(said().value(Field::SoundFrames), u"point|3=sfx-stab^(b)normal^(a)normal^"_s);
    m_settings->frameEffects.set(false);
    QCOMPARE(said().value(Field::SoundFrames), u"point^(b)normal^(a)normal^"_s);
}

void EffectPartTest::aServerThatKnowsNoneOfIt()
{
    enter();
    play();
    QVERIFY(m_courtroom->effects().isEmpty());
    QCOMPARE(text(u"effects.can.shake"_s), QString());
    QCOMPARE(text(u"effects.can.slide"_s), QString());
    click(u"effects-list"_s);
    QVERIFY(m_screen->item(u"effects-shake"_s) == nullptr);
    click(u"effects-flash"_s);
    QCOMPARE(said().value(Field::Flash), u"1"_s);
}

QTEST_MAIN(EffectPartTest)

#include "tst_effectpart.moc"
