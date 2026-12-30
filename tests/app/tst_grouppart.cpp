// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "ui/elementitem.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

namespace {

const QString withGroups = u"cccc_ic_support#flipping#effects#y_offset#pair_groups#pair_follow#pair_commentary"_s;
constexpr auto mainScene = R"(PGS#commentary#1#1#{"uid":1}#{"uid":5,"name":"Maya","emote":"happy","pos":"wit"}#%)";
constexpr auto commentScene = R"(PGS#commentary#1#5#{"uid":1,"name":"Phoenix","emote":"normal"}#{"uid":5}#%)";

} // namespace

// The pair group of the player in the pairing panel, the invitation to one, and the corner for comments. The player is
// number 1 on the server.
class GroupPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void anInvitationCanBeAnswered();
    void anInvitationRunsOut();
    void theAdminDecides();
    void theAdminNamesTheGroup();
    void theFirstInvitationHasTheName();
    void theOthersAreToldWhereThePlayerStands();
    void thePreviewShowsWhereTheOthersStand();
    void aMoveInThePreviewLeavesTheStageAlone();
    void othersOnlyWatch();
    void onlyTheWaysOfTheServerAreOffered();
    void playersAreInvitedFromTheList();
    void thePairPanelListsThePlayersHere();
    void aPairSaysWhoIsInFront();
    void aServerWithoutGroupsHasPairsAsBefore();
    void aCommentatorComesIn();
    void aCommentDoesNotCoverTheSpeaker();
    void everyGroupCanBeACommentary();

private:
    void openPanel(const QString &panel, const QString &features = withGroups);
    void say(const QString &scene, const QString &who, const QString &text);
    // The places that the server was told, in order.
    [[nodiscard]] QStringList places() const;
    // The last command of the player.
    [[nodiscard]] QString command() const;
    [[nodiscard]] bool isShown(const QString &id)
    {
        m_screen->ensurePolished();
        return m_screen->item(id) != nullptr;
    }
};

void GroupPartTest::openPanel(const QString &panel, const QString &features)
{
    enter(features);
    m_web->serve(u"/base/characters/maya/(a)happy.png"_s, ao::app::stubs::picture(Qt::red));
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    send(u"PR#1#0#%"_s);
    send(u"PU#1#0#Nick#%"_s);
    send(u"PR#5#0#%"_s);
    send(u"PU#5#0#Anna#%"_s);
    send(u"PU#1#3#0#%"_s);
    send(u"PU#5#3#0#%"_s);
    QTRY_COMPARE(m_room->players().size(), 2);
    m_places->put(panel, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(panel);
    m_screen->ensurePolished();
}

QString GroupPartTest::command() const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        const QStringList parts = m_received->at(i).constFirst().toString().split(u'#');
        if (parts.constFirst() == u"CT") {
            return parts.value(2);
        }
    }
    return {};
}

void GroupPartTest::say(const QString &scene, const QString &who, const QString &text)
{
    send(scene);
    const bool isMaya = who == u"Maya";
    send(u"MS#1#-#%1#%2#%3#%5#0#0#%4#0#0#0#0#0#0##-1###0&0#0#0#0#0#0####0###%"_s.arg(
        who, isMaya ? u"happy"_s : u"normal"_s, text, isMaya ? u"1"_s : u"0"_s, isMaya ? u"pro"_s : u"def"_s));
}

void GroupPartTest::anInvitationCanBeAnswered()
{
    openPanel(u"pairing"_s);
    QTRY_VERIFY(std::ranges::any_of(*m_received, [](const auto &frame) { return frame.constFirst() == u"PG#%"_s; }));
    const QSignalSpy calls(m_courtroom.get(), &ao::app::Courtroom::playerCalled);
    QVERIFY(!isShown(u"pair-invitation"_s));
    send(u"PGI#5#Anna#commentary#2#60##%"_s);
    QTRY_COMPARE(text(u"invitation"_s), u"Anna"_s);
    QCOMPARE(calls.size(), 1);
    QCOMPARE(text(u"invitation.members"_s), u"2"_s);
    QVERIFY(text(u"invitation.seconds"_s).toInt() > 50);
    click(u"pair-decline"_s);
    QTRY_COMPARE(command(), u"/deny"_s);
    click(u"pair-accept"_s);
    QTRY_COMPARE(command(), u"/accept"_s);
    // The group is the answer.
    send(uR"(PG#commentary#5#5##{"uid":5}#{"uid":1}#%)"_s);
    QTRY_VERIFY(text(u"invitation"_s).isEmpty());
    QVERIFY(isShown(u"pair-group"_s));
}

void GroupPartTest::anInvitationRunsOut()
{
    openPanel(u"pairing"_s);
    send(u"PGI#5#Anna#together#1#1##%"_s);
    QTRY_COMPARE(text(u"invitation"_s), u"Anna"_s);
    QTRY_VERIFY(text(u"invitation"_s).isEmpty());
    send(u"PGI#5#Anna#together#1#60##%"_s);
    QTRY_COMPARE(text(u"invitation"_s), u"Anna"_s);
    send(u"PGI#-1###0#0##%"_s);
    QTRY_VERIFY(text(u"invitation"_s).isEmpty());
}

void GroupPartTest::theAdminDecides()
{
    openPanel(u"pairing"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#{"uid":9,"pending":true}#{"uid":8}#%)"_s);
    QTRY_VERIFY(isShown(u"member-9"_s));
    const auto members = m_page->model().lists.value(u"group"_s);
    QCOMPARE(members.at(1).value(u"name"_s), u"Anna"_s);
    QVERIFY(!members.at(2).value(u"invited"_s).isEmpty());
    click(u"member-up-5"_s);
    QTRY_COMPARE(command(), u"/pairorder 5 up"_s);
    click(u"member-down-1"_s);
    QTRY_COMPARE(command(), u"/pairorder 1 down"_s);
    click(u"pair-commentary"_s);
    QTRY_COMPARE(command(), u"/pairlayout commentary"_s);
    click(u"member-remove-9"_s);
    QTRY_COMPARE(command(), u"/pairremove 9"_s);
    send(uR"(PG#commentary#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(isShown(u"member-focus-5"_s));
    click(u"member-focus-5"_s);
    QTRY_COMPARE(command(), u"/pairfocus 5"_s);
    click(u"pair-leave"_s);
    QTRY_COMPARE(command(), u"/leavegroup"_s);
    send(u"PG##-1#-1##%"_s);
    QTRY_VERIFY(!isShown(u"pair-group"_s));
    QVERIFY(isShown(u"pairing-search"_s));
}

void GroupPartTest::theAdminNamesTheGroup()
{
    openPanel(u"pairing"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(isShown(u"pair-name"_s));
    QVERIFY(!isShown(u"pair-rename"_s));
    click(u"pair-name"_s);
    for (const char letter : u"The Defence"_s.toLatin1()) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTRY_VERIFY(isShown(u"pair-rename"_s));
    // What is typed stays while the group changes.
    send(uR"(PG#wide#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(!text(u"group.wide"_s).isEmpty());
    QCOMPARE(text(u"pair.name"_s), u"The Defence"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    QTRY_COMPARE(command(), u"/pairname The Defence"_s);
    send(uR"(PG#wide#1#1#The Defence#{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(!isShown(u"pair-rename"_s));

    // Somebody else has named it, and now the player only reads it.
    send(uR"(PG#wide#5#1#Accusers#{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(!isShown(u"pair-name"_s));
    QCOMPARE(text(u"group.name"_s), u"Accusers"_s);
    send(u"PG##-1#-1##%"_s);
    send(u"PGI#5#Anna#together#2#60#Accusers#%"_s);
    QTRY_COMPARE(text(u"invitation.group"_s), u"Accusers"_s);
}

void GroupPartTest::theFirstInvitationHasTheName()
{
    openPanel(u"pairing"_s);
    click(u"pair-next-name"_s);
    for (const char letter : u"Defence"_s.toLatin1()) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTRY_VERIFY(isShown(u"pairing-5"_s));
    click(u"pairing-5"_s);
    QTRY_COMPARE(command(), u"/grouppair 5"_s);
    QStringList commands;
    for (const auto &frame : *m_received) {
        const QStringList parts = frame.constFirst().toString().split(u'#');
        if (parts.constFirst() == u"CT") {
            commands.append(parts.value(2));
        }
    }
    QCOMPARE(commands, QStringList({u"/pairname Defence"_s, u"/grouppair 5"_s}));

    send(uR"(PG#together#1#1#Defence#{"uid":1}#{"uid":5,"pending":true}#%)"_s);
    QTRY_VERIFY(isShown(u"pair-name"_s));
    QCOMPARE(text(u"pair.name"_s), u"Defence"_s);
    QVERIFY(!isShown(u"pair-rename"_s));
    // The next group starts without it.
    send(u"PG##-1#-1##%"_s);
    QTRY_VERIFY(isShown(u"pair-next-name"_s));
    QVERIFY(text(u"pair.name"_s).isEmpty());
}

QStringList GroupPartTest::places() const
{
    QStringList places;
    for (const auto &frame : *m_received) {
        if (const QString text = frame.constFirst().toString(); text.startsWith(u"PGP#")) {
            places.append(text);
        }
    }
    return places;
}

void GroupPartTest::theOthersAreToldWhereThePlayerStands()
{
    openPanel(u"pairing"_s);
    m_courtroom->setOffset({.x = 10, .y = 0});
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_COMPARE(places(), QStringList(u"PGP#10&0#0#%"_s));
    // A slider that is pulled is not sent with every step, but where it ends is.
    constexpr int end = 50;
    for (int x = 11; x <= end; ++x) {
        m_courtroom->setOffset({.x = x, .y = -5});
    }
    m_courtroom->setFlipped(true);
    QTRY_COMPARE(places().constLast(), u"PGP#50&-5#1#%"_s);
    QCOMPARE(places().size(), 2);

    // Without a group it is nobody's business.
    send(u"PG##-1#-1##%"_s);
    QTRY_VERIFY(!isShown(u"pair-group"_s));
    m_courtroom->setOffset({.x = 0, .y = 0});
    send(uR"(PG#together#5#5##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_COMPARE(places().constLast(), u"PGP#0&0#1#%"_s);
    QCOMPARE(places().size(), 3);
}

void GroupPartTest::thePreviewShowsWhereTheOthersStand()
{
    openPanel(u"pairing"_s);
    send(u"PU#5#1#Maya#%"_s);
    send(u"PR#6#0#%"_s);
    send(u"PU#6#1#Phoenix#%"_s);
    send(u"PU#6#3#0#%"_s);
    const auto figures = [this] {
        m_screen->ensurePolished();
        const auto *place = m_screen->item(u"pairing-preview"_s);
        const auto *view = qobject_cast<ao::viewport::Viewport *>(place->childItems().value(0));
        QList<ao::viewport::Layer> shown = view != nullptr ? view->layers() : QList<ao::viewport::Layer>();
        shown.removeIf([](const ao::viewport::Layer &layer) { return layer.picture.isEmpty(); });
        return shown;
    };
    // The background, and the player themselves.
    send(u"BN#court#def#%"_s);
    constexpr qsizetype alone = 2;
    QTRY_COMPARE(figures().size(), alone);
    // Maya has said nothing yet.
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5,"x":30,"y":-10,"flip":true}#%)"_s);
    QTRY_COMPARE(figures().size(), alone + 1);
    constexpr qsizetype ghost = 1;
    QCOMPARE(figures().at(ghost).offset, QPointF(0.3, -0.1));
    QVERIFY(figures().at(ghost).isMirrored);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5,"x":-40}#%)"_s);
    QTRY_COMPARE(figures().at(ghost).offset, QPointF(-0.4, 0));
    QVERIFY(!figures().at(ghost).isMirrored);

    // In a bigger group everybody is there, in its order: Phoenix before the player, Maya behind.
    send(uR"(PG#together#1#1##{"uid":6,"x":20}#{"uid":1}#{"uid":5,"x":-40}#%)"_s);
    QTRY_COMPARE(figures().size(), alone + 2);
    QCOMPARE(figures().at(ghost).offset, QPointF(-0.4, 0));
    QVERIFY(figures().at(ghost + 1).look.isUsual());
    QCOMPARE(figures().at(ghost + 2).offset, QPointF(0.2, 0));
    // Commentators are in the corner.
    send(uR"(PG#commentary#1#1##{"uid":6,"x":20}#{"uid":1}#{"uid":5,"x":-40}#%)"_s);
    QTRY_COMPARE(figures().size(), alone);
    send(uR"(PG#together#1#1##{"uid":6,"x":20}#{"uid":1}#{"uid":5,"x":-40}#%)"_s);
    // Somebody's message tells how the others look, also of those who said nothing since the player came.
    say(uR"(PGS#together#1#5#{"uid":6,"name":"Phoenix","emote":"normal","pos":"def","x":20,"y":0,"look":"mirror"}#{"uid":5}#%)"_s,
        u"Maya"_s, u"Hi"_s);
    const auto mirrored = [&] {
        return std::ranges::count_if(figures(), [](const ao::viewport::Layer &layer) { return layer.look.isMirrored; });
    };
    QTRY_COMPARE(mirrored(), 1);
}

void GroupPartTest::aMoveInThePreviewLeavesTheStageAlone()
{
    openPanel(u"pairing"_s);
    send(u"PU#5#1#Maya#%"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5,"x":30}#%)"_s);
    say(uR"(PGS#together#1#5#{"uid":1,"name":"Phoenix","emote":"normal","pos":"pro","x":-20,"y":0}#{"uid":5}#%)"_s,
        u"Maya"_s, u"Hi"_s);
    QTRY_VERIFY(m_courtroom->stage().text().isFinished);
    const auto stage = [this] {
        m_screen->ensurePolished();
        const auto *item = m_screen->item(u"viewport"_s);
        QStringList seen{QDebug::toString(item->mapRectToScene(item->boundingRect()))};
        for (const ao::viewport::Layer &layer : m_courtroom->viewports().scene.layers()) {
            seen.append(QDebug::toString(layer.offset) + QDebug::toString(layer.isMirrored)
                        + QDebug::toString(layer.start.count()) + QDebug::toString(layer.picture.size()));
        }
        return seen;
    };
    QTRY_VERIFY(m_courtroom->viewports().scene.layers().size() >= 2);
    const QStringList before = stage();
    const auto *place = m_screen->item(u"pairing-place"_s);
    const QPoint middle = place->mapRectToScene(place->boundingRect()).center().toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, middle);
    QCOMPARE(stage(), before);
    for (int step = 1; step <= 5; ++step) {
        QTest::mouseMove(m_window.get(), middle + QPoint(step * 4, -step));
        QCOMPARE(stage(), before);
    }
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, middle);
    QTRY_VERIFY(!places().isEmpty());
    // The server tells the group.
    send(uR"(PG#together#1#1##{"uid":1,"x":10}#{"uid":5,"x":-60,"flip":true}#%)"_s);
    QTRY_COMPARE(m_courtroom->pairFigures().value(0).offset.x, -60);
    QCOMPARE(stage(), before);
}

void GroupPartTest::othersOnlyWatch()
{
    openPanel(u"pairing"_s);
    send(uR"(PG#together#5#5##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(isShown(u"pair-leave"_s));
    for (const QString &id : {u"pair-together"_s, u"member-up-5"_s, u"member-remove-5"_s}) {
        QVERIFY2(!isShown(id), qPrintable(id));
    }
}

void GroupPartTest::onlyTheWaysOfTheServerAreOffered()
{
    openPanel(u"pairing"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_VERIFY(isShown(u"pair-follow"_s));
    QVERIFY(isShown(u"pair-commentary"_s));
    QVERIFY(!isShown(u"pair-wide"_s));
}

void GroupPartTest::playersAreInvitedFromTheList()
{
    openPanel(u"players"_s);
    QTRY_VERIFY(isShown(u"player-5"_s));
    click(u"player-5"_s);
    click(u"players-pair"_s);
    QTRY_COMPARE(command(), u"/grouppair 5"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5,"pending":true}#%)"_s);
    QTRY_VERIFY(!isShown(u"players-pair"_s));
}

void GroupPartTest::thePairPanelListsThePlayersHere()
{
    openPanel(u"pairing"_s);
    const auto listed = [this](const QString &value) {
        QStringList values;
        for (const auto &entry : m_page->model().lists.value(u"pairing"_s)) {
            values.append(entry.value(value));
        }
        return values.join(u' ');
    };
    QTRY_COMPARE(listed(u"name"_s), u"Anna"_s);
    // Somebody in another area cannot be paired with.
    send(u"PR#6#0#%"_s);
    send(u"PU#6#0#Ben#%"_s);
    send(u"PU#6#3#1#%"_s);
    QTRY_COMPARE(m_room->players().size(), 3);
    QTRY_COMPARE(listed(u"id"_s), u"5"_s);

    click(u"pairing-5"_s);
    QTRY_COMPARE(command(), u"/grouppair 5"_s);
    QVERIFY(!m_courtroom->pairing().partner);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5,"pending":true}#%)"_s);
    // The group shows them now.
    QTRY_VERIFY(!text(u"pairing.alone"_s).isEmpty());
    QVERIFY(isShown(u"member-5"_s));

    // On whoever has invited the player it is the answer.
    send(u"PG##-1#-1##%"_s);
    send(u"PGI#5#Anna#together#1#60##%"_s);
    QTRY_COMPARE(text(u"invitation"_s), u"Anna"_s);
    QTRY_COMPARE(listed(u"id"_s), u"5"_s);
    m_screen->ensurePolished();
    click(u"pairing-5"_s);
    QTRY_COMPARE(command(), u"/accept"_s);

    send(u"PU#5#3#1#%"_s);
    QTRY_VERIFY(!text(u"pairing.alone"_s).isEmpty());
}

void GroupPartTest::aPairSaysWhoIsInFront()
{
    openPanel(u"pairing"_s);
    send(u"PU#5#1#Maya#%"_s);
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#%)"_s);
    QTRY_COMPARE(m_courtroom->partner(), std::optional(1));
    QTRY_VERIFY(isShown(u"pairing-behind"_s));
    QVERIFY(!isShown(u"member-up-5"_s));
    click(u"pairing-behind"_s);
    m_courtroom->say();
    QTRY_VERIFY(!lastSaid().isEmpty());
    QVERIFY(lastSaid().contains(u"1^1"_s));

    // Not with one more, unless they have not answered yet.
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#{"uid":9,"pending":true}#%)"_s);
    QTRY_VERIFY(isShown(u"member-9"_s));
    QCOMPARE(m_courtroom->partner(), std::optional(1));
    send(uR"(PG#together#1#1##{"uid":1}#{"uid":5}#{"uid":9}#%)"_s);
    QTRY_VERIFY(!isShown(u"pairing-behind"_s));
    QVERIFY(!m_courtroom->partner());
}

void GroupPartTest::aServerWithoutGroupsHasPairsAsBefore()
{
    openPanel(u"players"_s, u"cccc_ic_support#flipping"_s);
    QTRY_VERIFY(isShown(u"player-5"_s));
    click(u"player-5"_s);
    QTRY_VERIFY(isShown(u"players-report"_s));
    QVERIFY(!isShown(u"players-pair"_s));
    m_places->put(u"pairing"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"pairing"_s);
    m_screen->ensurePolished();
    click(u"pairing-1"_s);
    QCOMPARE(text(u"pairing.partner"_s), u"Maya"_s);
    QVERIFY(std::ranges::none_of(*m_received, [](const auto &frame) { return frame.constFirst() == u"PG#%"_s; }));
}

void GroupPartTest::aCommentatorComesIn()
{
    openPanel(u"log"_s);
    m_web->serve(u"/base/background/court/prosecutorempty.png"_s, ao::app::stubs::picture(Qt::darkRed));
    m_web->serve(u"/base/background/court/prosecutiondesk.png"_s, ao::app::stubs::picture(QColor(90, 60, 30, 90)));
    const QSignalSpy sounds(m_screen, &ao::ui::Screen::soundWanted);
    say(QString::fromLatin1(mainScene), u"Phoenix"_s, QString(300, u'a'));
    QTRY_COMPARE(text(u"chat.name"_s), u"Nick"_s);
    QVERIFY(!isShown(u"comment-picture"_s));

    say(QString::fromLatin1(commentScene), u"Maya"_s, u"Oh no"_s);
    QTRY_VERIFY(isShown(u"comment-picture"_s));
    QCOMPARE(sounds.size(), 1);
    QVERIFY(text(u"comment.again"_s).isEmpty());
    QCOMPARE(text(u"comment.name"_s), u"Maya"_s);
    // Behind them their own position, and before them its desk.
    QTRY_COMPARE(m_courtroom->viewports().comment.layers().size(), 3);
    QTRY_VERIFY(m_courtroom->stage().comments().text().isFinished);
    QVERIFY(!m_courtroom->stage().text().isFinished);
    QCOMPARE(m_courtroom->log().constLast().text, u"Oh no"_s);

    QVERIFY(text(u"comment.left"_s).isEmpty());

    // They only come in once.
    say(QString::fromLatin1(commentScene), u"Maya"_s, u"Again"_s);
    QTRY_COMPARE(m_courtroom->log().constLast().text, u"Again"_s);
    QCOMPARE(sounds.size(), 1);
}

void GroupPartTest::aCommentDoesNotCoverTheSpeaker()
{
    openPanel(u"log"_s);
    const auto isLeft = [this] {
        const auto *picture = m_screen->item(u"comment-picture"_s);
        const auto *stage = m_screen->item(u"viewport"_s);
        return picture->mapToScene(picture->boundingRect().center()).x()
            < stage->mapToScene(stage->boundingRect().center()).x();
    };
    // The one with the stage is the prosecutor, and then the defence.
    const QString message = u"MS#1#-#Phoenix#normal#Hi#%1#0#0#0#0#0#0#0#0#0##-1###0&0#0#0#0#0#0####0###%"_s;
    send(QString::fromLatin1(mainScene));
    send(message.arg(u"pro"_s));
    say(QString::fromLatin1(commentScene), u"Maya"_s, u"Oh no"_s);
    QTRY_VERIFY(isShown(u"comment-picture"_s));
    m_screen->ensurePolished();
    QVERIFY(isLeft());
    send(QString::fromLatin1(mainScene));
    send(message.arg(u"def"_s));
    QTRY_VERIFY(text(u"comment.left"_s).isEmpty());
    m_screen->ensurePolished();
    QVERIFY(!isLeft());
}

void GroupPartTest::everyGroupCanBeACommentary()
{
    openPanel(u"log"_s);
    const QString scene = QString::fromLatin1(commentScene).replace(u"commentary"_s, u"together"_s);
    say(scene, u"Maya"_s, u"On stage"_s);
    QTRY_COMPARE(text(u"chat.name"_s), u"Maya"_s);
    QVERIFY(!isShown(u"comment-picture"_s));
    m_settings->showsGroupsAsCommentary.set(true);
    // The one to comment on has said nothing yet, but stands there.
    say(scene, u"Maya"_s, u"From the corner"_s);
    QTRY_VERIFY(isShown(u"comment-picture"_s));
    QCOMPARE(m_courtroom->stage().text().text.text, u"On stage"_s);
    say(QString::fromLatin1(mainScene).replace(u"commentary"_s, u"together"_s), u"Phoenix"_s, u"Hi"_s);
    QTRY_COMPARE(m_courtroom->stage().text().text.text, u"Hi"_s);
    say(scene, u"Maya"_s, u"Again"_s);
    QTRY_COMPARE(m_courtroom->stage().comments().text().text.text, u"Again"_s);
}

QTEST_MAIN(GroupPartTest)

#include "tst_grouppart.moc"
