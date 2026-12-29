// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Screen;

namespace {

const QString allFeatures = u"cccc_ic_support#deskmod#flipping#customobjections"_s;

} // namespace

class ShoutPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void aShoutIsSentWithTheMessage();
    void onlyOneIsChosen();
    void theCharacterBringsItsCustomShouts();
    void theListClosesWithoutAChoice();
    void aChosenShoutThatIsNotThereIsDropped();
    void aServerWithoutCustomShouts();
    void whoWatchesCannotShout();
    void anEmptyThemeWorks();
    void hostileNamesDoNoHarm();

private:
    // Enters with these lines in the [Shouts] of the first character.
    void play(const QByteArray &shouts, const QString &features = allFeatures);
    [[nodiscard]] bool isOn(const QString &shout) const { return !text(u"shouts."_s + shout).isEmpty(); }
    [[nodiscard]] QStringList listed() const;
    // The shout field of the message that Enter sends.
    [[nodiscard]] QString sentShout();
    void pick(int option);
};

void ShoutPartTest::play(const QByteArray &shouts, const QString &features)
{
    enter(features);
    m_web->serve(u"/base/characters/phoenix/char.ini"_s,
                 "[Options]\nshowname=Nick\n[Emotions]\nnumber=1\n1=Normal#-#normal#0#1\n[Shouts]\n" + shouts);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_screen->ensurePolished();
}

QStringList ShoutPartTest::listed() const
{
    QStringList names;
    for (const ao::ui::Model::Entry &shout : m_page->model().lists.value(u"shouts.list"_s)) {
        names.append(shout.value(u"name"_s));
    }
    return names;
}

QString ShoutPartTest::sentShout()
{
    const qsizetype before = m_received->size();
    // Longer than the pause in which a second Enter is the same one.
    QTest::qWait(350);
    Q_EMIT m_screen->actionRequested(written(u"say"_s));
    if (!QTest::qWaitFor([this, before] { return m_received->size() > before; })) {
        return {};
    }
    return lastSaid().value(10);
}

void ShoutPartTest::pick(int option)
{
    click(u"shout-more"_s);
    click(u"shout-pick-%1"_s.arg(option));
    m_screen->ensurePolished();
}

void ShoutPartTest::aShoutIsSentWithTheMessage()
{
    play({});
    click(u"shout-objection"_s);
    QVERIFY(isOn(u"objection"_s));
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    for (const char letter : QByteArray("No")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(lastSaid().first(11).join(u'|'), u"1|-|Phoenix|normal|No|wit|1|0|0|1|2"_s);

    // It stays with the text until everyone has it, and somebody else's message changes nothing.
    send(u"MS#1#-#Maya#happy#Hi#def#1#0#1#0#0#0#0#0#0#Maya#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"chat.name"_s), u"Maya"_s);
    QVERIFY(isOn(u"objection"_s));
    send(u"MS#1#-#Phoenix#normal#No#wit#1#0#0#0#2#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_VERIFY(!isOn(u"objection"_s));
    QCOMPARE(text(u"say"_s), QString());
    QCOMPARE(sentShout(), u"0"_s);
}

void ShoutPartTest::onlyOneIsChosen()
{
    play("custom_name=Gotcha\n");
    const QStringList all{u"holdit"_s, u"objection"_s, u"takethat"_s, u"custom"_s};
    for (const QString &shout : all) {
        click(u"shout-"_s + shout);
        for (const QString &other : all) {
            QCOMPARE(isOn(other), other == shout);
        }
    }
    click(u"shout-custom"_s);
    QVERIFY(!isOn(u"custom"_s));
    click(u"shout-holdit"_s);
    QCOMPARE(sentShout(), u"1"_s);
    click(u"shout-takethat"_s);
    QCOMPARE(sentShout(), u"3"_s);
    click(u"shout-takethat"_s);
    QCOMPARE(sentShout(), u"0"_s);
    // Only one custom shout, so no list.
    QVERIFY(m_screen->item(u"shout-more"_s) == nullptr);
    click(u"shout-custom"_s);
    QCOMPARE(sentShout(), u"4"_s);
}

void ShoutPartTest::theCharacterBringsItsCustomShouts()
{
    play("custom_message=hm\nwait_name=Wait up\nBang_name=\nholdit_name=Halt\n");
    QCOMPARE(listed(), (QStringList{QString(), u"Bang"_s, u"Wait up"_s}));
    QCOMPARE(text(u"shouts.name"_s), QString());
    pick(3);
    QVERIFY(isOn(u"custom"_s));
    QCOMPARE(text(u"shouts.name"_s), u"Wait up"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    QCOMPARE(sentShout(), u"4&wait"_s);

    // The button keeps the one that was chosen last.
    send(u"MS#1#-#Phoenix#normal##wit#1#0#0#0#4&wait#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_VERIFY(!isOn(u"custom"_s));
    click(u"shout-custom"_s);
    QCOMPARE(sentShout(), u"4&wait"_s);
    pick(2);
    QCOMPARE(sentShout(), u"4&Bang"_s);
}

void ShoutPartTest::theListClosesWithoutAChoice()
{
    play("custom_name=Gotcha\nwait_name=Wait\n");
    for (const QString &closer : {u"shout-more"_s, u"shout-cover"_s, u"shout-holdit"_s}) {
        click(u"shout-more"_s);
        m_screen->ensurePolished();
        QVERIFY(m_screen->item(u"shout-pick-2"_s) != nullptr);
        // The cover is under the list and the buttons, so its corner is what can be clicked of it.
        if (closer == u"shout-cover") {
            QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, QPoint(20, 200));
        } else {
            click(closer);
        }
        m_screen->ensurePolished();
        QVERIFY(m_screen->item(u"shout-pick-2"_s) == nullptr);
    }
    QVERIFY(!isOn(u"custom"_s));
}

void ShoutPartTest::aChosenShoutThatIsNotThereIsDropped()
{
    play("wait_name=Wait\n");
    m_web->serve(u"/base/characters/maya/char.ini"_s,
                 "[Emotions]\nnumber=1\n1=Happy#-#happy#0#1\n[Shouts]\ncustom_name=Hey\n");
    click(u"shout-custom"_s);
    m_room->wear(u"Maya"_s);
    QTRY_COMPARE(text(u"shouts.name"_s), u"Hey"_s);
    QVERIFY(!isOn(u"custom"_s));
    QCOMPARE(sentShout(), u"0"_s);

    // A usual shout stays.
    click(u"shout-holdit"_s);
    m_room->takeOff();
    QTRY_COMPARE(text(u"shouts.name"_s), u"Wait"_s);
    QVERIFY(isOn(u"holdit"_s));
}

void ShoutPartTest::aServerWithoutCustomShouts()
{
    play("custom_name=Gotcha\nwait_name=Wait\n", u"cccc_ic_support"_s);
    QVERIFY(m_screen->item(u"shout-custom"_s) == nullptr);
    QVERIFY(m_screen->item(u"shout-more"_s) == nullptr);
    Q_EMIT m_screen->actionRequested(written(u"shouts.choose(custom)"_s));
    QVERIFY(!isOn(u"custom"_s));
    click(u"shout-objection"_s);
    QCOMPARE(sentShout(), u"2"_s);
}

void ShoutPartTest::whoWatchesCannotShout()
{
    enter(allFeatures);
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(m_room->hasEntered());
    click(u"shout-objection"_s);
    QVERIFY(!isOn(u"objection"_s));
    Q_EMIT m_screen->actionRequested(written(u"shouts.choose(holdit)"_s));
    QVERIFY(!isOn(u"holdit"_s));

    // Nothing stays chosen when the character is given up.
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    click(u"shout-objection"_s);
    QVERIFY(isOn(u"objection"_s));
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(!isOn(u"objection"_s));
}

void ShoutPartTest::anEmptyThemeWorks()
{
    play("custom_name=Gotcha\nwait_name=Wait\n");
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    Q_EMIT m_screen->actionRequested(written(u"shouts.choose(custom)"_s));
    m_screen->ensurePolished();
    QCOMPARE(sentShout(), u"4"_s);
}

void ShoutPartTest::hostileNamesDoNoHarm()
{
    const QByteArray longName(10000, 'w');
    play("custom_name=<img src=x>{say}\n../up_name=Up\na#%&_name=" + longName + "\n");
    QCOMPARE(listed(), (QStringList{u"<img src=x>{say}"_s, QString::fromUtf8(longName)}));
    (void)m_window->grabWindow();
    QVERIFY(m_screen->item(u"say"_s)->width() >= 200);
    for (const QString &name : {u"shouts.choose(nothing)"_s, u"shouts.choose()"_s}) {
        Q_EMIT m_screen->actionRequested(written(name));
    }
    QVERIFY(!isOn(u"custom"_s));
    m_courtroom->chooseCustomShout(-1);
    m_courtroom->chooseCustomShout(2);
    QVERIFY(!isOn(u"custom"_s));
    pick(2);
    // Each sign that would end a part of the packet is written as its name.
    QCOMPARE(sentShout(), u"4&a<num><percent><and>"_s);
}

QTEST_MAIN(ShoutPartTest)

#include "tst_shoutpart.moc"
