#include "courtroom/serversession.h"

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

constexpr auto hardwareId = "test-id";

template<typename Value> Value last(const QSignalSpy &spy, qsizetype argument = 0)
{
    return spy.constLast().at(argument).value<Value>();
}

aolib::LEEvidenceItem knife()
{
    return {.name = "Knife", .description = "Bloody", .image = "knife.png"};
}

template<typename Item> std::vector<std::string> namesOf(const QList<Item> &items)
{
    std::vector<std::string> names;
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
    void playersComeChangeAndLeave();
    void healthStaysInItsRange();
    void clocksRunByThemselves();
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
    void itWorksOnAnotherThread();

Q_SIGNALS:
    void packetArrived(const ao::protocol::ReceivedPacket &packet);

private:
    void receive(const std::string &frame);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_player;
    std::unique_ptr<ServerSession> m_session;
    std::vector<std::string> m_sent;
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

void SessionTest::receive(const std::string &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet.has_value() ? "" : packet.error().reason.c_str());
    m_session->receive(*packet);
}

void SessionTest::joiningAsksForOnePartAfterTheOther()
{
    const QSignalSpy address(m_session.get(), &ServerSession::assetAddressChanged);
    const QSignalSpy characters(m_session.get(), &ServerSession::charactersChanged);
    const QSignalSpy ready(m_player.get(), &PlayerSession::ready);

    receive("decryptor#34#%");
    receive("ID#1#tsuserver3#1#%");
    receive("PN#5#100#%");
    receive("FL#yellowtext#flipping#cccc_ic_support#%");
    receive("ASS#http%3A%2F%2Fcdn.example.com%2Fbase%2F#%");
    receive("SI#3#0#10#%");
    // Someone else joins in the meantime, which must not start everything again.
    receive("PN#6#100#%");
    receive("SC#Phoenix&Ace Attorney#Edgeworth#Maya#%");
    receive("SM#Basement#==Songs==#Trial.mp3#%");
    QCOMPARE(ready.size(), 0);
    receive("DONE#%");

    const std::vector<std::string> expected{
        "HI#test-id#%", "ID#AsyncAO#2.11.0-asyncao#%", "askchaa#%", "RC#%", "RM#%", "RD#%",
    };
    QCOMPARE(m_sent, expected);
    QCOMPARE(last<std::string>(address), "http://cdn.example.com/base/");
    QCOMPARE(namesOf(last<QList<Character>>(characters)), (std::vector<std::string>{"Phoenix", "Edgeworth", "Maya"}));
    QCOMPARE(last<QList<Character>>(characters).constFirst().description, "Ace Attorney");
    QCOMPARE(ready.size(), 1);
}

void SessionTest::charactersBecomeTaken()
{
    const QSignalSpy taken(m_player.get(), &PlayerSession::takenCharactersChanged);

    receive("CharsCheck#-1#0#-1#%");

    QCOMPARE(last<QList<bool>>(taken), (QList<bool>{true, false, true}));
}

void SessionTest::theListIsSplitIntoAreasAndMusic_data()
{
    using Names = std::vector<std::string>;
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<Names>("areas");
    QTest::addColumn<Names>("music");

    QTest::newRow("a heading belongs to the music")
        << std::string("SM#Basement#Court#==Songs==#a.opus#b.MP3#%") << Names{"Basement", "Court"}
        << Names{"==Songs==", "a.opus", "b.MP3"};
    QTest::newRow("only areas") << std::string("SM#One#Two#%") << Names{"One", "Two"} << Names{};
    QTest::newRow("only songs") << std::string("SM#a.mp3#b.ogg#%") << Names{} << Names{"a.mp3", "b.ogg"};
    QTest::newRow("only the last heading moves")
        << std::string("SM#Court#==A==#==B==#a.wav#%") << Names{"Court", "==A=="} << Names{"==B==", "a.wav"};
}

void SessionTest::theListIsSplitIntoAreasAndMusic()
{
    QFETCH(std::string, frame);
    QFETCH(std::vector<std::string>, areas);
    QFETCH(std::vector<std::string>, music);
    const QSignalSpy areaSpy(m_player.get(), &PlayerSession::areasChanged);
    const QSignalSpy musicSpy(m_player.get(), &PlayerSession::musicListChanged);

    receive(frame);

    QCOMPARE(namesOf(last<QList<Area>>(areaSpy)), areas);
    const auto songs = last<QList<std::string>>(musicSpy);
    QCOMPARE(std::vector<std::string>(songs.begin(), songs.end()), music);
}

void SessionTest::areasAreUpdatedOneColumnAtATime()
{
    const QSignalSpy areas(m_player.get(), &PlayerSession::areasChanged);
    receive("FA#Lobby#Court#%");
    QVERIFY(!last<QList<Area>>(areas).constFirst().playerCount.has_value());

    receive("ARUP#0#5#2#9#%");
    receive("ARUP#1#IDLE#CASING#%");
    receive("ARUP#2#FREE#Judy#%");
    receive("ARUP#3#FREE#LOCKED#%");

    const auto list = last<QList<Area>>(areas);
    QCOMPARE(list.size(), 2);
    const Area court{.name = "Court", .playerCount = 2, .status = "CASING", .caseManager = "Judy", .lock = "LOCKED"};
    QCOMPARE(list.constLast(), court);

    receive("FA#Lobby#%");
    QVERIFY(!last<QList<Area>>(areas).constFirst().playerCount.has_value());
}

void SessionTest::playersComeChangeAndLeave()
{
    const QSignalSpy players(m_session.get(), &ServerSession::playersChanged);
    constexpr int first = 7;
    constexpr int second = 9;
    constexpr int area = 3;

    receive("PR#7#0#%");
    receive("PU#7#0#Alice#%");
    receive("PU#7#1#Phoenix#%");
    receive("PU#7#2#Nick Wright#%");
    receive("PU#7#3#3#%");
    receive("PU#7#4#a1b2c3#%");
    // Some servers describe a player before they add them.
    receive("PU#9#1#Edgeworth#%");
    receive("PR#9#0#%");

    const auto list = last<QList<Player>>(players);
    QCOMPARE(list.size(), 2);
    const Player alice{.id = first,
                       .oocName = "Alice",
                       .character = "Phoenix",
                       .showname = "Nick Wright",
                       .areaId = area,
                       .ipid = "a1b2c3"};
    QCOMPARE(list.constFirst(), alice);

    receive("PR#7#1#%");
    QCOMPARE(last<QList<Player>>(players).size(), 1);
    QCOMPARE(last<QList<Player>>(players).constFirst().id, second);
}

void SessionTest::healthStaysInItsRange()
{
    const QSignalSpy health(m_player.get(), &PlayerSession::healthChanged);
    constexpr int value = 3;
    constexpr int tooMuch = 11;

    receive("HP#1#3#%");
    m_player->setHealth(aolib::PenaltyBar::defense, tooMuch);

    QCOMPARE(last<aolib::PenaltyBar>(health), aolib::PenaltyBar::defense);
    QCOMPARE(last<int>(health, 1), value);
    QVERIFY(m_sent.empty());
}

void SessionTest::clocksRunByThemselves()
{
    const QSignalSpy clocks(m_player.get(), &PlayerSession::clockChanged);
    const auto start = ServerClock::Clock::now();

    receive("TI#0#2#0#%");
    receive("TI#0#0#60000#%");

    const auto running = last<ServerClock>(clocks, 1);
    constexpr milliseconds minute(60'000);
    QVERIFY(running.isVisible);
    QVERIFY(running.remaining(start) >= minute);
    QCOMPARE(running.remaining(start + minute * 2), milliseconds(0));

    receive("TI#0#1#30000#%");
    const auto paused = last<ServerClock>(clocks, 1);
    QCOMPARE(paused.remaining(start + minute * 2), minute / 2);

    receive("TI#0#0#-1#%");
    QCOMPARE(last<ServerClock>(clocks, 1).remaining(start), milliseconds(0));

    const auto changes = clocks.size();
    receive("TI#7#0#1000#%");
    QCOMPARE(clocks.size(), changes);
}

void SessionTest::aStartedClockCountsTheTimeOnTheWay()
{
    constexpr milliseconds pingInterval(1);
    constexpr milliseconds roundTrip(200);
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    ServerSession session(hardwareId, player, pingInterval);
    const QSignalSpy clocks(player.get(), &PlayerSession::clockChanged);
    QSignalSpy sent(&session, &ServerSession::packetReady);
    session.receive({.player = {}, .packet = aolib::IDToClient()});
    sent.clear();
    QVERIFY(sent.wait());
    QTest::qSleep(static_cast<int>(roundTrip.count()));

    session.receive({.player = {}, .packet = aolib::CHECK()});
    aolib::TI start;
    constexpr int minute = 60'000;
    start.time = minute;
    session.receive({.player = {}, .packet = start});

    const auto remaining = last<ServerClock>(clocks, 1).remaining(ServerClock::Clock::now());
    QVERIFY(remaining <= milliseconds(minute) - roundTrip / 2);
    QVERIFY(remaining > milliseconds(minute) - roundTrip * 2);
}

void SessionTest::onlySongsChangeTheMusic_data()
{
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<QStringList>("tracks");

    QTest::newRow("a song") << std::string("MC#Trial.opus#2#Nick#1#0#0#%") << QStringList{u"Trial.opus"_s};
    QTest::newRow("a song from the web") << std::string("MC# https://example.com/song#2#Nick#1#0#0#%")
                                         << QStringList{u"https://example.com/song"_s};
    QTest::newRow("a song of a few fields") << std::string("MC#Trial.opus#2#%") << QStringList{u"Trial.opus"_s};
    QTest::newRow("silence") << std::string("MC#~stop.mp3#2#Nick#1#0#0#%") << QStringList{QString()};
    QTest::newRow("someone goes to an area") << std::string("MC#Basement#2#%") << QStringList();
    QTest::newRow("ambience") << std::string("MC#rain.opus#-1##1#1#0#%") << QStringList();
}

void SessionTest::onlySongsChangeTheMusic()
{
    QFETCH(std::string, frame);
    QFETCH(QStringList, tracks);
    const QSignalSpy songs(m_player.get(), &PlayerSession::songChanged);

    receive(frame);

    QStringList played;
    for (const auto &song : songs) {
        played.append(QString::fromStdString(song.constFirst().value<Song>().track));
    }
    QCOMPARE(played, tracks);
}

void SessionTest::aShortSongDoesNotLoop()
{
    const QSignalSpy songs(m_player.get(), &PlayerSession::songChanged);

    receive("MC#Trial.opus#2#%");
    QVERIFY(!last<Song>(songs).loops);

    receive("MC#Trial.opus#2#Nick#1#0#0#%");
    QVERIFY(last<Song>(songs).loops);
}

void SessionTest::aBackgroundWithAPositionClearsTheStage()
{
    const QSignalSpy backgrounds(m_player.get(), &PlayerSession::backgroundChanged);

    receive("BN#gs4#%");
    QCOMPARE(last<Background>(backgrounds), (Background{.name = "gs4", .position = std::nullopt}));

    receive("BN#gs4#wit#%");
    QCOMPARE(last<Background>(backgrounds), (Background{.name = "gs4", .position = "wit"}));

    receive("BN#gs4##%");
    QCOMPARE(last<Background>(backgrounds), (Background{.name = "gs4", .position = ""}));
}

void SessionTest::aServerCanHavePositionsOfItsOwn()
{
    const QSignalSpy positions(m_player.get(), &PlayerSession::positionForced);

    receive("SP#balcony#%");

    QCOMPARE(last<std::string>(positions), std::string("balcony"));
}

void SessionTest::aBackgroundInJsonDiffersTheSameWay()
{
    const QSignalSpy backgrounds(m_player.get(), &PlayerSession::backgroundChanged);
    const QSignalSpy testimony(m_player.get(), &PlayerSession::testimonyChanged);
    ServerProtocol json;
    receive("RT#testimony1#0#%");
    const auto receiveJson = [this, &json](const std::string &frame) {
        const auto packet = json.receive(frame);
        QVERIFY2(packet.has_value(), packet.has_value() ? "" : packet.error().reason.c_str());
        m_session->receive(*packet);
    };

    receiveJson(R"({"$header":"BN","background":"gs4"})");
    QCOMPARE(last<Background>(backgrounds), (Background{.name = "gs4", .position = std::nullopt}));
    QCOMPARE(testimony.size(), 1);

    receiveJson(R"({"$header":"BN","background":"gs4","position":""})");
    QCOMPARE(last<Background>(backgrounds), (Background{.name = "gs4", .position = ""}));
    QCOMPARE(testimony.size(), 2);
}

void SessionTest::theTestimonyEndsWithTheNextAnimation_data()
{
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<bool>("isShown");

    QTest::newRow("cross examination") << std::string("RT#testimony2#0#%") << true;
    QTest::newRow("verdict") << std::string("RT#judgeruling#1#%") << true;
    QTest::newRow("end of the recording") << std::string("RT#testimony1#1#%") << false;
    QTest::newRow("cleared stage") << std::string("BN#gs4#wit#%") << false;
    QTest::newRow("cleared stage without a position") << std::string("BN#gs4##%") << false;
}

void SessionTest::theTestimonyEndsWithTheNextAnimation()
{
    QFETCH(std::string, frame);
    QFETCH(bool, isShown);
    const QSignalSpy testimony(m_player.get(), &PlayerSession::testimonyChanged);
    const QSignalSpy animations(m_player.get(), &PlayerSession::animationPlayed);
    receive("RT#testimony1#0#%");
    QVERIFY(last<bool>(testimony));

    receive(frame);

    QCOMPARE(testimony.size(), 2);
    QVERIFY(!last<bool>(testimony));
    QCOMPARE(animations.size(), isShown ? 2 : 1);
}

void SessionTest::aLoginIsRecognised_data()
{
    QTest::addColumn<std::string>("features");
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<bool>("isLoggedIn");

    const std::string text = "CT#Server#Logged in as a moderator.#1#%";
    QTest::newRow("by packet") << std::string("FL#Auth_Packet#%") << std::string("AUTH#1#%") << true;
    QTest::newRow("packet without the feature") << std::string("FL#flipping#%") << std::string("AUTH#1#%") << false;
    QTest::newRow("by text") << std::string("FL#flipping#%") << text << true;
    QTest::newRow("text with the feature") << std::string("FL#auth_packet#%") << text << false;
}

void SessionTest::aLoginIsRecognised()
{
    QFETCH(std::string, features);
    QFETCH(std::string, frame);
    QFETCH(bool, isLoggedIn);
    const QSignalSpy states(m_session.get(), &ServerSession::moderatorStateChanged);
    receive(features);

    receive(frame);

    QCOMPARE(states.size(), isLoggedIn ? 1 : 0);
}

void SessionTest::removalsSayWhy()
{
    const QSignalSpy removals(m_session.get(), &ServerSession::removed);

    receive("KK#Spam#%");
    QCOMPARE(last<RemovalKind>(removals), RemovalKind::Kicked);
    QCOMPARE(last<std::string>(removals, 1), "Spam");

    receive("BD#Again<num>1#%");
    QCOMPARE(last<RemovalKind>(removals), RemovalKind::Banned);
    QCOMPARE(last<std::string>(removals, 1), "Again#1");
}

void SessionTest::thePlayersActionsReachTheServer_data()
{
    using Action = std::function<void(PlayerSession &)>;
    QTest::addColumn<Action>("act");
    QTest::addColumn<std::string>("frame");
    constexpr int number = 2;

    QTest::newRow("pick") << Action([](PlayerSession &session) { session.pickCharacter(number); })
                          << std::string("CC#1#2#test-id#%");
    QTest::newRow("ooc") << Action([](PlayerSession &session) { session.sendOoc("Nick", "50% & more"); })
                         << std::string("CT#Nick#50<percent> <and> more#%");
    QTest::newRow("area") << Action([](PlayerSession &session) { session.goToArea("Basement"); })
                          << std::string("MC#Basement#-1#%");
    QTest::newRow("testimony") << Action([](PlayerSession &session) {
        session.playAnimation(aolib::RTAnimation::witness_testimony, {});
    }) << std::string("RT#testimony1#%");
    QTest::newRow("verdict") << Action([](PlayerSession &session) {
        session.playAnimation(aolib::RTAnimation::guilty, {});
    }) << std::string("RT#judgeruling#1#%");
    QTest::newRow("health") << Action([](PlayerSession &session) {
        session.setHealth(aolib::PenaltyBar::defense, number);
    }) << std::string("HP#1#2#%");
    QTest::newRow("add evidence") << Action([](PlayerSession &session) { session.addEvidence(knife()); })
                                  << std::string("PE#Knife#Bloody#knife.png#%");
    QTest::newRow("edit evidence") << Action([](PlayerSession &session) { session.editEvidence(number, knife()); })
                                   << std::string("EE#2#Knife#Bloody#knife.png#%");
    QTest::newRow("remove evidence") << Action([](PlayerSession &session) { session.removeEvidence(number); })
                                     << std::string("DE#2#%");
}

void SessionTest::thePlayersActionsReachTheServer()
{
    QFETCH(std::function<void(PlayerSession &)>, act);
    QFETCH(std::string, frame);
    receive("ID#1#akashi#1#%");
    m_sent.clear();

    act(*m_player);

    QCOMPARE(m_sent, std::vector<std::string>{frame});
}

void SessionTest::songsAreAskedForAsTheServerExpects_data()
{
    QTest::addColumn<std::string>("features");
    QTest::addColumn<std::string>("showname");
    QTest::addColumn<std::string>("frame");

    QTest::newRow("old server") << std::string("FL#flipping#%") << std::string("Nick") << std::string("MC#a.mp3#-1#%");
    QTest::newRow("with showname") << std::string("FL#cccc_ic_support#%") << std::string("Nick")
                                   << std::string("MC#a.mp3#-1#Nick#%");
    QTest::newRow("without showname") << std::string("FL#cccc_ic_support#%") << std::string()
                                      << std::string("MC#a.mp3#-1#%");
    QTest::newRow("with effects") << std::string("FL#effects#%") << std::string() << std::string("MC#a.mp3#-1##1#%");
}

void SessionTest::songsAreAskedForAsTheServerExpects()
{
    QFETCH(std::string, features);
    QFETCH(std::string, showname);
    QFETCH(std::string, frame);
    receive(features);

    m_player->playSong("a.mp3", showname, {.fade_in = true});

    QCOMPARE(m_sent.back(), frame);
}

void SessionTest::aModeratorOnlyGetsAReasonWhereTheServerTakesIt()
{
    m_player->callModerator("spam");
    QCOMPARE(m_sent.back(), "ZZ#%");

    receive("FL#modcall_reason#%");
    m_player->callModerator("spam");
    QCOMPARE(m_sent.back(), "ZZ#spam#-1#%");
}

void SessionTest::pingsCarryTheCharacter()
{
    constexpr milliseconds pingInterval(5);
    const std::shared_ptr<PlayerSession> player = PlayerSession::create(thread());
    ServerSession session(hardwareId, player, pingInterval);
    const QSignalSpy sent(&session, &ServerSession::packetReady);
    const auto lastFrame = [this, &sent] { return m_server->encode(last<OutgoingPacket>(sent)).value(); };
    session.receive({.player = {}, .packet = aolib::IDToClient()});

    QTRY_COMPARE(lastFrame(), "CH#-1#%");
    aolib::PV picked;
    constexpr int character = 4;
    picked.char_id = character;
    session.receive({.player = {}, .packet = picked});
    QTRY_COMPARE(lastFrame(), "CH#4#%");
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

    Q_EMIT packetArrived({.player = {}, .packet = aolib::decryptor()});

    QVERIFY(sent.wait());
    thread.quit();
    QVERIFY(thread.wait());
    QCOMPARE(receivedOn, &thread);
}

QTEST_GUILESS_MAIN(SessionTest)
#include "tst_session.moc"
