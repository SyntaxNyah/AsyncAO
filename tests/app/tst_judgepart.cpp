// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Screen;

class JudgePartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init();
    void cleanup() { leave(); }

    void onlyJudgesHaveTheControls();
    void aBackgroundNamesItsJudges();
    void healthIsShown();
    void aHitIsSeenAndHeard();
    void judgesChangeTheHealth();
    void judgesAnnounce_data();
    void judgesAnnounce();
    void anAnnouncementGoesAgain();
    void theSameAnnouncementComesTwice();
    void aBackgroundBringsItsOwnPictures();
    void aBackgroundCanBringOnlySome();
    void aServerBringsAnnouncementsOfItsOwn();
    void aTestimonyIsRecorded();
    void anEmptyThemeWorks();

private:
    [[nodiscard]] bool hasControls();
    [[nodiscard]] QString lastSent() const { return m_received->constLast().constFirst().toString(); }
};

void JudgePartTest::init()
{
    enter();
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
}

bool JudgePartTest::hasControls()
{
    m_screen->ensurePolished();
    return m_screen->item(u"judge-guilty"_s) != nullptr;
}

void JudgePartTest::onlyJudgesHaveTheControls()
{
    QVERIFY(!hasControls());
    send(u"SP#jud#%"_s);
    QTRY_VERIFY(hasControls());
    // The server has the last word.
    send(u"JD#0#%"_s);
    QTRY_VERIFY(!hasControls());
    send(u"SP#def#%"_s);
    send(u"JD#1#%"_s);
    QTRY_VERIFY(hasControls());
    send(u"JD#-1#%"_s);
    QTRY_VERIFY(!hasControls());
}

void JudgePartTest::aBackgroundNamesItsJudges()
{
    m_web->serve(u"/base/background/arena/design.ini"_s, "judges=def, wit\n");
    send(u"BN#arena#%"_s);
    QTRY_VERIFY(hasControls());
    send(u"SP#jud#%"_s);
    QTRY_VERIFY(!hasControls());
}

void JudgePartTest::healthIsShown()
{
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"health-defense"_s) == nullptr);
    send(u"HP#1#4#%"_s);
    QTRY_COMPARE(text(u"health.defense"_s), u"40"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"health-defense"_s) != nullptr);
    QVERIFY(m_screen->item(u"health-prosecution"_s) == nullptr);
    send(u"HP#2#0#%"_s);
    QTRY_COMPARE(text(u"health.prosecution"_s), u"0"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"health-prosecution"_s) != nullptr);
    // Nothing that a bar cannot show.
    send(u"HP#1#11#%"_s);
    send(u"HP#1#-3#%"_s);
    send(u"HP#2#5#%"_s);
    QTRY_COMPARE(text(u"health.prosecution"_s), u"50"_s);
    QCOMPARE(text(u"health.defense"_s), u"40"_s);
}

void JudgePartTest::aHitIsSeenAndHeard()
{
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    // The first value is no change, and neither is the same again.
    send(u"HP#1#8#%"_s);
    send(u"HP#1#8#%"_s);
    QTRY_COMPARE(text(u"health.defense"_s), u"80"_s);
    m_screen->ensurePolished();
    QVERIFY(heard.isEmpty());
    const auto change = [&](int health, const QString &kind, const QString &amount, const QString &sound) {
        heard.clear();
        send(u"HP#1#%1#%"_s.arg(health));
        QTRY_COMPARE(text(u"health.defense"_s), QString::number(health * 10));
        QCOMPARE(text(u"health.defense."_s + kind), amount);
        m_screen->ensurePolished();
        QCOMPARE(heard.size(), 1);
        QCOMPARE(heard.constFirst().constFirst().toString(), sound);
    };
    change(5, u"lost"_s, u"30"_s, u"sfx-stab"_s);
    change(4, u"lost"_s, u"10"_s, u"sfx-stab"_s);
    change(6, u"gained"_s, u"20"_s, u"sfx-realization"_s);
    QVERIFY(text(u"health.defense.lost"_s).isEmpty() && text(u"health.prosecution.change"_s).isEmpty());
    change(0, u"lost"_s, u"60"_s, u"sfx-stab"_s);
    QVERIFY(!text(u"health.defense.empty"_s).isEmpty());
    heard.clear();
    QTRY_VERIFY(text(u"health.defense.change"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"health-defense"_s) != nullptr);
    QVERIFY(heard.isEmpty());
}

void JudgePartTest::judgesChangeTheHealth()
{
    send(u"JD#1#%"_s);
    send(u"HP#1#9#%"_s);
    QTRY_COMPARE(text(u"health.defense"_s), u"90"_s);
    QVERIFY(hasControls());
    click(u"judge-defense-more"_s);
    QTRY_COMPARE(lastSent(), u"HP#1#10#%"_s);
    // The bar waits for the server.
    QCOMPARE(text(u"health.defense"_s), u"90"_s);
    click(u"judge-defense-less"_s);
    QTRY_COMPARE(lastSent(), u"HP#1#8#%"_s);
    // Unknown is full, so there is nothing to add.
    click(u"judge-prosecution-more"_s);
    click(u"judge-prosecution-less"_s);
    QTRY_COMPARE(lastSent(), u"HP#2#9#%"_s);
    QCOMPARE(m_received->size() - m_received->indexOf(m_received->constLast()), 1);
    Q_EMIT m_screen->actionRequested(written(u"judge.defense(-2147483648)"_s));
    QTRY_COMPARE(lastSent(), u"HP#1#0#%"_s);
}

void JudgePartTest::judgesAnnounce_data()
{
    QTest::addColumn<QString>("name");
    QTest::addColumn<QString>("packet");
    QTest::newRow("testimony") << u"testimony"_s << u"RT#testimony1#%"_s;
    QTest::newRow("examination") << u"examination"_s << u"RT#testimony2#%"_s;
    QTest::newRow("not guilty") << u"notguilty"_s << u"RT#judgeruling#0#%"_s;
    QTest::newRow("guilty") << u"guilty"_s << u"RT#judgeruling#1#%"_s;
}

void JudgePartTest::judgesAnnounce()
{
    QFETCH(const QString, name);
    QFETCH(const QString, packet);
    send(u"JD#1#%"_s);
    QTRY_VERIFY(hasControls());
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    click(u"judge-"_s + name);
    QTRY_COMPARE(lastSent(), packet);
    QVERIFY(text(u"announced"_s).isEmpty());
    send(packet);
    QTRY_VERIFY(!text(u"announced."_s + name).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"announcement"_s) != nullptr);
    QCOMPARE(heard.size(), 1);
}

void JudgePartTest::anAnnouncementGoesAgain()
{
    send(u"RT#judgeruling#1#%"_s);
    QTRY_VERIFY(!text(u"announced"_s).isEmpty());
    QTRY_VERIFY_WITH_TIMEOUT(text(u"announced"_s).isEmpty(), 8000);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"announcement"_s) == nullptr);
}

void JudgePartTest::theSameAnnouncementComesTwice()
{
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    for (int i = 1; i <= 2; ++i) {
        send(u"RT#judgeruling#1#%"_s);
        QTRY_COMPARE(text(u"announced"_s), QString::number(i));
        m_screen->ensurePolished();
        QCOMPARE(heard.size(), i);
    }
    // One of the server's own has a name, and no look in this theme.
    send(u"RT#overruled#0#%"_s);
    QTRY_COMPARE(text(u"announced.other"_s), u"overruled"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"announcement"_s) == nullptr);
}

void JudgePartTest::aBackgroundBringsItsOwnPictures()
{
    m_web->serve(u"/base/background/hall/design.ini"_s, "misc=Old Court\n");
    m_web->serve(u"/base/misc/old court/guilty_bubble.png"_s, ao::app::stubs::picture(Qt::red));
    m_web->serve(u"/base/misc/old court/testimony.png"_s, ao::app::stubs::picture(Qt::green));
    m_web->serve(u"/base/misc/old court/config.ini"_s, "scaling=pixel\n");
    m_web->serve(u"/base/misc/old court/courtroom_sounds.ini"_s, "guilty=gavel\nwitnesstestimony=bell\n");
    send(u"BN#hall#%"_s);
    QTRY_COMPARE(m_courtroom->announcements().scaling(), ao::courtroom::PictureScaling::Pixels);
    // It is there before anybody needs it.
    QTRY_VERIFY(!m_web->asked().filter(u"guilty_bubble.png"_s).isEmpty());

    QSignalSpy heard(m_screen, &Screen::soundWanted);
    send(u"RT#judgeruling#1#%"_s);
    QTRY_VERIFY(!text(u"announced.guilty"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"announcement-picture"_s) != nullptr);
    QCOMPARE(m_screen->item(u"announcement-picture"_s)->size(), m_screen->item(u"viewport"_s)->size());
    QVERIFY(m_screen->item(u"announcement"_s) == nullptr);
    QVERIFY(heard.isEmpty());
    QTRY_VERIFY(!m_web->asked().filter(u"sounds/general/gavel"_s).isEmpty());

    send(u"RT#testimony1#0#%"_s);
    QTRY_VERIFY(!text(u"testimony.picture"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"testimony-picture"_s) != nullptr);
    QVERIFY(m_screen->item(u"testimony"_s) == nullptr);
    send(u"RT#testimony1#1#%"_s);
    QTRY_VERIFY(text(u"testimony.picture"_s).isEmpty());
}

void JudgePartTest::aBackgroundCanBringOnlySome()
{
    m_web->serve(u"/base/background/hall/design.ini"_s, "misc=hall\n");
    send(u"BN#hall#%"_s);
    QTRY_COMPARE(m_courtroom->stage().backgroundFile().folder(), u"hall"_s);
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    send(u"RT#testimony1#0#%"_s);
    QTRY_VERIFY(!text(u"announced.testimony"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"announcement"_s) != nullptr);
    QVERIFY(m_screen->item(u"announcement-picture"_s) == nullptr);
    QCOMPARE(heard.size(), 1);
    QTRY_VERIFY(!m_web->asked().filter(u"misc/hall/testimony"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"testimony"_s) != nullptr);
    // Another background has nothing of this one.
    send(u"BN#court#%"_s);
    QTRY_VERIFY(m_courtroom->stage().backgroundFile().folder().isEmpty());
}

void JudgePartTest::aServerBringsAnnouncementsOfItsOwn()
{
    m_web->serve(u"/base/misc/default/overruled.png"_s, ao::app::stubs::picture(Qt::red));
    send(u"RT#overruled#0#%"_s);
    QTRY_VERIFY(!text(u"announced.picture"_s).isEmpty());
    QCOMPARE(text(u"announced.other"_s), u"overruled"_s);
    QVERIFY(!text(u"announced.sound"_s).isEmpty());
    // Names from elsewhere lead nowhere else.
    send(u"RT#../../secret#0#%"_s);
    QTRY_COMPARE(text(u"announced.other"_s), u"../../secret"_s);
    QVERIFY(text(u"announced.picture"_s).isEmpty());
}

void JudgePartTest::aTestimonyIsRecorded()
{
    send(u"RT#testimony1#0#%"_s);
    QTRY_VERIFY(!text(u"testimony"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"testimony"_s) != nullptr);
    send(u"RT#testimony1#1#%"_s);
    QTRY_VERIFY(text(u"testimony"_s).isEmpty());
}

void JudgePartTest::anEmptyThemeWorks()
{
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    send(u"HP#1#3#%"_s);
    send(u"RT#judgeruling#1#%"_s);
    QTRY_VERIFY(!text(u"announced.guilty"_s).isEmpty());
    Q_EMIT m_screen->actionRequested(written(u"judge.defense(1)"_s));
    QTRY_COMPARE(lastSent(), u"HP#1#4#%"_s);
}

QTEST_MAIN(JudgePartTest)

#include "tst_judgepart.moc"
