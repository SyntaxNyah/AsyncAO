// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <cstdint>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

namespace {

const QString allFeatures = u"cccc_ic_support#deskmod#flipping#looping_sfx#additive#effects#custom_blips#prezoom"_s;
const QString noSound = u"1"_s;

// The places of these in the message to the server.
enum Field : std::uint8_t { Preanimation = 1, Sound = 6, EmoteModifier = 7, SoundDelay = 9, Effect = 25 };

} // namespace

// The sound that the player gives their messages instead of the emote's.
class MessageSoundPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init();
    void cleanup() { leave(); }

    void theCharacterAndTheServerOfferSounds();
    void anotherNameOfTheListIsKnown();
    void theChosenSoundGoesWithTheMessage();
    void withoutPreanimationItIsHeardOnlyIfWanted();
    void anySoundCanBeNamed();
    void itStaysUnlessThePlayerWantsItOnce();
    void anotherCharacterBringsItsOwnSounds();

private:
    // What the server gets when the player presses Enter.
    [[nodiscard]] QStringList said();
    // The player's message comes back from the server.
    void hear();
    [[nodiscard]] QStringList titles() const;
};

void MessageSoundPartTest::init()
{
    enter(allFeatures);
    m_web->serve(u"/base/characters/phoenix/soundlist.ini"_s, "sfx-desk=Desk slam\n");
    m_web->serve(u"/base/characters/maya/sounds.ini"_s, "sfx-magatama\n");
    m_web->serve(u"/base/soundlist.ini"_s, "sfx-stab=Stab\nsfx-ding=Ding\n");
    m_web->serve(u"/base/themes/default/effects/effects.ini"_s, "hearts=sfx-squee\n");
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    QTRY_COMPARE(m_courtroom->messageSound().list().size(), 3);
}

QStringList MessageSoundPartTest::said()
{
    const qsizetype before = m_received->size();
    // Longer than the pause in which a second Enter is the same one.
    QTest::qWait(350);
    Q_EMIT m_screen->actionRequested(written(u"say"_s));
    return QTest::qWaitFor([this, before] { return m_received->size() > before; }) ? lastSaid() : QStringList();
}

void MessageSoundPartTest::hear()
{
    const QSignalSpy heard(m_room.get(), &ao::app::Room::chatMessageReceived);
    send(u"MS#1#-#Phoenix#normal#No#wit#1#0#0#0#0#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(heard.size(), 1);
}

QStringList MessageSoundPartTest::titles() const
{
    QStringList titles;
    for (const auto &sound : m_page->model().lists.value(u"sounds.list"_s)) {
        titles.append(sound.value(u"title"_s));
    }
    return titles;
}

void MessageSoundPartTest::theCharacterAndTheServerOfferSounds()
{
    QCOMPARE(titles(), QStringList());
    click(u"sounds-list"_s);
    QCOMPARE(titles(), (QStringList{u"Desk slam"_s, u"Stab"_s, u"Ding"_s}));
    Q_EMIT m_screen->valueEdited(u"sounds.search"_s, typed(u"STAB"_s));
    QCOMPARE(titles(), QStringList{u"Stab"_s});
    click(u"sound-1"_s);
    QCOMPARE(text(u"sounds.chosen"_s), u"Stab"_s);
    QCOMPARE(text(u"sounds.open"_s), QString());
    // The menu begins with the emote's own and with silence.
    for (const QString &expected : {u"Ding"_s, QString(), QString(), u"Desk slam"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"sounds.next"_s));
        QCOMPARE(text(u"sounds.chosen"_s), expected);
    }
    Q_EMIT m_screen->actionRequested(written(u"sounds.previous"_s));
    QVERIFY(!text(u"sounds.silenced"_s).isEmpty());
    Q_EMIT m_screen->actionRequested(written(u"sounds.previous"_s));
    QVERIFY(!text(u"sounds.usual"_s).isEmpty());
}

void MessageSoundPartTest::anotherNameOfTheListIsKnown()
{
    m_room->wear(u"Maya"_s);
    QTRY_COMPARE(m_courtroom->messageSound().list().value(0).sound, u"sfx-magatama"_s);
}

void MessageSoundPartTest::theChosenSoundGoesWithTheMessage()
{
    m_courtroom->chooseEmote(1);
    QCOMPARE(said().value(Field::Sound), u"sfx-objection"_s);

    m_courtroom->messageSound().choose(u"sfx-desk"_s);
    const QStringList message = said();
    QCOMPARE(message.value(Field::Sound), u"sfx-desk"_s);
    QCOMPARE(message.value(Field::Preanimation), u"pointing"_s);
    QCOMPARE(message.value(Field::SoundDelay), u"3"_s);

    click(u"sounds-list"_s);
    click(u"sounds-silent"_s);
    QCOMPARE(text(u"sounds.silenced"_s), u"true"_s);
    QCOMPARE(said().value(Field::Sound), noSound);

    click(u"sounds-list"_s);
    click(u"sounds-usual"_s);
    QCOMPARE(text(u"sounds.changed"_s), QString());
    QCOMPARE(text(u"sounds.usual"_s), u"true"_s);
    QCOMPARE(said().value(Field::Sound), u"sfx-objection"_s);
}

void MessageSoundPartTest::withoutPreanimationItIsHeardOnlyIfWanted()
{
    m_courtroom->messageSound().choose(u"sfx-desk"_s);
    QStringList message = said();
    QCOMPARE(message.value(Field::Sound), u"sfx-desk"_s);
    QCOMPARE(message.value(Field::EmoteModifier), u"0"_s);

    click(u"sounds-list"_s);
    click(u"sounds-always"_s);
    QVERIFY(m_settings->soundWithoutPreanimation());
    message = said();
    QCOMPARE(message.value(Field::Sound), u"sfx-desk"_s);
    QCOMPARE(message.value(Field::EmoteModifier), u"1"_s);
    QCOMPARE(message.value(Field::Preanimation), QString());
    QCOMPARE(message.value(Field::SoundDelay), u"0"_s);

    // Silence needs nothing to play it.
    m_courtroom->messageSound().choose(QString());
    QCOMPARE(said().value(Field::EmoteModifier), u"0"_s);
}

void MessageSoundPartTest::anySoundCanBeNamed()
{
    QTRY_VERIFY(m_courtroom->effects().contains(u"hearts"_s));
    m_courtroom->setSceneExtras({.effect = u"hearts"_s});
    QCOMPARE(said().value(Field::Effect), u"hearts||sfx-squee"_s);

    click(u"sounds-list"_s);
    Q_EMIT m_screen->valueEdited(u"sounds.search"_s, typed(u" my/own "_s));
    Q_EMIT m_screen->actionRequested(written(u"sounds.pick-text"_s));

    QCOMPARE(text(u"sounds.chosen"_s), u"my/own"_s);
    const QStringList message = said();
    QCOMPARE(message.value(Field::Sound), u"my/own"_s);
    // Not both at once.
    QCOMPARE(message.value(Field::Effect), u"hearts||0"_s);
}

void MessageSoundPartTest::itStaysUnlessThePlayerWantsItOnce()
{
    m_courtroom->messageSound().choose(u"sfx-desk"_s);
    m_courtroom->setPlaysPreanimation(true);
    hear();
    QCOMPARE(text(u"sounds.chosen"_s), u"Desk slam"_s);

    m_settings->keepsSound.set(false);
    // This message could not play it.
    hear();
    QCOMPARE(text(u"sounds.chosen"_s), u"Desk slam"_s);
    m_courtroom->setPlaysPreanimation(true);
    hear();
    QCOMPARE(text(u"sounds.changed"_s), QString());
}

void MessageSoundPartTest::anotherCharacterBringsItsOwnSounds()
{
    m_courtroom->messageSound().choose(u"sfx-desk"_s);
    m_room->wear(u"Maya"_s);
    QCOMPARE(text(u"sounds.changed"_s), QString());
    QTRY_COMPARE(m_courtroom->messageSound().list().size(), 3);
}

QTEST_MAIN(MessageSoundPartTest)

#include "tst_messagesoundpart.moc"
