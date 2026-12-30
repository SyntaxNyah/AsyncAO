// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/clocktexts.h"
#include "courtroomserver.h"

using namespace Qt::StringLiterals;
using ao::app::ClockTexts;
using ao::app::stubs::CourtroomTest;

// The clocks of the server over the stage.
class ClockTextsTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init() { enter(); }
    void cleanup() { leave(); }

    void clocksShowWhatIsLeft();
    void clocksStayForTheNextPage();

private:
    [[nodiscard]] QString shown(std::size_t clock) const { return m_page->findChild<ClockTexts *>()->text(clock); }
};

void ClockTextsTest::clocksShowWhatIsLeft()
{
    QCOMPARE(text(u"clocks.any"_s), QString());
    // It can have a time before anybody sees it.
    send(u"TI#1#1#3723004#%"_s);
    send(u"TI#1#2#0#%"_s);
    QTRY_COMPARE(text(u"clock.1"_s), u"true"_s);
    QCOMPARE(text(u"clock.0"_s), QString());
    QCOMPARE(shown(1), u"01:02:03.004"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"clock-1"_s) != nullptr);
    QVERIFY(m_screen->item(u"clock-0"_s) == nullptr);

    send(u"TI#1#0#300#%"_s);
    QTRY_COMPARE(text(u"clock.1.running"_s), u"true"_s);
    const QString before = shown(1);
    QTRY_VERIFY(shown(1) < before);
    QTRY_COMPARE(shown(1), u"00:00:00.000"_s);

    send(u"TI#1#3#0#%"_s);
    QTRY_COMPARE(text(u"clock.1"_s), QString());
    QCOMPARE(text(u"clocks.any"_s), QString());
}

void ClockTextsTest::clocksStayForTheNextPage()
{
    send(u"TI#4#2#0#%"_s);
    send(u"TI#4#1#60000#%"_s);
    QTRY_COMPARE(shown(4), u"00:01:00.000"_s);
    delete m_screen;
    openPage();
    QCOMPARE(text(u"clock.4"_s), u"true"_s);
    QCOMPARE(shown(4), u"00:01:00.000"_s);
}

QTEST_MAIN(ClockTextsTest)

#include "tst_clocktexts.moc"
