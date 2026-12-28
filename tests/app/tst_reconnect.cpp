// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"

using namespace Qt::StringLiterals;
using ao::app::Room;
using ao::app::stubs::CourtroomTest;

// A lost connection is made again, and the player is back where they were.
class ReconnectTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init();
    void cleanup() { leave(); }

    void aLostConnectionIsMadeAgain();
    void aTakenCharacterIsWaitedFor();
    void watchersWatchAgain();
    void theScreenStays();
    void attemptsThatFailAreRepeated();
    void aKickIsFinal_data();
    void aKickIsFinal();
    void withoutTheSettingItEnds();

private:
    // The player's next connection, as far as the character list.
    void acceptAgain(const QString &taken);
    [[nodiscard]] bool wasAsked(const QString &frame) const;
};

void ReconnectTest::init()
{
    enter();
    m_room->setReconnects(true);
}

void ReconnectTest::acceptAgain(const QString &taken)
{
    QTRY_VERIFY(m_room->isAway());
    m_room->reconnect();
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_received.reset();
    m_player.reset(m_game->nextPendingConnection());
    m_received = std::make_unique<QSignalSpy>(m_player.get(), &QWebSocket::textMessageReceived);
    for (const QString &frame :
         {u"decryptor#34#%"_s, u"ID#1#akashi#1#%"_s, u"PN#2#100#%"_s, u"FL#cccc_ic_support#%"_s, u"SI#2#0#0#%"_s,
          u"SC#Phoenix#Maya#%"_s, u"CharsCheck#%1#%"_s.arg(taken), u"SM#Lobby#a.mp3#%"_s, u"DONE#%"_s}) {
        send(frame);
    }
    QTRY_VERIFY(!m_room->isAway());
}

bool ReconnectTest::wasAsked(const QString &frame) const
{
    return std::ranges::any_of(*m_received, [&frame](const QList<QVariant> &received) {
        return received.constFirst().toString().startsWith(frame);
    });
}

void ReconnectTest::aLostConnectionIsMadeAgain()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(m_room->characterName(), u"Phoenix"_s);
    m_room->wear(u"Maya"_s);
    m_courtroom->write(u"Not sent yet"_s);
    const QSignalSpy ended(m_room.get(), &Room::ended);
    const QSignalSpy ready(m_room.get(), &Room::ready);
    const QSignalSpy entered(m_room.get(), &Room::entered);

    m_player->close();
    QTRY_VERIFY(m_room->isAway());
    QVERIFY(!m_room->isListening());
    QVERIFY(!m_room->problem().isEmpty());

    acceptAgain(u"0#0"_s);
    QTRY_VERIFY(wasAsked(u"CC#"_s));
    QVERIFY(wasAsked(u"CC#0#0#"_s) || wasAsked(u"CC#1#0#"_s));
    send(u"PV#1#CID#0#%"_s);
    QTest::qWait(50);
    QTRY_VERIFY(m_room->isListening());
    QTRY_COMPARE(m_room->characterName(), u"Phoenix"_s);
    QCOMPARE(m_room->worn(), u"Maya"_s);
    QCOMPARE(m_courtroom->text(), u"Not sent yet"_s);
    QVERIFY(m_room->isListening());
    // It takes no screen from the player.
    QCOMPARE(ended.size() + ready.size() + entered.size(), 0);
}

void ReconnectTest::aTakenCharacterIsWaitedFor()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(m_room->characterName(), u"Phoenix"_s);
    m_player->close();

    acceptAgain(u"-1#0"_s);
    const auto picks = [this] {
        return std::ranges::count_if(*m_received, [](const QList<QVariant> &received) {
            return received.constFirst().toString().startsWith(u"CC#");
        });
    };
    QTRY_COMPARE(picks(), 1);
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(!m_room->character());

    send(u"CharsCheck#0#0#%"_s);
    QTRY_COMPARE(picks(), 2);
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(m_room->characterName(), u"Phoenix"_s);

    // It is not asked for once more.
    send(u"CharsCheck#0#0#%"_s);
    QTest::qWait(50);
    QCOMPARE(picks(), 2);
}

void ReconnectTest::watchersWatchAgain()
{
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(m_room->hasEntered());
    m_player->close();

    acceptAgain(u"0#0"_s);

    QTRY_VERIFY(wasAsked(u"CC#"_s));
    QVERIFY(wasAsked(u"CC#1#-1#"_s) || wasAsked(u"CC#0#-1#"_s));
}

void ReconnectTest::theScreenStays()
{
    // Somebody who has not picked a character yet picks one after it.
    m_player->close();

    acceptAgain(u"0#0"_s);

    QTest::qWait(50);
    QVERIFY(!wasAsked(u"CC#"_s));
    QVERIFY(!m_room->hasEntered());
}

void ReconnectTest::attemptsThatFailAreRepeated()
{
    const QSignalSpy ended(m_room.get(), &Room::ended);
    const QSignalSpy away(m_room.get(), &Room::awayChanged);
    m_player->close();
    QTRY_COMPARE(away.size(), 1);

    m_room->reconnect();
    // A second one at the same time would be one too many.
    m_room->reconnect();
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_player.reset(m_game->nextPendingConnection());
    m_player->close();
    QTRY_COMPARE(away.size(), 2);
    QVERIFY(!m_game->hasPendingConnections());

    acceptAgain(u"0#0"_s);
    QCOMPARE(ended.size(), 0);
}

void ReconnectTest::aKickIsFinal_data()
{
    QTest::addColumn<QString>("frame");
    QTest::newRow("kick") << u"KK#Enough#%"_s;
    QTest::newRow("ban") << u"KB#Enough#%"_s;
}

void ReconnectTest::aKickIsFinal()
{
    QFETCH(QString, frame);
    const QSignalSpy ended(m_room.get(), &Room::ended);

    send(frame);
    m_player->close();

    QTRY_COMPARE(ended.size(), 1);
    QVERIFY(ended.constFirst().constFirst().toString().contains(u"Enough"));
    QTest::qWait(50);
    QVERIFY(!m_room->isAway());
}

void ReconnectTest::withoutTheSettingItEnds()
{
    const QSignalSpy ended(m_room.get(), &Room::ended);
    m_player->close();
    QTRY_VERIFY(m_room->isAway());

    m_room->setReconnects(false);

    QCOMPARE(ended.size(), 1);
}

QTEST_MAIN(ReconnectTest)

#include "tst_reconnect.moc"
