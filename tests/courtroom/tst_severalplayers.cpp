// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serversession.h"

#include <QSignalSpy>
#include <QTest>
#include <QThread>

#include <memory>
#include <string>
#include <vector>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;

namespace {

QString lastText(const QSignalSpy &spy, qsizetype argument = 0)
{
    return spy.constLast().at(argument).value<QString>();
}

} // namespace

// Several players on one connection, with the packets as Akashi sends them.
class SeveralPlayersTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void anAddedPlayerGetsItsOwnPackets();
    void unmarkedPacketsAreForEveryone();
    void everyPlayerKeepsItsOwnState();
    void packetsForUnknownPlayersAreIgnored();
    void addedPlayersSendWithTheirNumber();
    void answersComeInTheOrderOfTheRequests();
    void theListsOfTheConnectionAreForEveryone();
    void aPlayerCanLeaveBeforeTheAnswer();
    void aRefusedPlayerHearsWhy();
    void serversWithoutTheFeatureAreNotAsked();
    void aPlayerNobodyAskedForIsIgnored();
    void aRemovedPlayerHearsNothingMore();
    void theFirstPlayerTakesTheConnectionAlong();
    void aPlayerIsDeletedOnItsOwnThread();

private:
    void receive(const QString &frame);
    std::shared_ptr<PlayerSession> addPlayer(const QString &answer);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_first;
    std::unique_ptr<ServerSession> m_session;
    QStringList m_sent;
};

void SeveralPlayersTest::init()
{
    m_server = std::make_unique<ServerProtocol>();
    m_first = PlayerSession::create(thread());
    m_session = std::make_unique<ServerSession>(u"test-id"_s, m_first);
    connect(m_session.get(), &ServerSession::packetReady, this,
            [this](const OutgoingPacket &packet) { m_sent.push_back(m_server->encode(packet).value()); });
    receive(u"ID#3#akashi#1#%"_s);
    receive(u"FL#several_players#%"_s);
    m_sent.clear();
}

void SeveralPlayersTest::receive(const QString &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet ? "" : qPrintable(packet.error().reason));
    m_session->receive(*packet);
}

std::shared_ptr<PlayerSession> SeveralPlayersTest::addPlayer(const QString &answer)
{
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    m_session->addPlayer(player);
    receive(answer);
    return player;
}

void SeveralPlayersTest::anAddedPlayerGetsItsOwnPackets()
{
    const std::shared_ptr<PlayerSession> second = addPlayer(u"@3#AP#4#%"_s);
    const QSignalSpy firstOoc(m_first.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondOoc(second.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondReady(second.get(), &PlayerSession::ready);
    QCOMPARE(m_sent, QStringList{u"AP#%"_s});

    receive(u"@4#DONE#%"_s);
    receive(u"@4#CT#Server#for the second#1#%"_s);
    receive(u"@3#CT#Server#for the first#1#%"_s);

    QCOMPARE(secondReady.size(), 1);
    QCOMPARE(firstOoc.size(), 1);
    QCOMPARE(lastText(firstOoc, 1), u"for the first"_s);
    QCOMPARE(secondOoc.size(), 1);
    QCOMPARE(lastText(secondOoc, 1), u"for the second"_s);
}

void SeveralPlayersTest::unmarkedPacketsAreForEveryone()
{
    const std::shared_ptr<PlayerSession> second = addPlayer(u"@3#AP#4#%"_s);
    const QSignalSpy firstOoc(m_first.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondOoc(second.get(), &PlayerSession::oocReceived);
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);

    receive(u"CT#Server#for everyone#1#%"_s);
    receive(u"PR#7#0#%"_s);

    QCOMPARE(firstOoc.size(), 1);
    QCOMPARE(secondOoc.size(), 1);
    QCOMPARE(players.size(), 1);
}

void SeveralPlayersTest::everyPlayerKeepsItsOwnState()
{
    const std::shared_ptr<PlayerSession> second = addPlayer(u"@3#AP#4#%"_s);
    const QSignalSpy firstAreas(m_first.get(), &PlayerSession::areasChanged);
    const QSignalSpy secondAreas(second.get(), &PlayerSession::areasChanged);

    // Two floors of a server have different areas.
    receive(u"@3#FA#Lobby#%"_s);
    receive(u"@4#FA#Cellar#Attic#%"_s);
    receive(u"@4#PV#4#CID#2#%"_s);
    constexpr int character = 2;

    QCOMPARE(firstAreas.constLast().constFirst().value<QList<Area>>().size(), 1);
    QCOMPARE(secondAreas.constLast().constFirst().value<QList<Area>>().size(), 2);
    QCOMPARE(m_first->characterId(), -1);
    QCOMPARE(second->characterId(), character);
}

void SeveralPlayersTest::packetsForUnknownPlayersAreIgnored()
{
    const QSignalSpy ooc(m_first.get(), &PlayerSession::oocReceived);

    receive(u"@9#CT#Server#for nobody#1#%"_s);

    QCOMPARE(ooc.size(), 0);
}

void SeveralPlayersTest::addedPlayersSendWithTheirNumber()
{
    const std::shared_ptr<PlayerSession> second = addPlayer(u"@3#AP#4#%"_s);
    m_sent.clear();
    constexpr int character = 2;

    m_first->sendOoc(u"Nick"_s, u"hi"_s);
    second->sendOoc(u"Maya"_s, u"hi"_s);
    second->pickCharacter(character);

    const QStringList expected{u"CT#Nick#hi#%"_s, u"@4#CT#Maya#hi#%"_s, u"@4#CC#4#2#test-id#%"_s};
    QCOMPARE(m_sent, expected);
}

void SeveralPlayersTest::answersComeInTheOrderOfTheRequests()
{
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const std::shared_ptr<PlayerSession> third = PlayerSession::create(thread());
    const QSignalSpy secondReady(second.get(), &PlayerSession::ready);
    const QSignalSpy thirdReady(third.get(), &PlayerSession::ready);
    m_session->addPlayer(second);
    m_session->addPlayer(third);

    receive(u"@3#AP#4#%"_s);
    receive(u"@3#AP#5#%"_s);
    receive(u"@5#DONE#%"_s);

    QCOMPARE(secondReady.size(), 0);
    QCOMPARE(thirdReady.size(), 1);
}

void SeveralPlayersTest::theListsOfTheConnectionAreForEveryone()
{
    receive(u"SM#Lobby#Cellar#Songs#a.mp3#%"_s);
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const QSignalSpy numbers(second.get(), &PlayerSession::numberGiven);
    const QSignalSpy areas(second.get(), &PlayerSession::areasChanged);
    const QSignalSpy music(second.get(), &PlayerSession::musicListChanged);
    m_session->addPlayer(second);
    constexpr int number = 4;
    constexpr int playersInTheCellar = 7;

    receive(u"@3#AP#4#%"_s);
    receive(u"@4#ARUP#0#2#7#%"_s);

    QCOMPARE(numbers.constLast().constFirst().toInt(), number);
    QCOMPARE(music.constLast().constFirst().toStringList(), (QStringList{u"Songs"_s, u"a.mp3"_s}));
    const auto shown = areas.constLast().constFirst().value<QList<Area>>();
    QCOMPARE(shown.size(), 2);
    QCOMPARE(shown.constLast().name, u"Cellar"_s);
    QCOMPARE(shown.constLast().playerCount, playersInTheCellar);
}

void SeveralPlayersTest::aPlayerCanLeaveBeforeTheAnswer()
{
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    m_session->addPlayer(second);
    m_session->removePlayer(second);
    const std::shared_ptr<PlayerSession> third = PlayerSession::create(thread());
    const QSignalSpy ready(third.get(), &PlayerSession::ready);
    m_session->addPlayer(third);
    m_sent.clear();

    receive(u"@3#AP#4#%"_s);
    QCOMPARE(m_sent, QStringList{u"@4#RP#%"_s});

    // The order of the others stays right.
    receive(u"@3#AP#5#%"_s);
    receive(u"@5#DONE#%"_s);
    QCOMPARE(ready.size(), 1);
}

void SeveralPlayersTest::aRefusedPlayerHearsWhy()
{
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const QSignalSpy refused(second.get(), &PlayerSession::refused);
    m_session->addPlayer(second);

    receive(u"AP#-1#The server is full.#%"_s);

    QCOMPARE(lastText(refused), u"The server is full."_s);
    // The next one can still get in.
    const std::shared_ptr<PlayerSession> third = addPlayer(u"AP#4#%"_s);
    const QSignalSpy ready(third.get(), &PlayerSession::ready);
    receive(u"@4#DONE#%"_s);
    QCOMPARE(ready.size(), 1);
}

void SeveralPlayersTest::serversWithoutTheFeatureAreNotAsked()
{
    receive(u"FL#flipping#%"_s);
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const QSignalSpy refused(second.get(), &PlayerSession::refused);

    m_session->addPlayer(second);

    QCOMPARE(refused.size(), 1);
    QVERIFY(m_sent.empty());
}

void SeveralPlayersTest::aPlayerNobodyAskedForIsIgnored()
{
    const QSignalSpy ooc(m_first.get(), &PlayerSession::oocReceived);

    receive(u"AP#4#%"_s);
    receive(u"@4#CT#Server#for nobody#1#%"_s);

    QCOMPARE(ooc.size(), 0);
}

void SeveralPlayersTest::aRemovedPlayerHearsNothingMore()
{
    const std::shared_ptr<PlayerSession> second = addPlayer(u"@3#AP#4#%"_s);
    const QSignalSpy ooc(second.get(), &PlayerSession::oocReceived);
    m_sent.clear();

    m_session->removePlayer(second);
    receive(u"CT#Server#still here?#1#%"_s);
    second->sendOoc(u"Maya"_s, u"hello?"_s);

    QCOMPARE(ooc.size(), 0);
    QCOMPARE(m_sent, QStringList{u"@4#RP#%"_s});
}

void SeveralPlayersTest::theFirstPlayerTakesTheConnectionAlong()
{
    const QSignalSpy closing(m_session.get(), &ServerSession::closeRequested);

    m_session->removePlayer(m_first);

    QCOMPARE(closing.size(), 1);
}

void SeveralPlayersTest::aPlayerIsDeletedOnItsOwnThread()
{
    QThread courtroom;
    courtroom.start();
    std::shared_ptr<PlayerSession> player = PlayerSession::create(&courtroom);
    QThread *deletedOn = nullptr;
    connect(
        player.get(), &QObject::destroyed, &courtroom, [&deletedOn] { deletedOn = QThread::currentThread(); },
        Qt::DirectConnection);

    player.reset();
    courtroom.quit();
    QVERIFY(courtroom.wait());

    QCOMPARE(deletedOn, &courtroom);
}

QTEST_GUILESS_MAIN(SeveralPlayersTest)
#include "tst_severalplayers.moc"
