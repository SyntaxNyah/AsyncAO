// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QSignalSpy>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::Room;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Model;
using ao::ui::Screen;

class AreaPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init()
    {
        enter(u"cccc_ic_support#arup"_s, u"Lobby#Court <num>1, (a)#Basement#== Music ==#a.mp3"_s);
        click(u"panel-areas"_s);
        m_screen->ensurePolished();
    }
    void cleanup() { leave(); }

    void theAreasAreListedInTheServersOrder();
    void whatTheServerReportsIsShown();
    void anUpdateThatChangesNothingIsNoNews();
    void aClickGoesToTheArea();
    void anOldListSendsNothing();
    void theSearchKeepsTheOrder();
    void hundredsOfAreas();
    void badReportsDoNoHarm();
    void anEmptyThemeWorks();

private:
    [[nodiscard]] QList<Model::Entry> areas() const { return m_page->model().lists.value(u"areas"_s); }
    [[nodiscard]] QString values(const QString &name) const;
    [[nodiscard]] QString id(qsizetype entry) const { return u"area-"_s + areas().value(entry).value(u"id"_s); }
    // The requests to go somewhere that the server got.
    [[nodiscard]] QStringList gone() const;
};

QString AreaPartTest::values(const QString &name) const
{
    QStringList all;
    for (const Model::Entry &area : areas()) {
        all.append(area.value(name));
    }
    return all.join(u'|');
}

QStringList AreaPartTest::gone() const
{
    QStringList frames;
    for (const QList<QVariant> &frame : *m_received) {
        if (const QString text = frame.constFirst().toString(); text.startsWith(u"MC#")) {
            frames.append(text);
        }
    }
    return frames;
}

void AreaPartTest::theAreasAreListedInTheServersOrder()
{
    QCOMPARE(values(u"name"_s), u"Lobby|Court #1, (a)|Basement"_s);
    // Nothing is made up before the server reports it.
    for (const QString &name : {u"players"_s, u"status"_s, u"manager"_s, u"lock"_s}) {
        QCOMPARE(values(name), u"||"_s);
    }
    QVERIFY(m_screen->item(id(0)) != nullptr);
}

void AreaPartTest::whatTheServerReportsIsShown()
{
    send(u"ARUP#0#5#0#-1#%"_s);
    send(u"ARUP#1#LOOKING-FOR-PLAYERS#CASING#IDLE#%"_s);
    send(u"ARUP#2#FREE#[2] Phoenix#FREE#%"_s);
    send(u"ARUP#3#FREE#LOCKED#SPECTATABLE#%"_s);
    QTRY_COMPARE(text(u"players.total"_s), u"5"_s);
    QTRY_COMPARE(values(u"lock"_s), u"FREE|LOCKED|SPECTATABLE"_s);
    QCOMPARE(values(u"players"_s), u"5|0|"_s);
    QCOMPARE(values(u"status"_s), u"LOOKING-FOR-PLAYERS|CASING|IDLE"_s);
    QCOMPARE(values(u"status.class"_s), u"lookingforplayers|casing|idle"_s);
    QCOMPARE(values(u"lock.class"_s), u"free|locked|spectatable"_s);
    QCOMPARE(values(u"manager"_s), u"|[2] Phoenix|"_s);
}

void AreaPartTest::anUpdateThatChangesNothingIsNoNews()
{
    const QSignalSpy changed(m_room.get(), &Room::areasChanged);
    send(u"ARUP#0#5#0#1#%"_s);
    send(u"ARUP#0#5#0#1#%"_s);
    send(u"FA#Lobby#Court <num>1, (a)#Basement#%"_s);
    send(u"FA#Lobby#Court <num>1, (a)#Basement#%"_s);
    send(u"ARUP#0#6#0#1#%"_s);
    QTRY_COMPARE(values(u"players"_s), u"6|0|1"_s);
    // The first count, the list without counts, and the new count.
    QCOMPARE(changed.size(), 3);
}

void AreaPartTest::aClickGoesToTheArea()
{
    click(id(1));
    QTRY_COMPARE(gone(), QStringList{u"MC#Court <num>1, (a)#-1#%"_s});
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(m_room->character().has_value());
    m_screen->ensurePolished();
    click(id(2));
    QTRY_COMPARE(gone().value(1), u"MC#Basement#0#%"_s);
}

void AreaPartTest::anOldListSendsNothing()
{
    const QString old = u"areas.go(%1)"_s.arg(areas().value(1).value(u"id"_s));
    send(u"FA#Attic#Cellar#%"_s);
    QTRY_COMPARE(values(u"name"_s), u"Attic|Cellar"_s);
    Q_EMIT m_screen->actionRequested(written(old));
    for (const QString &bad : {u"areas.go()"_s, u"areas.go(1)"_s, u"areas.go(x-y)"_s, u"areas.go(1-99)"_s}) {
        Q_EMIT m_screen->actionRequested(written(bad));
    }
    m_screen->ensurePolished();
    click(id(0));
    QTRY_COMPARE(gone(), QStringList{u"MC#Attic#-1#%"_s});
}

void AreaPartTest::theSearchKeepsTheOrder()
{
    click(u"areas-search"_s);
    for (const char letter : QByteArray("b")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QCOMPARE(values(u"name"_s), u"Lobby|Basement"_s);
    m_screen->ensurePolished();
    click(id(1));
    QTRY_COMPARE(gone(), QStringList{u"MC#Basement#-1#%"_s});
    click(u"areas-search"_s);
    QTest::keyClick(m_window.get(), 'x');
    QCOMPARE(values(u"name"_s), QString());
    QCOMPARE(text(u"areas.unfound"_s), u"true"_s);
    m_screen->ensurePolished();
    click(u"areas-search-clear"_s);
    QCOMPARE(areas().size(), 3);
    QCOMPARE(text(u"areas.search"_s), QString());
}

void AreaPartTest::hundredsOfAreas()
{
    constexpr int count = 500;
    QStringList names;
    for (int i = 0; i < count; ++i) {
        names.append(u"Room %1"_s.arg(i));
    }
    send(u"FA#%1#%"_s.arg(names.join(u'#')));
    QTRY_COMPARE(areas().size(), count);
    m_screen->ensurePolished();
    const QString last = id(count - 1);
    m_screen->reveal(last);
    (void)m_window->grabWindow();
    const auto isShown = [this, &last] {
        const auto *item = m_screen->item(last);
        return item != nullptr && item->mapRectToScene(item->boundingRect()).bottom() <= windowSize.height();
    };
    QTRY_VERIFY(isShown());
    click(last);
    QTRY_COMPARE(gone(), QStringList{u"MC#Room 499#-1#%"_s});
}

void AreaPartTest::badReportsDoNoHarm()
{
    send(u"ARUP#0#many#-7#99999999999999999999#4#5#%"_s);
    send(u"ARUP#1#\"}{<b> x#%"_s);
    send(u"ARUP#9#a#%"_s);
    send(u"ARUP#3#%"_s);
    QTRY_COMPARE(values(u"status.class"_s), u"bx||"_s);
    QCOMPARE(values(u"players"_s), u"||"_s);
    send(u"FA#%"_s);
    send(u"ARUP#0#1#2#%"_s);
    send(u"FA#{a.name}##%"_s);
    QTRY_COMPARE(values(u"name"_s).section(u'|', 0, 0), u"{a.name}"_s);
    (void)m_window->grabWindow();
}

void AreaPartTest::anEmptyThemeWorks()
{
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
    send(u"ARUP#0#5#0#1#%"_s);
    QTRY_COMPARE(values(u"players"_s), u"5|0|1"_s);
    Q_EMIT m_screen->actionRequested(written(u"areas.search.clear"_s));
    Q_EMIT m_screen->actionRequested(written(u"areas.go(%1)"_s.arg(areas().value(0).value(u"id"_s))));
    QTRY_COMPARE(gone(), QStringList{u"MC#Lobby#-1#%"_s});
    (void)m_window->grabWindow();
}

QTEST_MAIN(AreaPartTest)

#include "tst_areapart.moc"
