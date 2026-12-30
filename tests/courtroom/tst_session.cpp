// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serversession.h"

#include <QElapsedTimer>
#include <QRandomGenerator>
#include <QSignalSpy>
#include <QTest>
#include <QThread>

#include <functional>
#include <memory>
#include <string>
#include <vector>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;
using std::chrono::milliseconds;

namespace {

const QString hardwareId = u"test-id"_s;

template<typename Value> Value last(const QSignalSpy &spy, qsizetype argument = 0)
{
    return spy.constLast().at(argument).value<Value>();
}

ao2::LEEvidenceItem knife()
{
    return {.name = u"Knife"_s, .description = u"Bloody"_s, .image = u"knife.png"_s};
}

template<typename Item> QStringList namesOf(const QList<Item> &items)
{
    QStringList names;
    for (const Item &item : items) {
        names.push_back(item.name);
    }
    return names;
}

} // namespace

// Every packet goes through the real protocol, as a server would send it.
class SessionTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void joiningAsksForOnePartAfterTheOther();
    void charactersBecomeTaken();
    void theListIsSplitIntoAreasAndMusic_data();
    void theListIsSplitIntoAreasAndMusic();
    void areasAreUpdatedOneColumnAtATime();
    void aNegativePlayerCountIsUnknown();
    void playersComeChangeAndLeave();
    void anAreaThatIsNoNumberIsTheFirst();
    void damagedFramesNeverReachTheSession_data();
    void damagedFramesNeverReachTheSession();
    void healthStaysInItsRange();
    void clocksRunByThemselves();
    void theServerMutes();
    void aStartedClockCountsTheTimeOnTheWay();
    void onlySongsChangeTheMusic_data();
    void onlySongsChangeTheMusic();
    void aShortSongDoesNotLoop();
    void aBackgroundWithAPositionClearsTheStage();
    void aServerCanHavePositionsOfItsOwn();
    void aBackgroundInJsonDiffersTheSameWay();
    void theTestimonyEndsWithTheNextAnimation_data();
    void theTestimonyEndsWithTheNextAnimation();
    void aLoginIsRecognised_data();
    void aLoginIsRecognised();
    void removalsSayWhy();
    void thePlayersActionsReachTheServer_data();
    void thePlayersActionsReachTheServer();
    void songsAreAskedForAsTheServerExpects_data();
    void songsAreAskedForAsTheServerExpects();
    void aModeratorOnlyGetsAReasonWhereTheServerTakesIt();
    void pingsCarryTheCharacter();
    void aSilentServerIsGone_data();
    void aSilentServerIsGone();
    void looksComeWithTheirMessage();
    void onlyAReloadAsksForASubtheme();
    void looksAreOnlySentWhereTheyAreKnown();
    void commandsHaveTheirOwnPacket();
    void settingsComeInPages();
    void pairGroupsAreRead();
    void badPairGroupsDoNoHarm();
    void itWorksOnAnotherThread();

Q_SIGNALS:
    void packetArrived(const ao::protocol::ReceivedPacket &packet);

private:
    void receive(const QString &frame);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_player;
    std::unique_ptr<ServerSession> m_session;
    QStringList m_sent;
};

void SessionTest::init()
{
    m_server = std::make_unique<ServerProtocol>();
    m_player = PlayerSession::create(thread());
    m_session = std::make_unique<ServerSession>(hardwareId, m_player);
    m_sent.clear();
    connect(m_session.get(), &ServerSession::packetReady, this,
            [this](const OutgoingPacket &packet) { m_sent.push_back(m_server->encode(packet).value()); });
}

void SessionTest::receive(const QString &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet ? "" : qPrintable(packet.error().reason));
    m_session->receive(*packet);
}

void SessionTest::joiningAsksForOnePartAfterTheOther()
{
    const QSignalSpy address(m_session.get(), &ServerSession::assetAddressChanged);
    const QSignalSpy characters(m_session.get(), &ServerSession::charactersChanged);
    const QSignalSpy ready(m_player.get(), &PlayerSession::ready);

    receive(u"decryptor#34#%"_s);
    receive(u"ID#1#tsuserver3#1#%"_s);
    receive(u"PN#5#100#%"_s);
    receive(u"FL#yellowtext#flipping#cccc_ic_support#%"_s);
    receive(u"ASS#http%3A%2F%2Fcdn.example.com%2Fbase%2F#%"_s);
    receive(u"SI#3#0#10#%"_s);
    // Someone else joins in the meantime, which must not start everything again.
    receive(u"PN#6#100#%"_s);
    receive(u"SC#Phoenix&Ace Attorney#Edgeworth#Maya#%"_s);
    receive(u"SM#Basement#==Songs==#Trial.mp3#%"_s);
    QCOMPARE(ready.size(), 0);
    receive(u"DONE#%"_s);

    const QStringList expected{
        u"HI#test-id#%"_s, u"ID#AsyncAO#2.11.0-asyncao#%"_s, u"askchaa#%"_s, u"RC#%"_s, u"RM#%"_s, u"RD#%"_s,
    };
    QCOMPARE(m_sent, expected);
    QCOMPARE(last<QString>(address), u"http://cdn.example.com/base/"_s);
    QCOMPARE(namesOf(last<QList<Character>>(characters)), (QStringList{u"Phoenix"_s, u"Edgeworth"_s, u"Maya"_s}));
    QCOMPARE(last<QList<Character>>(characters).constFirst().description, u"Ace Attorney"_s);
    QCOMPARE(ready.size(), 1);
}

void SessionTest::charactersBecomeTaken()
{
    const QSignalSpy taken(m_player.get(), &PlayerSession::takenCharactersChanged);

    receive(u"CharsCheck#-1#0#-1#%"_s);

    QCOMPARE(last<QList<bool>>(taken), (QList<bool>{true, false, true}));
}

void SessionTest::theListIsSplitIntoAreasAndMusic_data()
{
    using Names = QStringList;
    QTest::addColumn<QString>("frame");
    QTest::addColumn<Names>("areas");
    QTest::addColumn<Names>("music");

    QTest::newRow("a heading belongs to the music")
        << u"SM#Basement#Court#==Songs==#a.opus#b.MP3#%"_s << Names{u"Basement"_s, u"Court"_s}
        << Names{u"==Songs=="_s, u"a.opus"_s, u"b.MP3"_s};
    QTest::newRow("only areas") << u"SM#One#Two#%"_s << Names{u"One"_s, u"Two"_s} << Names{};
    QTest::newRow("only songs") << u"SM#a.mp3#b.ogg#%"_s << Names{} << Names{u"a.mp3"_s, u"b.ogg"_s};
    QTest::newRow("only the last heading moves")
        << u"SM#Court#==A==#==B==#a.wav#%"_s << Names{u"Court"_s, u"==A=="_s} << Names{u"==B=="_s, u"a.wav"_s};
}

void SessionTest::theListIsSplitIntoAreasAndMusic()
{
    QFETCH(QString, frame);
    QFETCH(QStringList, areas);
    QFETCH(QStringList, music);
    const QSignalSpy areaSpy(m_player.get(), &PlayerSession::areasChanged);
    const QSignalSpy musicSpy(m_player.get(), &PlayerSession::musicListChanged);

    receive(frame);

    QCOMPARE(namesOf(last<QList<Area>>(areaSpy)), areas);
    const auto songs = last<QList<QString>>(musicSpy);
    QCOMPARE(QStringList(songs.begin(), songs.end()), music);
}

void SessionTest::areasAreUpdatedOneColumnAtATime()
{
    const QSignalSpy areas(m_player.get(), &PlayerSession::areasChanged);
    receive(u"FA#Lobby#Court#%"_s);
    QVERIFY(!last<QList<Area>>(areas).constFirst().playerCount.has_value());

    receive(u"ARUP#0#5#2#9#%"_s);
    receive(u"ARUP#1#IDLE#CASING#%"_s);
    receive(u"ARUP#2#FREE#Judy#%"_s);
    receive(u"ARUP#3#FREE#LOCKED#%"_s);

    const auto list = last<QList<Area>>(areas);
    QCOMPARE(list.size(), 2);
    const Area court{
        .name = u"Court"_s, .playerCount = 2, .status = u"CASING"_s, .caseManager = u"Judy"_s, .lock = u"LOCKED"_s};
    QCOMPARE(list.constLast(), court);

    receive(u"FA#Lobby#%"_s);
    QVERIFY(!last<QList<Area>>(areas).constFirst().playerCount.has_value());
}

void SessionTest::playersComeChangeAndLeave()
{
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);
    constexpr int first = 7;
    constexpr int second = 9;
    constexpr int area = 3;

    receive(u"PR#7#0#%"_s);
    receive(u"PU#7#0#Alice#%"_s);
    receive(u"PU#7#1#Phoenix#%"_s);
    receive(u"PU#7#2#Nick Wright#%"_s);
    receive(u"PU#7#3#3#%"_s);
    receive(u"PU#7#4#a1b2c3#%"_s);
    // Some servers describe a player before they add them.
    receive(u"PU#9#1#Edgeworth#%"_s);
    receive(u"PR#9#0#%"_s);

    const auto list = last<QList<PlayerInfo>>(players);
    QCOMPARE(list.size(), 2);
    const PlayerInfo alice{.id = first,
                           .oocName = u"Alice"_s,
                           .character = u"Phoenix"_s,
                           .showname = u"Nick Wright"_s,
                           .areaId = area,
                           .ipid = u"a1b2c3"_s};
    QCOMPARE(list.constFirst(), alice);

    receive(u"PR#7#1#%"_s);
    QCOMPARE(last<QList<PlayerInfo>>(players).size(), 1);
    QCOMPARE(last<QList<PlayerInfo>>(players).constFirst().id, second);
}

void SessionTest::aNegativePlayerCountIsUnknown()
{
    const QSignalSpy areas(m_player.get(), &PlayerSession::areasChanged);
    receive(u"FA#Court#%"_s);
    receive(u"ARUP#0#4#%"_s);
    QCOMPARE(last<QList<Area>>(areas).constFirst().playerCount, std::optional(4));

    receive(u"ARUP#0#-3#%"_s);

    QVERIFY(!last<QList<Area>>(areas).constFirst().playerCount.has_value());
}

void SessionTest::anAreaThatIsNoNumberIsTheFirst()
{
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);

    receive(u"PU#7#3#basement#%"_s);

    QCOMPARE(last<QList<PlayerInfo>>(players).constFirst().areaId, 0);
}

void SessionTest::damagedFramesNeverReachTheSession_data()
{
    QTest::addColumn<QString>("frame");

    QTest::newRow("an unknown packet") << u"NOTAPACKET#1#%"_s;
    QTest::newRow("a number too large") << u"PR#99999999999999999999#0#%"_s;
    QTest::newRow("a number too large in JSON") << uR"({"$header":"PR","id":1e300,"type":"add"})"_s;
    QTest::newRow("a type that is none of them") << u"PU#7#9#x#%"_s;
    QTest::newRow("text where a number goes") << u"TI#clock#0#1000#%"_s;
    QTest::newRow("a count that is no number") << u"ARUP#0#many#%"_s;
    QTest::newRow("broken JSON") << uR"({"$header":"PR",)"_s;
}

void SessionTest::damagedFramesNeverReachTheSession()
{
    QFETCH(QString, frame);
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);
    const QSignalSpy clocks(m_player.get(), &PlayerSession::clockChanged);

    const auto packet = m_server->receive(frame);

    QVERIFY(!packet.has_value());
    QVERIFY(!packet.error().reason.isEmpty());
    // The next packet is read as if nothing had happened.
    receive(u"PR#7#0#%"_s);
    QCOMPARE(players.size(), 1);
    QCOMPARE(clocks.size(), 0);
}

void SessionTest::healthStaysInItsRange()
{
    const QSignalSpy health(m_player.get(), &PlayerSession::healthChanged);
    constexpr int value = 3;
    constexpr int tooMuch = 11;

    receive(u"HP#1#3#%"_s);
    m_player->setHealth(ao2::PenaltyBar::defense, tooMuch);

    QCOMPARE(last<ao2::PenaltyBar>(health), ao2::PenaltyBar::defense);
    QCOMPARE(last<int>(health, 1), value);
    QVERIFY(m_sent.empty());
}

void SessionTest::clocksRunByThemselves()
{
    const QSignalSpy clocks(m_player.get(), &PlayerSession::clockChanged);
    const auto start = ServerClock::Clock::now();

    receive(u"TI#0#2#0#%"_s);
    receive(u"TI#0#0#60000#%"_s);

    const auto running = last<ServerClock>(clocks, 1);
    constexpr milliseconds minute(60'000);
    QVERIFY(running.isVisible);
    QVERIFY(running.remaining(start) >= minute);
    QCOMPARE(running.remaining(start + minute * 2), milliseconds(0));

    receive(u"TI#0#1#30000#%"_s);
    const auto paused = last<ServerClock>(clocks, 1);
    QCOMPARE(paused.remaining(start + minute * 2), minute / 2);

    receive(u"TI#0#0#-1#%"_s);
    QCOMPARE(last<ServerClock>(clocks, 1).remaining(start), milliseconds(0));

    const auto changes = clocks.size();
    receive(u"TI#7#0#1000#%"_s);
    QCOMPARE(clocks.size(), changes);
}

void SessionTest::theServerMutes()
{
    const QSignalSpy muted(m_player.get(), &PlayerSession::mutedChanged);
    const int own = m_player->characterId();
    receive(u"MU#%1#%"_s.arg(own + 1));
    QCOMPARE(muted.size(), 0);
    receive(u"MU#%1#%"_s.arg(own));
    QCOMPARE(last<bool>(muted), true);
    receive(u"UM#-1#%"_s);
    QCOMPARE(last<bool>(muted), false);
}

void SessionTest::aStartedClockCountsTheTimeOnTheWay()
{
    constexpr milliseconds pingInterval(1);
    constexpr milliseconds roundTrip(200);
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    ServerSession session(hardwareId, player, pingInterval);
    const QSignalSpy clocks(player.get(), &PlayerSession::clockChanged);
    QSignalSpy sent(&session, &ServerSession::packetReady);
    session.receive({.player = {}, .packet = ao2::IDToClient()});
    sent.clear();
    QElapsedTimer sinceBeforePing;
    sinceBeforePing.start();
    QVERIFY(sent.wait());
    QTest::qSleep(static_cast<int>(roundTrip.count()));

    session.receive({.player = {}, .packet = ao2::CHECK()});
    ao2::TI start;
    constexpr int minute = 60'000;
    start.time = minute;
    session.receive({.player = {}, .packet = start});

    const auto remaining = last<ServerClock>(clocks, 1).remaining(ServerClock::Clock::now());
    QVERIFY(remaining <= milliseconds(minute) - roundTrip / 2);
    // The time on the way and since, which together are not longer than all of it.
    QVERIFY(remaining >= milliseconds(minute - sinceBeforePing.elapsed() - 1));
}

void SessionTest::onlySongsChangeTheMusic_data()
{
    QTest::addColumn<QString>("frame");
    QTest::addColumn<QStringList>("tracks");

    QTest::newRow("a song") << u"MC#Trial.opus#2#Nick#1#0#0#%"_s << QStringList{u"Trial.opus"_s};
    QTest::newRow("a song from the web") << u"MC# https://example.com/song#2#Nick#1#0#0#%"_s
                                         << QStringList{u"https://example.com/song"_s};
    QTest::newRow("a song of a few fields") << u"MC#Trial.opus#2#%"_s << QStringList{u"Trial.opus"_s};
    QTest::newRow("silence") << u"MC#~stop.mp3#2#Nick#1#0#0#%"_s << QStringList{QString()};
    QTest::newRow("someone goes to an area") << u"MC#Basement#2#%"_s << QStringList();
    QTest::newRow("ambience") << u"MC#rain.opus#-1##1#1#0#%"_s << QStringList{u"rain.opus"_s};
}

void SessionTest::onlySongsChangeTheMusic()
{
    QFETCH(QString, frame);
    QFETCH(QStringList, tracks);
    const QSignalSpy songs(m_player.get(), &PlayerSession::songChanged);

    receive(frame);

    QStringList played;
    for (const auto &song : songs) {
        played.append(song.constFirst().value<Song>().track);
    }
    QCOMPARE(played, tracks);
}

void SessionTest::aShortSongDoesNotLoop()
{
    const QSignalSpy songs(m_player.get(), &PlayerSession::songChanged);

    receive(u"MC#Trial.opus#2#%"_s);
    QVERIFY(!last<Song>(songs).loops);

    receive(u"MC#Trial.opus#2#Nick#1#0#0#%"_s);
    QVERIFY(last<Song>(songs).loops);
}

void SessionTest::aBackgroundWithAPositionClearsTheStage()
{
    const QSignalSpy backgrounds(m_player.get(), &PlayerSession::backgroundChanged);

    receive(u"BN#gs4#%"_s);
    QCOMPARE(last<AreaBackground>(backgrounds), (AreaBackground{.name = u"gs4"_s, .position = std::nullopt}));

    receive(u"BN#gs4#wit#%"_s);
    QCOMPARE(last<AreaBackground>(backgrounds), (AreaBackground{.name = u"gs4"_s, .position = u"wit"_s}));

    receive(u"BN#gs4##%"_s);
    QCOMPARE(last<AreaBackground>(backgrounds), (AreaBackground{.name = u"gs4"_s, .position = u""_s}));
}

void SessionTest::aServerCanHavePositionsOfItsOwn()
{
    const QSignalSpy positions(m_player.get(), &PlayerSession::positionForced);

    receive(u"SP#balcony#%"_s);

    QCOMPARE(last<QString>(positions), u"balcony"_s);
}

void SessionTest::aBackgroundInJsonDiffersTheSameWay()
{
    const QSignalSpy backgrounds(m_player.get(), &PlayerSession::backgroundChanged);
    const QSignalSpy testimony(m_player.get(), &PlayerSession::testimonyChanged);
    ServerProtocol json;
    receive(u"RT#testimony1#0#%"_s);
    const auto receiveJson = [this, &json](const QString &frame) {
        const auto packet = json.receive(frame);
        QVERIFY2(packet.has_value(), packet ? "" : qPrintable(packet.error().reason));
        m_session->receive(*packet);
    };

    receiveJson(uR"({"$header":"BN","background":"gs4"})"_s);
    QCOMPARE(last<AreaBackground>(backgrounds), (AreaBackground{.name = u"gs4"_s, .position = std::nullopt}));
    QCOMPARE(testimony.size(), 2);

    receiveJson(uR"({"$header":"BN","background":"gs4","position":""})"_s);
    QCOMPARE(last<AreaBackground>(backgrounds), (AreaBackground{.name = u"gs4"_s, .position = u""_s}));
    QCOMPARE(testimony.size(), 2);
}

void SessionTest::theTestimonyEndsWithTheNextAnimation_data()
{
    QTest::addColumn<QString>("frame");
    QTest::addColumn<bool>("isShown");

    QTest::newRow("cross examination") << u"RT#testimony2#0#%"_s << true;
    QTest::newRow("verdict") << u"RT#judgeruling#1#%"_s << true;
    QTest::newRow("end of the recording") << u"RT#testimony1#1#%"_s << false;
    QTest::newRow("cleared stage") << u"BN#gs4#wit#%"_s << false;
    QTest::newRow("cleared stage without a position") << u"BN#gs4##%"_s << false;
    QTest::newRow("another background") << u"BN#gs4#%"_s << false;
}

void SessionTest::theTestimonyEndsWithTheNextAnimation()
{
    QFETCH(QString, frame);
    QFETCH(bool, isShown);
    const QSignalSpy testimony(m_player.get(), &PlayerSession::testimonyChanged);
    const QSignalSpy animations(m_player.get(), &PlayerSession::animationPlayed);
    receive(u"RT#testimony1#0#%"_s);
    QVERIFY(last<bool>(testimony));

    receive(frame);

    QCOMPARE(testimony.size(), 2);
    QVERIFY(!last<bool>(testimony));
    QCOMPARE(animations.size(), isShown ? 2 : 1);
}

void SessionTest::aLoginIsRecognised_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<QString>("frame");
    QTest::addColumn<bool>("isLoggedIn");

    const QString text = u"CT#Server#Logged in as a moderator.#1#%"_s;
    QTest::newRow("by packet") << u"FL#Auth_Packet#%"_s << u"AUTH#1#%"_s << true;
    QTest::newRow("packet without the feature") << u"FL#flipping#%"_s << u"AUTH#1#%"_s << false;
    QTest::newRow("by text") << u"FL#flipping#%"_s << text << true;
    QTest::newRow("text with the feature") << u"FL#auth_packet#%"_s << text << false;
}

void SessionTest::aLoginIsRecognised()
{
    QFETCH(QString, features);
    QFETCH(QString, frame);
    QFETCH(bool, isLoggedIn);
    const QSignalSpy states(m_session.get(), &ServerSession::moderatorStateChanged);
    receive(features);

    receive(frame);

    QCOMPARE(states.size(), isLoggedIn ? 1 : 0);
}

void SessionTest::removalsSayWhy()
{
    const QSignalSpy removals(m_session.get(), &ServerSession::removed);

    receive(u"KK#Spam#%"_s);
    QCOMPARE(last<RemovalKind>(removals), RemovalKind::Kicked);
    QCOMPARE(last<QString>(removals, 1), u"Spam"_s);

    receive(u"BD#Again<num>1#%"_s);
    QCOMPARE(last<RemovalKind>(removals), RemovalKind::Banned);
    QCOMPARE(last<QString>(removals, 1), u"Again#1"_s);
}

void SessionTest::thePlayersActionsReachTheServer_data()
{
    using Action = std::function<void(PlayerSession &)>;
    QTest::addColumn<Action>("act");
    QTest::addColumn<QString>("frame");
    constexpr int number = 2;

    QTest::newRow("pick") << Action([](PlayerSession &session) { session.pickCharacter(number); })
                          << u"CC#1#2#test-id#%"_s;
    QTest::newRow("ooc") << Action([](PlayerSession &session) { session.sendOoc(u"Nick"_s, u"50% & more"_s); })
                         << u"CT#Nick#50<percent> <and> more#%"_s;
    QTest::newRow("login") << Action([](PlayerSession &session) { session.logIn({u"root"_s, u"a#b"_s}); })
                           << u"AUTH#root#a<num>b#%"_s;
    QTest::newRow("area") << Action([](PlayerSession &session) { session.goToArea(u"Basement"_s); })
                          << u"MC#Basement#-1#%"_s;
    QTest::newRow("testimony") << Action([](PlayerSession &session) {
        session.playAnimation(ao2::RTAnimation::witness_testimony, {});
    }) << u"RT#testimony1#%"_s;
    QTest::newRow("verdict") << Action([](PlayerSession &session) {
        session.playAnimation(ao2::RTAnimation::guilty, {});
    }) << u"RT#judgeruling#1#%"_s;
    QTest::newRow("health") << Action([](PlayerSession &session) {
        session.setHealth(ao2::PenaltyBar::defense, number);
    }) << u"HP#1#2#%"_s;
    QTest::newRow("add evidence") << Action([](PlayerSession &session) { session.addEvidence(knife()); })
                                  << u"PE#Knife#Bloody#knife.png#%"_s;
    QTest::newRow("edit evidence") << Action([](PlayerSession &session) { session.editEvidence(number, knife()); })
                                   << u"EE#2#Knife#Bloody#knife.png#%"_s;
    QTest::newRow("remove evidence") << Action([](PlayerSession &session) { session.removeEvidence(number); })
                                     << u"DE#2#%"_s;
}

void SessionTest::thePlayersActionsReachTheServer()
{
    QFETCH(std::function<void(PlayerSession &)>, act);
    QFETCH(QString, frame);
    receive(u"ID#1#akashi#1#%"_s);
    m_sent.clear();

    act(*m_player);

    QCOMPARE(m_sent, QStringList{frame});
}

void SessionTest::songsAreAskedForAsTheServerExpects_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<QString>("showname");
    QTest::addColumn<QString>("frame");

    QTest::newRow("old server") << u"FL#flipping#%"_s << u"Nick"_s << u"MC#a.mp3#-1#%"_s;
    QTest::newRow("with showname") << u"FL#cccc_ic_support#%"_s << u"Nick"_s << u"MC#a.mp3#-1#Nick#%"_s;
    QTest::newRow("without showname") << u"FL#cccc_ic_support#%"_s << QString() << u"MC#a.mp3#-1#%"_s;
    QTest::newRow("with effects") << u"FL#effects#%"_s << QString() << u"MC#a.mp3#-1##1#%"_s;
}

void SessionTest::songsAreAskedForAsTheServerExpects()
{
    QFETCH(QString, features);
    QFETCH(QString, showname);
    QFETCH(QString, frame);
    receive(features);

    m_player->playSong(u"a.mp3"_s, showname, {.fade_in = true});

    QCOMPARE(m_sent.back(), frame);
}

void SessionTest::aModeratorOnlyGetsAReasonWhereTheServerTakesIt()
{
    m_player->callModerator(u"spam"_s);
    QCOMPARE(m_sent.back(), u"ZZ#%"_s);

    receive(u"FL#modcall_reason#%"_s);
    m_player->callModerator(u"spam"_s);
    QCOMPARE(m_sent.back(), u"ZZ#spam#-1#%"_s);
    m_player->callModerator(u"spam"_s, 3);
    QCOMPARE(m_sent.back(), u"ZZ#spam#3#%"_s);
}

void SessionTest::aSilentServerIsGone_data()
{
    QTest::addColumn<bool>("hasAnswered");
    QTest::addColumn<int>("ends");
    QTest::newRow("it used to answer") << true << 1;
    QTest::newRow("it never answers") << false << 0;
}

void SessionTest::aSilentServerIsGone()
{
    QFETCH(bool, hasAnswered);
    QFETCH(int, ends);
    constexpr milliseconds pingInterval(5);
    constexpr milliseconds answerTime(20);
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(QThread::currentThread());
    ServerSession session(hardwareId, player, pingInterval, answerTime);
    const QSignalSpy sent(&session, &ServerSession::packetReady);
    const QSignalSpy ended(&session, &ServerSession::ended);
    session.receive({.player = {}, .packet = ao2::IDToClient()});
    QTRY_VERIFY(sent.size() > 1);
    if (hasAnswered) {
        session.receive({.player = {}, .packet = ao2::CHECK()});
    }

    // Each ping would start the time anew if it could.
    QTest::qWait(200);

    QTRY_COMPARE(ended.size(), ends);
    // The socket tells it too, later.
    session.end(u"gone"_s);
    QCOMPARE(ended.size(), 1);
}

void SessionTest::pingsCarryTheCharacter()
{
    constexpr milliseconds pingInterval(5);
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    ServerSession session(hardwareId, player, pingInterval);
    const QSignalSpy sent(&session, &ServerSession::packetReady);
    const auto lastFrame = [this, &sent] { return m_server->encode(last<OutgoingPacket>(sent)).value(); };
    session.receive({.player = {}, .packet = ao2::IDToClient()});

    QTRY_COMPARE(lastFrame(), u"CH#-1#%"_s);
    ao2::PV picked;
    constexpr int character = 4;
    picked.char_id = character;
    session.receive({.player = {}, .packet = picked});
    QTRY_COMPARE(lastFrame(), u"CH#4#%"_s);
}

void SessionTest::onlyAReloadAsksForASubtheme()
{
    const QSignalSpy wanted(m_player.get(), &PlayerSession::subthemeWanted);
    receive(u"ST#night#0#%"_s);
    receive(u"ST#night#%"_s);
    QCOMPARE(wanted.size(), 0);
    receive(u"ST#night#1#%"_s);
    QCOMPARE(last<QString>(wanted), u"night"_s);
}

void SessionTest::looksComeWithTheirMessage()
{
    receive(u"FL#message_extras#cccc_ic_support#%"_s);
    receive(u"SI#3#0#10#%"_s);
    receive(u"SC#Phoenix#Edgeworth#Maya#%"_s);
    m_sent.clear();
    receive(u"DONE#%"_s);
    QVERIFY(m_sent.contains(u"MEX###%"_s) || m_sent.contains(u"MEX#%"_s));

    const QSignalSpy messages(m_player.get(), &PlayerSession::chatMessageReceived);
    const auto message = [&messages] {
        return messages.constLast().constFirst().value<std::shared_ptr<const ao::courtroom::ChatMessage>>();
    };
    const QString ms = u"MS#1#-#Maya#happy#  \\c1Look#wit#1#0#2#0#0#0#0#0#0#Maya#0^1#Phoenix#normal#0#0#0#0#%"_s;
    receive(u"MEX#tint=ff8800;opacity=80#0.4.shake#scale=50#%"_s);
    receive(ms);
    QCOMPARE(message()->look.tint, QColor(0xff, 0x88, 0));
    QCOMPARE(message()->look.opacity, 80);
    QVERIFY(message()->partner);
    QCOMPARE(message()->partner->look.scale, 50);
    QCOMPARE(message()->letterEffects,
             (QList<ao::look::EffectRange>{{.start = 2, .length = 4, .effect = ao::look::LetterEffect::Shake}}));
    const auto plain = ao::courtroom::withoutStyles(*message());
    QVERIFY(plain->look.isUsual() && plain->partner->look.isUsual() && plain->letterEffects.isEmpty());
    QCOMPARE(plain->text, message()->text);
    // It is gone with the next one, and with any other packet in between.
    receive(ms);
    QVERIFY(message()->look.isUsual() && message()->letterEffects.isEmpty());
    receive(u"MEX#tint=ff8800###%"_s);
    receive(u"HP#1#4#%"_s);
    receive(ms);
    QCOMPARE(messages.size(), 3);
    QVERIFY(message()->look.isUsual());
}

void SessionTest::looksAreOnlySentWhereTheyAreKnown()
{
    ao::courtroom::OutgoingChatMessage message;
    message.text = u" Hey"_s;
    message.look.isMirrored = true;
    message.letterEffects = {{.start = 0, .length = 4, .effect = ao::look::LetterEffect::Wave}};
    receive(u"FL#flipping#%"_s);
    m_sent.clear();
    m_player->sendChatMessage(message);
    QCOMPARE(m_sent.size(), 1);

    receive(u"FL#message_extras#%"_s);
    m_sent.clear();
    m_player->sendChatMessage(message);
    QCOMPARE(m_sent.size(), 2);
    QCOMPARE(m_sent.constFirst(), u"MEX#mirror#0.3.wave#%"_s);
    QVERIFY(m_sent.constLast().startsWith(u"MS#"));
    // Nothing to say.
    m_sent.clear();
    message.look = {};
    message.letterEffects.clear();
    m_player->sendChatMessage(message);
    QCOMPARE(m_sent.size(), 1);
}

void SessionTest::commandsHaveTheirOwnPacket()
{
    m_player->sendOoc(u"Nick"_s, u"/ban 3"_s);
    QCOMPARE(m_sent.constLast(), u"CT#Nick#/ban 3#%"_s);

    receive(u"FL#command_packets#%"_s);
    receive(u"DONE#%"_s);
    QVERIFY(m_sent.contains(u"CML#%"_s));
    const QSignalSpy lists(m_player.get(), &PlayerSession::commandsChanged);
    receive(uR"(CML#{"name":"ban"}#{"name":"50<percent>"}#%)"_s);
    QCOMPARE(lists.size(), 1);
    QCOMPARE(lists.constFirst().constFirst().value<ao::courtroom::CommandList>().all().size(), 2);

    m_player->sendOoc(u"Nick"_s, u"/ban 3 1d being rude"_s);
    QCOMPARE(m_sent.constLast(), u"CMD#Nick#ban#3#1d#being#rude#%"_s);
    // It can be a password.
    m_player->sendOoc(u"Nick"_s, u"/my  pass "_s);
    QCOMPARE(m_sent.constLast(), u"CMD#Nick#my##pass##%"_s);
    m_player->sendOoc(u"Nick"_s, u"/"_s);
    QCOMPARE(m_sent.constLast(), u"CT#Nick#/#%"_s);
}

void SessionTest::settingsComeInPages()
{
    receive(u"FL#settings_list#%"_s);
    receive(u"DONE#%"_s);
    QVERIFY(m_sent.contains(u"STL##%"_s));
    const QSignalSpy lists(m_player.get(), &PlayerSession::serverSettingsChanged);
    const auto last = [&lists] { return lists.constLast().constFirst().value<QList<ao::courtroom::SettingPage>>(); };
    // Nobody asked for it.
    receive(uR"(STL#server#{"name":"motd"}#%)"_s);
    QCOMPARE(lists.size(), 0);

    receive(uR"(STL##{"page":"area","title":"Area"}#%)"_s);
    QCOMPARE(m_sent.constLast(), u"STL#area#%"_s);
    receive(uR"(STL#area#{"name":"status"}#{"name":"lock"}#%)"_s);
    QCOMPARE(last().constFirst().settings.size(), 2);

    // More pages after a login. Those that are known stay.
    m_sent.clear();
    receive(uR"(STL##{"page":"area","title":"Area"}#{"page":"server","title":"Server"}#%)"_s);
    QCOMPARE(m_sent, QStringList{u"STL#server#%"_s});
    QCOMPARE(last().constFirst().settings.size(), 2);
    receive(u"STL#area#%"_s);
    QVERIFY(last().constFirst().settings.isEmpty());
}

void SessionTest::pairGroupsAreRead()
{
    receive(u"SI#3#0#10#%"_s);
    receive(u"SC#Phoenix#Edgeworth#Maya#%"_s);
    using ao::courtroom::PairGroup;
    using ao::courtroom::PairInvitation;
    using ao::courtroom::PairLayout;
    receive(u"DONE#%"_s);
    QVERIFY(!m_sent.contains(u"PG#%"_s));
    receive(u"FL#pair_groups#cccc_ic_support#%"_s);
    receive(u"DONE#%"_s);
    QVERIFY(m_sent.contains(u"PG#%"_s));

    const QSignalSpy groups(m_player.get(), &PlayerSession::pairGroupChanged);
    receive(uR"(PG#wide#3#7#Defence#{"uid":3}#{"uid":7,"pending":true}#{"uid":8,"x":20,"y":-5,"flip":true}#%)"_s);
    const PairGroup group{.layout = PairLayout::Wide,
                          .admin = 3,
                          .focus = 7,
                          .name = u"Defence"_s,
                          .members
                          = {{.number = 3, .isInvited = false},
                             {.number = 7, .isInvited = true},
                             {.number = 8, .isInvited = false, .offset = {.x = 20, .y = -5}, .isFlipped = true}}};
    QCOMPARE(groups.constLast().constFirst().value<PairGroup>(), group);
    receive(u"PG##-1#-1##%"_s);
    QVERIFY(groups.constLast().constFirst().value<PairGroup>().members.isEmpty());

    const QSignalSpy invitations(m_player.get(), &PlayerSession::pairInvitationChanged);
    const auto invitation
        = [&invitations] { return invitations.constLast().constFirst().value<std::optional<PairInvitation>>(); };
    receive(u"PGI#3#Anna#commentary#2#60#Defence#%"_s);
    QCOMPARE(invitation()->name, u"Anna"_s);
    QCOMPARE(invitation()->group, u"Defence"_s);
    QCOMPARE(invitation()->layout, PairLayout::Commentary);
    QCOMPARE(invitation()->time, std::chrono::seconds(60));
    receive(u"PGI#-1###0#0##%"_s);
    QVERIFY(!invitation());

    // It belongs to the message right behind it, with or without a style in between.
    const QSignalSpy messages(m_player.get(), &PlayerSession::chatMessageReceived);
    const auto scene
        = [&messages] { return messages.constLast().constFirst().value<std::shared_ptr<const ChatMessage>>()->group; };
    const QString message = u"MS#1#-#Phoenix#normal#Hi#def#0#0#0#0#0#0#0#0#0#%"_s;
    receive(
        uR"(PGS#follow#3#3#{"uid":7,"name":"Maya","emote":"happy","pos":"pro","x":20,"y":-5,"flip":true,"look":"mirror"}#{"uid":3}#{"uid":9,"name":"Ema","emote":"calm"}#%)"_s);
    receive(u"MEX#mirror###%"_s);
    receive(message);
    QCOMPARE(scene()->layout, PairLayout::Follow);
    QCOMPARE(scene()->inFront, 1);
    QCOMPARE(scene()->figures.size(), 2);
    QCOMPARE(scene()->figures.at(0).folder, u"Maya"_s);
    QCOMPARE(scene()->figures.at(0).offset.x, 20);
    QVERIFY(scene()->figures.at(0).isFlipped);
    QVERIFY(!scene()->isComment());
    receive(message);
    QVERIFY(!scene());
}

void SessionTest::badPairGroupsDoNoHarm()
{
    receive(u"SI#3#0#10#%"_s);
    receive(u"SC#Phoenix#Edgeworth#Maya#%"_s);
    const QStringList parts{u"{}"_s,
                            u"{"_s,
                            uR"({"uid":"x"})"_s,
                            uR"({"uid":-5,"name":"a","emote":"b"})"_s,
                            uR"([1,2])"_s,
                            u""_s,
                            uR"({"uid":1e99})"_s,
                            uR"({"uid":2,"name":[],"emote":{},"x":1e300})"_s,
                            u"null"_s,
                            u"\0"_s,
                            uR"({"uid":3,"name":"a","emote":"b","x":999999,"look":7})"_s};
    const QSignalSpy groups(m_player.get(), &PlayerSession::pairGroupChanged);
    const QSignalSpy messages(m_player.get(), &PlayerSession::chatMessageReceived);
    QRandomGenerator random(1);
    constexpr int rounds = 300;
    constexpr int mostParts = 60;
    for (int i = 0; i < rounds; ++i) {
        QStringList members;
        for (int count = random.bounded(mostParts); count > 0; --count) {
            members.append(parts.at(random.bounded(parts.size())));
        }
        const QString rest = members.join(u'#') + u"#%"_s;
        receive(u"PG#nonsense#-7#-3##"_s + rest);
        receive(u"PGI#-9##wide#-1#99999999##%"_s);
        receive(u"PGS#nonsense#3#3#"_s + rest);
        receive(u"MS#1#-#Phoenix#normal#Hi#def#0#0#0#0#0#0#0#0#0#%"_s);
    }
    for (const auto &group : groups) {
        QVERIFY(group.constFirst().value<ao::courtroom::PairGroup>().members.size() <= 16);
    }
    for (const auto &message : messages) {
        const auto scene = message.constFirst().value<std::shared_ptr<const ChatMessage>>()->group;
        if (scene) {
            QVERIFY(scene->figures.size() <= 16);
        }
    }
}

void SessionTest::itWorksOnAnotherThread()
{
    QThread thread;
    auto *session = new ServerSession(hardwareId, PlayerSession::create(&thread));
    session->moveToThread(&thread);
    connect(&thread, &QThread::finished, session, &QObject::deleteLater);
    connect(this, &SessionTest::packetArrived, session, &ServerSession::receive, Qt::QueuedConnection);
    QThread *receivedOn = nullptr;
    connect(
        session, &ServerSession::packetReady, &thread, [&receivedOn] { receivedOn = QThread::currentThread(); },
        Qt::DirectConnection);
    QSignalSpy sent(session, &ServerSession::packetReady);
    thread.start();

    Q_EMIT packetArrived({.player = {}, .packet = ao2::decryptor()});

    QVERIFY(sent.wait());
    thread.quit();
    QVERIFY(thread.wait());
    QCOMPARE(receivedOn, &thread);
}

QTEST_GUILESS_MAIN(SessionTest)
#include "tst_session.moc"
