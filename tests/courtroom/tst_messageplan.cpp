// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/messageplan.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using std::chrono::milliseconds;

namespace {

// Two letters: the first at 0 and the second at 40; the text is over at 80.
constexpr milliseconds textLength{80};
constexpr milliseconds preanimationLength{500};
constexpr milliseconds shoutLength{700};

ChatMessage says(const QString &text)
{
    ChatMessage message;
    message.character = u"Phoenix"_s;
    message.emote = u"normal"_s;
    message.text = text;
    message.offset = {.x = 10, .y = 5};
    message.partner = Partner{.characterId = 1, .folder = u"Maya"_s, .emote = u"happy"_s, .offset = {}};
    return message;
}

ChatMessage withPreanimation(const QString &text, bool textWaits)
{
    ChatMessage message = says(text);
    message.preanimation = Preanimation{.name = u"point"_s, .textWaits = textWaits};
    return message;
}

constexpr PictureLengths everything{
    .shout = std::nullopt, .preanimation = preanimationLength, .afterText = std::nullopt};

MessagePlan plan(const ChatMessage &message, const PictureLengths &lengths = everything,
                 std::optional<milliseconds> textDelay = std::nullopt)
{
    return planMessage(message, lengths, textDelay, TextSpeed());
}

Pose poseAt(const MessagePlan &plan, milliseconds time)
{
    return plan.at(time).value().pose;
}

} // namespace

class MessagePlanTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theMouthMovesWhileTheTextAppears();
    void colorsThatAreThoughtsKeepTheMouthShut();
    void theTextWaitsForAPreanimation();
    void aTextDelayCutsThePreanimation();
    void withoutTextThePreanimationPlaysToItsEnd();
    void aPreanimationCanPlayBesideTheText();
    void aMissingPreanimationIsLeftOut();
    void aShoutComesFirst();
    void somethingCanFollowTheText();
    void deskModifiers_data();
    void deskModifiers();
    void aZoomBringsSpeedLines();
    void aZoomCanComeAgain();
    void aCutPreanimationBringsNoZoom();
    void aZoomLeavesACenteredSpeakerAtTheSide();
    void shakesAndFlashesAreInOrder();
    void aSlideComesBeforeTheStage();
    void aMessageWithoutSpeakerLeavesTheStage();
    void theChatboxShowsWithTheText();
};

void MessagePlanTest::theMouthMovesWhileTheTextAppears()
{
    const MessagePlan talk = plan(says(u"ab"_s));
    QCOMPARE(talk.textStart, milliseconds(0));
    QCOMPARE(talk.end, textLength);
    QCOMPARE(poseAt(talk, milliseconds(0)), Pose::Talking);
    QCOMPARE(poseAt(talk, textLength - milliseconds(1)), Pose::Talking);
    QCOMPARE(poseAt(talk, textLength), Pose::Idle);
    QCOMPARE(talk.at(std::chrono::hours(1)).value().poseStart, textLength);
}

void MessagePlanTest::colorsThatAreThoughtsKeepTheMouthShut()
{
    ChatMessage message = says(u"ab"_s);
    message.textColor = ao2::TextColor::blue;
    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan thought = plan(message, lengths);
    for (const StageMoment &moment : thought.moments) {
        QCOMPARE(moment.pose, Pose::Idle);
        // It is one pose, which does not start again.
        QCOMPARE(moment.poseStart, milliseconds(0));
    }
}

void MessagePlanTest::theTextWaitsForAPreanimation()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.sound = MessageSound{.name = u"slam"_s, .delay = milliseconds(120)};
    const MessagePlan pointing = plan(message);
    QCOMPARE(pointing.textStart, preanimationLength);
    QCOMPARE(pointing.end, preanimationLength + textLength);
    QCOMPARE(pointing.sound, milliseconds(120));
    QCOMPARE(poseAt(pointing, preanimationLength - milliseconds(1)), Pose::Preanimation);
    QCOMPARE(poseAt(pointing, preanimationLength), Pose::Talking);
}

void MessagePlanTest::aTextDelayCutsThePreanimation()
{
    const MessagePlan early = plan(withPreanimation(u"ab"_s, true), everything, milliseconds(200));
    QCOMPARE(early.textStart, milliseconds(200));
    QCOMPARE(poseAt(early, milliseconds(199)), Pose::Preanimation);
    QCOMPARE(poseAt(early, milliseconds(200)), Pose::Talking);
    // A delay longer than the preanimation changes nothing.
    QCOMPARE(plan(withPreanimation(u"ab"_s, true), everything, std::chrono::hours(1)).textStart, preanimationLength);
}

void MessagePlanTest::withoutTextThePreanimationPlaysToItsEnd()
{
    const MessagePlan silent = plan(withPreanimation(QString(), true), everything, milliseconds(200));
    QCOMPARE(silent.end, milliseconds(200));
    QCOMPARE(poseAt(silent, preanimationLength - milliseconds(1)), Pose::Preanimation);
    QCOMPARE(silent.at(preanimationLength - milliseconds(1)).value().poseStart, milliseconds(0));
    QCOMPARE(poseAt(silent, preanimationLength), Pose::Idle);
}

void MessagePlanTest::aPreanimationCanPlayBesideTheText()
{
    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan quick = plan(withPreanimation(u"ab"_s, false), lengths);
    QCOMPARE(quick.textStart, milliseconds(0));
    QCOMPARE(quick.end, textLength);
    QCOMPARE(poseAt(quick, textLength), Pose::Preanimation);
    // The text was over before, so nothing follows it.
    QCOMPARE(poseAt(quick, preanimationLength), Pose::Idle);

    const MessagePlan slow = plan(withPreanimation(QString(30, u'a'), false), lengths);
    QCOMPARE(poseAt(slow, preanimationLength), Pose::Talking);
    QCOMPARE(poseAt(slow, slow.end), Pose::AfterText);
}

void MessagePlanTest::aMissingPreanimationIsLeftOut()
{
    const MessagePlan missing = plan(withPreanimation(u"ab"_s, true), {}, milliseconds(200));
    QCOMPARE(missing.textStart, milliseconds(0));
    QCOMPARE(poseAt(missing, milliseconds(0)), Pose::Talking);
}

void MessagePlanTest::aShoutComesFirst()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.sound = MessageSound{.name = u"slam"_s};
    PictureLengths lengths = everything;
    lengths.shout = shoutLength;
    const MessagePlan shouted = plan(message, lengths);
    QCOMPARE(shouted.shoutEnd, shoutLength);
    QVERIFY(!shouted.at(shoutLength - milliseconds(1)));
    QCOMPARE(poseAt(shouted, shoutLength), Pose::Preanimation);
    QCOMPARE(shouted.sound, shoutLength);
    QCOMPARE(shouted.textStart, shoutLength + preanimationLength);
}

void MessagePlanTest::somethingCanFollowTheText()
{
    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan bow = plan(says(u"ab"_s), lengths);
    QCOMPARE(poseAt(bow, textLength), Pose::AfterText);
    QCOMPARE(poseAt(bow, textLength + preanimationLength), Pose::Idle);
    // The next message does not wait for it.
    QCOMPARE(bow.end, textLength);
}

void MessagePlanTest::deskModifiers_data()
{
    using enum ao2::DeskModifier;
    QTest::addColumn<ao2::DeskModifier>("desk");
    QTest::addColumn<bool>("deskBefore");
    QTest::addColumn<bool>("deskWithText");
    QTest::addColumn<bool>("partnerBefore");
    QTest::addColumn<bool>("partnerWithText");
    QTest::addColumn<int>("offsetBefore");
    QTest::addColumn<int>("offsetWithText");
    QTest::newRow("hidden") << hidden << false << false << true << true << 10 << 10;
    QTest::newRow("shown") << shown << true << true << true << true << 10 << 10;
    QTest::newRow("only with the text") << hide_during_preanim << false << true << true << true << 10 << 10;
    QTest::newRow("only before the text") << show_during_preanim << true << false << true << true << 10 << 10;
    QTest::newRow("centered before the text")
        << hide_and_center_during_preanim << false << true << false << false << 0 << 10;
    QTest::newRow("centered with the text")
        << show_during_preanim_then_center << true << false << true << false << 10 << 0;
}

void MessagePlanTest::deskModifiers()
{
    QFETCH(ao2::DeskModifier, desk);
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.desk = desk;
    const MessagePlan moved = plan(message);
    const StageMoment before = moved.at(milliseconds(0)).value();
    const StageMoment withText = moved.at(preanimationLength).value();
    QTEST(before.hasDesk, "deskBefore");
    QTEST(withText.hasDesk, "deskWithText");
    QTEST(before.hasPartner, "partnerBefore");
    QTEST(withText.hasPartner, "partnerWithText");
    QTEST(before.offset.x, "offsetBefore");
    QTEST(withText.offset.x, "offsetWithText");
}

// All of these follow AO2-Client to the letter, also where it hardly means what it does.
void MessagePlanTest::aZoomBringsSpeedLines()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.zooms = true;
    const MessagePlan zoom = plan(message);
    const StageMoment before = zoom.at(milliseconds(0)).value();
    QVERIFY(!before.hasSpeedLines);
    QVERIFY(before.hasPartner);
    QCOMPARE(before.offset, message.offset);
    const StageMoment zoomed = zoom.at(preanimationLength).value();
    QVERIFY(zoomed.hasSpeedLines);
    QVERIFY(!zoomed.hasPartner);
    QCOMPARE(zoomed.offset, ao2::Offset());
    // The text brings back a desk that the message asks for.
    QVERIFY(zoomed.hasDesk);
    message.desk = ao2::DeskModifier::hidden;
    QVERIFY(!plan(message).at(preanimationLength).value().hasDesk);
}

void MessagePlanTest::aZoomCanComeAgain()
{
    // After a preanimation beside the text.
    ChatMessage message = withPreanimation(QString(30, u'a'), false);
    message.zooms = true;
    const MessagePlan beside = plan(message);
    QVERIFY(beside.at(milliseconds(0)).value().hasSpeedLines);
    QVERIFY(beside.at(milliseconds(0)).value().hasDesk);
    QVERIFY(!beside.at(preanimationLength).value().hasDesk);

    // After what follows the text.
    message = says(u"ab"_s);
    message.zooms = true;
    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan bow = plan(message, lengths);
    QVERIFY(bow.at(textLength).value().hasDesk);
    QVERIFY(!bow.at(textLength + preanimationLength).value().hasDesk);

    // After a preanimation that outlasts a delay without text.
    message = withPreanimation(QString(), true);
    message.zooms = true;
    const MessagePlan silent = plan(message, everything, milliseconds(200));
    QVERIFY(!silent.at(milliseconds(200)).value().hasSpeedLines);
    QVERIFY(silent.at(preanimationLength).value().hasSpeedLines);
    QVERIFY(!silent.at(preanimationLength).value().hasDesk);
}

void MessagePlanTest::aCutPreanimationBringsNoZoom()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.zooms = true;
    const StageMoment talking = plan(message, everything, milliseconds(200)).at(milliseconds(200)).value();
    QVERIFY(!talking.hasSpeedLines);
    QVERIFY(talking.hasPartner);
    QCOMPARE(talking.offset, message.offset);

    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan bow = plan(message, lengths, milliseconds(200));
    QVERIFY(!bow.at(bow.end).value().hasSpeedLines);
    QVERIFY(bow.at(bow.end + preanimationLength).value().hasSpeedLines);
}

void MessagePlanTest::aZoomLeavesACenteredSpeakerAtTheSide()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.zooms = true;
    message.desk = ao2::DeskModifier::hide_and_center_during_preanim;
    const MessagePlan zoom = plan(message);
    QCOMPARE(zoom.at(milliseconds(0)).value().offset, ao2::Offset());
    QCOMPARE(zoom.at(preanimationLength).value().offset, message.offset);
}

void MessagePlanTest::shakesAndFlashesAreInOrder()
{
    ChatMessage message = withPreanimation(u"a\\sb\\f"_s, true);
    message.shakes = {milliseconds(80)};
    message.hasRealization = true;
    const MessagePlan loud = plan(message);
    QCOMPARE(loud.effects.size(), 4);
    QCOMPARE(loud.effects.at(0).time, milliseconds(80));
    QCOMPARE(loud.effects.at(0).effect, TextEffect::Shake);
    QCOMPARE(loud.effects.at(1).time, preanimationLength);
    QCOMPARE(loud.effects.at(1).effect, TextEffect::Flash);
    QCOMPARE(loud.effects.at(2).effect, TextEffect::Shake);
    QCOMPARE(loud.effects.at(3).effect, TextEffect::Flash);
    QVERIFY(loud.effects.at(2).time > preanimationLength);
}

void MessagePlanTest::aSlideComesBeforeTheStage()
{
    ChatMessage message;
    message.emote = u"normal"_s;
    message.text = u"a"_s;
    const PictureLengths lengths{.shout = milliseconds(500), .preanimation = std::nullopt, .afterText = std::nullopt};
    const MessagePlan plan = planMessage(message, lengths, std::nullopt, TextSpeed(), milliseconds(1000));
    QCOMPARE(plan.shoutEnd, milliseconds(500));
    QVERIFY(plan.slide.has_value());
    QCOMPARE(plan.slide->start, milliseconds(800));
    QCOMPARE(plan.slide->length, milliseconds(1000));
    QCOMPARE(plan.moments.constFirst().time, milliseconds(2100));
    QCOMPARE(plan.textStart, milliseconds(2100));
    QVERIFY(!plan.at(milliseconds(2000)));
}

void MessagePlanTest::aMessageWithoutSpeakerLeavesTheStage()
{
    ChatMessage message = withPreanimation(u"ab"_s, true);
    message.emote.clear();
    PictureLengths lengths = everything;
    lengths.afterText = preanimationLength;
    const MessagePlan narrator = plan(message, lengths);
    QCOMPARE(narrator.textStart, milliseconds(0));
    for (const StageMoment &moment : narrator.moments) {
        QCOMPARE(moment.pose, Pose::Unchanged);
    }
}

void MessagePlanTest::theChatboxShowsWithTheText()
{
    const MessagePlan talk = plan(withPreanimation(u"ab"_s, true));
    QVERIFY(!talk.at(milliseconds(0)).value().hasChatbox);
    QVERIFY(talk.at(preanimationLength).value().hasChatbox);
    ChatMessage empty = says(QString());
    QVERIFY(!plan(empty).at(milliseconds(0)).value().hasChatbox);
    empty.isAdditive = true;
    QVERIFY(plan(empty).at(milliseconds(0)).value().hasChatbox);
}

QTEST_GUILESS_MAIN(MessagePlanTest)

#include "tst_messageplan.moc"
