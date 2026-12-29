// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

class PlayerPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init();
    void cleanup() { leave(); }

    void whoIsInTheAreaIsListed();
    void moderatorsSeeEveryArea();
    void namesAreFound();
    void playersAreReported();
    void aModeratorIsCalled();
    void moderatorsKick();
    void moderatorsBan_data();
    void moderatorsBan();
    void nothingIsSentByMistake();
    void whoLeavesIsForgotten();
    void playersAreMuted();
    void charactersAreMutedByName();
    void aServerCanSayNothing();
    void aJoinIsOneChange();

private:
    void add(int player, const QString &ooc, const QString &character, const QString &showname, int area);
    void logIn();
    void type(const QString &id, const QByteArray &text);
    [[nodiscard]] QStringList values(const QString &name) const;
    [[nodiscard]] QStringList sent(const QString &header) const;
};

// The player has the number 1.
void PlayerPartTest::init()
{
    enter(u"cccc_ic_support#modcall_reason#auth_packet"_s, u"Lobby#Court#== Music ==#a.mp3"_s);
    if (QLatin1StringView(QTest::currentTestFunction()) == "aServerCanSayNothing"_L1) {
        return;
    }
    add(1, u"Me"_s, u"Phoenix"_s, u"Nick"_s, 1);
    add(2, u"mia"_s, u"Maya"_s, {}, 1);
    add(3, u"Judge"_s, {}, {}, 0);
    click(u"panel-players"_s);
    QTRY_COMPARE(values(u"id"_s), (QStringList{u"1"_s, u"2"_s}));
}

void PlayerPartTest::add(int player, const QString &ooc, const QString &character, const QString &showname, int area)
{
    send(u"PR#%1#0#%"_s.arg(player));
    const QStringList details{ooc, character, showname, QString::number(area)};
    for (qsizetype kind = 0; kind < details.size(); ++kind) {
        send(u"PU#%1#%2#%3#%"_s.arg(player).arg(kind).arg(details.at(kind)));
    }
}

void PlayerPartTest::logIn()
{
    send(u"AUTH#1#%"_s);
    QTRY_COMPARE(text(u"players.moderator"_s), u"true"_s);
}

void PlayerPartTest::type(const QString &id, const QByteArray &text)
{
    click(id);
    QTest::keyClick(m_window.get(), Qt::Key_A, Qt::ControlModifier);
    for (const char letter : text) {
        QTest::keyClick(m_window.get(), letter);
    }
}

QStringList PlayerPartTest::values(const QString &name) const
{
    QStringList all;
    const auto players = m_page->model().lists.value(u"players"_s);
    for (const auto &player : players) {
        all.append(player.value(name));
    }
    return all;
}

QStringList PlayerPartTest::sent(const QString &header) const
{
    QStringList frames;
    for (const QList<QVariant> &frame : *m_received) {
        if (const QString text = frame.constFirst().toString(); text.startsWith(header + u'#')) {
            frames.append(text);
        }
    }
    return frames;
}

void PlayerPartTest::whoIsInTheAreaIsListed()
{
    QCOMPARE(values(u"name"_s), (QStringList{u"Nick"_s, u"Maya"_s}));
    QCOMPARE(values(u"character"_s), (QStringList{u"Phoenix"_s, QString()}));
    QCOMPARE(values(u"ooc"_s), (QStringList{u"Me"_s, u"mia"_s}));
    QCOMPARE(values(u"own"_s), (QStringList{u"true"_s, QString()}));
    QVERIFY(values(u"icon"_s).constLast().endsWith(u"/characters/maya/char_icon"));
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"player-2"_s) != nullptr);
    // Those of the other areas as well.
    QCOMPARE(text(u"players.total"_s), u"3"_s);

    // Into the area and out of it.
    send(u"PU#3#3#1#%"_s);
    send(u"PU#2#3#0#%"_s);
    QTRY_COMPARE(values(u"name"_s), (QStringList{u"Nick"_s, u"Judge"_s}));
    // The list follows the player.
    send(u"PU#1#3#0#%"_s);
    QTRY_COMPARE(values(u"name"_s), (QStringList{u"Nick"_s, u"Maya"_s}));
}

void PlayerPartTest::moderatorsSeeEveryArea()
{
    logIn();
    // The own area first.
    QCOMPARE(values(u"id"_s), (QStringList{u"1"_s, u"2"_s, u"3"_s}));
    QCOMPARE(values(u"area"_s), (QStringList{u"Court"_s, QString(), u"Lobby"_s}));
    // Trying to log in again and failing changes nothing.
    send(u"AUTH#0#%"_s);
    send(u"PU#2#4#a1b2#%"_s);
    QTRY_COMPARE(values(u"ipid"_s), (QStringList{QString(), u"a1b2"_s, QString()}));

    send(u"AUTH#-1#%"_s);
    QTRY_COMPARE(values(u"id"_s), (QStringList{u"1"_s, u"2"_s}));
    QCOMPARE(values(u"area"_s), (QStringList{QString(), QString()}));
}

void PlayerPartTest::namesAreFound()
{
    type(u"players-search"_s, "mia");
    QCOMPARE(values(u"id"_s), QStringList{u"2"_s});
    QCOMPARE(text(u"players.count"_s), u"1"_s);
    type(u"players-search"_s, "nobody");
    QVERIFY(!text(u"players.unfound"_s).isEmpty());
    click(u"players-search-clear"_s);
    QCOMPARE(values(u"id"_s).size(), 2);
}

void PlayerPartTest::playersAreReported()
{
    // Not oneself.
    click(u"player-1"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"players-report"_s) == nullptr);

    click(u"player-2"_s);
    click(u"players-report"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"players-kick"_s) == nullptr);
    QVERIFY(!text(u"players.unready"_s).isEmpty());
    type(u"players-reason"_s, "spam");
    click(u"players-send"_s);
    QTRY_COMPARE(sent(u"ZZ"_s), QStringList{u"ZZ#spam#2#%"_s});
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"players-report"_s) == nullptr);
}

void PlayerPartTest::aModeratorIsCalled()
{
    click(u"players-call"_s);
    // Not without a reason, where the server wants one.
    click(u"players-send"_s);
    type(u"players-reason"_s, "help");
    click(u"players-send"_s);
    QTRY_COMPARE(sent(u"ZZ"_s), QStringList{u"ZZ#help#-1#%"_s});
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"players-call"_s) != nullptr);
    click(u"players-call"_s);
    click(u"players-cancel"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"players-send"_s) == nullptr);
}

void PlayerPartTest::moderatorsKick()
{
    logIn();
    click(u"player-3"_s);
    click(u"players-kick"_s);
    // Without a reason only after being asked.
    click(u"players-send"_s);
    QVERIFY(!text(u"players.sure.reason"_s).isEmpty());
    type(u"players-reason"_s, "x");
    QVERIFY(text(u"players.sure"_s).isEmpty());
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    QTRY_COMPARE(sent(u"MA"_s), QStringList{u"MA#3#0#x#%"_s});
}

void PlayerPartTest::moderatorsBan_data()
{
    QTest::addColumn<QByteArray>("length");
    QTest::addColumn<QString>("unit");
    QTest::addColumn<bool>("isForever");
    QTest::addColumn<QString>("frame");

    // Servers take minutes.
    QTest::newRow("minutes") << "30"_ba << u"minutes"_s << false << u"MA#2#30#x#%"_s;
    QTest::newRow("hours") << "2"_ba << u"hours"_s << false << u"MA#2#120#x#%"_s;
    QTest::newRow("days") << "3"_ba << u"days"_s << false << u"MA#2#4320#x#%"_s;
    QTest::newRow("for good") << "3"_ba << u"days"_s << true << u"MA#2#-1#x#%"_s;
}

void PlayerPartTest::moderatorsBan()
{
    QFETCH(const QByteArray, length);
    QFETCH(const QString, unit);
    QFETCH(const bool, isForever);
    QFETCH(const QString, frame);
    logIn();
    click(u"player-2"_s);
    click(u"players-ban"_s);
    type(u"players-reason"_s, "x");
    type(u"players-length"_s, length);
    Q_EMIT m_screen->valueEdited(u"players.unit"_s, typed(unit));
    if (isForever) {
        click(u"players-forever"_s);
        click(u"players-send"_s);
        QVERIFY(!text(u"players.sure.forever"_s).isEmpty());
    }
    click(u"players-send"_s);
    QTRY_COMPARE(sent(u"MA"_s), QStringList{frame});
}

void PlayerPartTest::nothingIsSentByMistake()
{
    // Only for moderators.
    click(u"player-2"_s);
    Q_EMIT m_screen->actionRequested(written(u"players.ban"_s));
    QVERIFY(text(u"players.task"_s).isEmpty());

    logIn();
    click(u"players-ban"_s);
    type(u"players-reason"_s, "x");
    for (const QByteArray &length : {"0"_ba, "-5"_ba, "abc"_ba, "9999999999"_ba, "2000000"_ba}) {
        type(u"players-length"_s, length);
        QVERIFY2(!text(u"players.length.wrong"_s).isEmpty(), length.constData());
        Q_EMIT m_screen->actionRequested(written(u"players.send"_s));
    }
    // The login ends in between.
    send(u"AUTH#-1#%"_s);
    QTRY_VERIFY(text(u"players.task"_s).isEmpty());
    Q_EMIT m_screen->actionRequested(written(u"players.send"_s));

    click(u"players-report"_s);
    Q_EMIT m_screen->valueEdited(u"players.reason"_s, typed(QString(256, u'x')));
    QVERIFY(!text(u"players.reason.long"_s).isEmpty());
    Q_EMIT m_screen->actionRequested(written(u"players.send"_s));
    Q_EMIT m_screen->valueEdited(u"players.reason"_s, typed(u"last"_s));
    Q_EMIT m_screen->actionRequested(written(u"players.send"_s));
    QTRY_COMPARE(sent(u"ZZ"_s), QStringList{u"ZZ#last#2#%"_s});
    QVERIFY(sent(u"MA"_s).isEmpty());
}

void PlayerPartTest::whoLeavesIsForgotten()
{
    click(u"player-2"_s);
    click(u"players-report"_s);
    send(u"PR#2#1#%"_s);
    QTRY_VERIFY(text(u"players.task"_s).isEmpty());
    QCOMPARE(values(u"id"_s), QStringList{u"1"_s});
    // Someone else can get the number.
    add(2, u"Other"_s, {}, {}, 1);
    QTRY_COMPARE(values(u"name"_s), (QStringList{u"Nick"_s, u"Other"_s}));
    QCOMPARE(values(u"on"_s), (QStringList{QString(), QString()}));
}

void PlayerPartTest::playersAreMuted()
{
    const QString words = u"MS#1#-#Maya#normal#%1#def#1#0#1#0#0#0#0#0#0#Mia#-1#0#0#%"_s;
    click(u"player-2"_s);
    click(u"players-mute"_s);
    QCOMPARE(values(u"muted"_s), (QStringList{QString(), u"true"_s}));
    send(words.arg(u"One"_s));
    send(u"MC#a.mp3#1#%"_s);
    send(u"CT#Someone#Hi#%"_s);
    QTRY_COMPARE(m_courtroom->oocLines().size(), 1);
    QVERIFY(m_courtroom->log().isEmpty());

    click(u"unmute-1"_s);
    QCOMPARE(values(u"muted"_s), (QStringList{QString(), QString()}));
    send(words.arg(u"Two"_s));
    QTRY_COMPARE(m_courtroom->log().size(), 1);
    QCOMPARE(m_courtroom->log().constFirst().text, u"Two"_s);
}

void PlayerPartTest::charactersAreMutedByName()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(m_room->character().has_value());
    const auto mute = [this](const QString &name) {
        Q_EMIT m_screen->valueEdited(u"players.mute.name"_s, typed(name));
        Q_EMIT m_screen->actionRequested(written(u"players.mute.add"_s));
    };

    mute(u"nobody"_s);
    QVERIFY(!text(u"players.mute.unknown"_s).isEmpty());
    QCOMPARE(text(u"players.mute.name"_s), u"nobody"_s);
    // The player cannot mute their own character.
    mute(u"Phoenix"_s);
    QCOMPARE(values(u"muted"_s), (QStringList{QString(), QString()}));

    // A part is enough when only one has it.
    mute(u" ma "_s);
    QCOMPARE(values(u"muted"_s), (QStringList{QString(), u"true"_s}));
    QCOMPARE(text(u"players.mute.unknown"_s), QString());
    QCOMPARE(text(u"players.mute.name"_s), QString());
}

void PlayerPartTest::aServerCanSayNothing()
{
    click(u"panel-players"_s);
    QVERIFY(!text(u"players.none"_s).isEmpty());
}

void PlayerPartTest::aJoinIsOneChange()
{
    const QSignalSpy changes(m_room.get(), &ao::app::Room::playersChanged);
    constexpr int newcomers = 200;
    for (int player = 10; player < 10 + newcomers; ++player) {
        add(player, u"name"_s, u"Maya"_s, {}, 1);
    }
    QTRY_COMPARE(values(u"id"_s).size(), newcomers + 2);
    // There were five packets for each.
    QCOMPARE_LT(changes.size(), newcomers);
}

QTEST_MAIN(PlayerPartTest)
#include "tst_playerpart.moc"
