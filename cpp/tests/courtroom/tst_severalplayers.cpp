#include "courtroom/serversession.h"

#include <QSignalSpy>
#include <QTest>
#include <QThread>

#include <memory>
#include <string>
#include <vector>

using namespace ao::courtroom;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;

namespace {

std::string lastText(const QSignalSpy &spy, qsizetype argument = 0)
{
    return spy.constLast().at(argument).value<std::string>();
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
    void aRefusedPlayerHearsWhy();
    void serversWithoutTheFeatureAreNotAsked();
    void aPlayerNobodyAskedForIsIgnored();
    void aRemovedPlayerHearsNothingMore();
    void theFirstPlayerTakesTheConnectionAlong();
    void aPlayerIsDeletedOnItsOwnThread();

private:
    void receive(const std::string &frame);
    std::shared_ptr<PlayerSession> addPlayer(const std::string &answer);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_first;
    std::unique_ptr<ServerSession> m_session;
    std::vector<std::string> m_sent;
};

void SeveralPlayersTest::init()
{
    m_server = std::make_unique<ServerProtocol>();
    m_first = PlayerSession::create(thread());
    m_session = std::make_unique<ServerSession>("test-id", m_first);
    connect(m_session.get(), &ServerSession::packetReady, this,
            [this](const OutgoingPacket &packet) { m_sent.push_back(m_server->encode(packet).value()); });
    receive("ID#3#akashi#1#%");
    receive("FL#several_players#%");
    m_sent.clear();
}

void SeveralPlayersTest::receive(const std::string &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet.has_value() ? "" : packet.error().reason.c_str());
    m_session->receive(*packet);
}

std::shared_ptr<PlayerSession> SeveralPlayersTest::addPlayer(const std::string &answer)
{
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    m_session->addPlayer(player);
    receive(answer);
    return player;
}

void SeveralPlayersTest::anAddedPlayerGetsItsOwnPackets()
{
    const std::shared_ptr<PlayerSession> second = addPlayer("@3#AP#4#%");
    const QSignalSpy firstOoc(m_first.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondOoc(second.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondReady(second.get(), &PlayerSession::ready);
    QCOMPARE(m_sent, std::vector<std::string>{"AP#%"});

    receive("@4#DONE#%");
    receive("@4#CT#Server#for the second#1#%");
    receive("@3#CT#Server#for the first#1#%");

    QCOMPARE(secondReady.size(), 1);
    QCOMPARE(firstOoc.size(), 1);
    QCOMPARE(lastText(firstOoc, 1), "for the first");
    QCOMPARE(secondOoc.size(), 1);
    QCOMPARE(lastText(secondOoc, 1), "for the second");
}

void SeveralPlayersTest::unmarkedPacketsAreForEveryone()
{
    const std::shared_ptr<PlayerSession> second = addPlayer("@3#AP#4#%");
    const QSignalSpy firstOoc(m_first.get(), &PlayerSession::oocReceived);
    const QSignalSpy secondOoc(second.get(), &PlayerSession::oocReceived);
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);

    receive("CT#Server#for everyone#1#%");
    receive("PR#7#0#%");

    QCOMPARE(firstOoc.size(), 1);
    QCOMPARE(secondOoc.size(), 1);
    QCOMPARE(players.size(), 1);
}

void SeveralPlayersTest::everyPlayerKeepsItsOwnState()
{
    const std::shared_ptr<PlayerSession> second = addPlayer("@3#AP#4#%");
    const QSignalSpy firstAreas(m_first.get(), &PlayerSession::areasChanged);
    const QSignalSpy secondAreas(second.get(), &PlayerSession::areasChanged);

    // Two floors of a server have different areas.
    receive("@3#FA#Lobby#%");
    receive("@4#FA#Cellar#Attic#%");
    receive("@4#PV#4#CID#2#%");
    constexpr int character = 2;

    QCOMPARE(firstAreas.constLast().constFirst().value<QList<Area>>().size(), 1);
    QCOMPARE(secondAreas.constLast().constFirst().value<QList<Area>>().size(), 2);
    QCOMPARE(m_first->characterId(), -1);
    QCOMPARE(second->characterId(), character);
}

void SeveralPlayersTest::packetsForUnknownPlayersAreIgnored()
{
    const QSignalSpy ooc(m_first.get(), &PlayerSession::oocReceived);

    receive("@9#CT#Server#for nobody#1#%");

    QCOMPARE(ooc.size(), 0);
}

void SeveralPlayersTest::addedPlayersSendWithTheirNumber()
{
    const std::shared_ptr<PlayerSession> second = addPlayer("@3#AP#4#%");
    m_sent.clear();
    constexpr int character = 2;

    m_first->sendOoc("Nick", "hi");
    second->sendOoc("Maya", "hi");
    second->pickCharacter(character);

    const std::vector<std::string> expected{"CT#Nick#hi#%", "@4#CT#Maya#hi#%", "@4#CC#4#2#test-id#%"};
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

    receive("@3#AP#4#%");
    receive("@3#AP#5#%");
    receive("@5#DONE#%");

    QCOMPARE(secondReady.size(), 0);
    QCOMPARE(thirdReady.size(), 1);
}

void SeveralPlayersTest::aRefusedPlayerHearsWhy()
{
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const QSignalSpy refused(second.get(), &PlayerSession::refused);
    m_session->addPlayer(second);

    receive("AP#-1#The server is full.#%");

    QCOMPARE(lastText(refused), "The server is full.");
    // The next one can still get in.
    const std::shared_ptr<PlayerSession> third = addPlayer("AP#4#%");
    const QSignalSpy ready(third.get(), &PlayerSession::ready);
    receive("@4#DONE#%");
    QCOMPARE(ready.size(), 1);
}

void SeveralPlayersTest::serversWithoutTheFeatureAreNotAsked()
{
    receive("FL#flipping#%");
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    const QSignalSpy refused(second.get(), &PlayerSession::refused);

    m_session->addPlayer(second);

    QCOMPARE(refused.size(), 1);
    QVERIFY(m_sent.empty());
}

void SeveralPlayersTest::aPlayerNobodyAskedForIsIgnored()
{
    const QSignalSpy ooc(m_first.get(), &PlayerSession::oocReceived);

    receive("AP#4#%");
    receive("@4#CT#Server#for nobody#1#%");

    QCOMPARE(ooc.size(), 0);
}

void SeveralPlayersTest::aRemovedPlayerHearsNothingMore()
{
    const std::shared_ptr<PlayerSession> second = addPlayer("@3#AP#4#%");
    const QSignalSpy ooc(second.get(), &PlayerSession::oocReceived);
    m_sent.clear();

    m_session->removePlayer(second);
    receive("CT#Server#still here?#1#%");
    second->sendOoc("Maya", "hello?");

    QCOMPARE(ooc.size(), 0);
    QCOMPARE(m_sent, std::vector<std::string>{"@4#RP#%"});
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
