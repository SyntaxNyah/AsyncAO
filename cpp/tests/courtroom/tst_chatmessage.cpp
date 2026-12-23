#include "courtroom/serversession.h"

#include <QJsonDocument>
#include <QJsonObject>
#include <QSignalSpy>
#include <QTest>

#include <functional>
#include <map>
#include <memory>
#include <string>
#include <vector>

using namespace ao::courtroom;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;
using Check = std::function<void(const ChatMessage &)>;
using Change = std::function<void(OutgoingChatMessage &)>;

namespace {

constexpr auto hardwareId = "test-id";
constexpr int characterCount = 3;
constexpr int speaker = 1;
constexpr int ourCharacter = 2;

// The place of each field in what a server sends, as AO2-Client names it.
enum Field : std::size_t {
    deskField,
    preanimationField,
    characterField,
    emoteField,
    textField,
    positionField,
    soundField,
    emoteModifierField,
    characterIdField,
    soundDelayField,
    shoutField,
    evidenceField,
    flipField,
    realizationField,
    colorField,
    shownameField,
    partnerIdField,
    partnerFolderField,
    partnerEmoteField,
    offsetField,
    partnerOffsetField,
    partnerFlipField,
    immediateField,
    loopingField,
    shakeField,
    shakeFramesField,
    realizationFramesField,
    soundFramesField,
    additiveField,
    effectField,
    fieldCount,
};
constexpr std::size_t oldFieldCount = 15;

using Changes = std::map<Field, std::string>;

std::string joinFields(const std::vector<std::string> &fields)
{
    std::string frame = "MS";
    for (const std::string &field : fields) {
        frame += "#" + field;
    }
    return frame + "#%";
}

// A message of the speaker that says Hello, with every field the server knows.
std::string incoming(const Changes &changes = {}, std::size_t count = fieldCount)
{
    std::vector<std::string> fields(fieldCount);
    fields.at(deskField) = "1";
    fields.at(characterField) = "Phoenix";
    fields.at(emoteField) = "normal";
    fields.at(textField) = "Hello";
    fields.at(positionField) = "def";
    fields.at(soundField) = "1";
    fields.at(emoteModifierField) = "0";
    fields.at(characterIdField) = std::to_string(speaker);
    fields.at(soundDelayField) = "0";
    fields.at(shoutField) = "0";
    fields.at(evidenceField) = "0";
    fields.at(flipField) = "0";
    fields.at(realizationField) = "0";
    fields.at(colorField) = "0";
    fields.at(partnerIdField) = "-1";
    fields.at(offsetField) = "0&0";
    fields.at(partnerOffsetField) = "0&0";
    fields.at(partnerFlipField) = "0";
    fields.at(immediateField) = "0";
    fields.at(loopingField) = "0";
    fields.at(shakeField) = "0";
    fields.at(additiveField) = "0";
    for (const auto &[field, value] : changes) {
        fields.at(field) = value;
    }
    fields.resize(count);
    return joinFields(fields);
}

constexpr auto allFeatures = "cccc_ic_support#flipping#looping_sfx#additive#effects#y_offset";

OutgoingChatMessage hello()
{
    OutgoingChatMessage message;
    message.character = "Phoenix";
    message.characterId = ourCharacter;
    message.emote = "normal";
    message.text = "Hello";
    message.position = "def";
    return message;
}

// What a player of a server with every feature can say.
OutgoingChatMessage everything()
{
    OutgoingChatMessage message = hello();
    message.desk = aolib::DeskModifier::hide_during_preanim;
    message.preanimation = "pre";
    message.emoteModifier = aolib::EmoteModifier::preanim;
    message.sound = "sfx1";
    message.soundDelay = std::chrono::milliseconds(120);
    message.shout = aolib::ShoutModifier::custom;
    message.evidence = 4;
    message.isFlipped = true;
    message.hasRealization = true;
    message.textColor = aolib::TextColor::red;
    message.showname = "Nick";
    message.partnerId = 0;
    message.isSpeakerInFront = false;
    message.offset = {.x = 5, .y = -3};
    message.preanimationDoesNotWait = true;
    message.soundLoops = true;
    message.shakesScreen = true;
    message.frameEffects = {.shake = "a^", .realization = "b^", .sound = "c^"};
    message.isAdditive = true;
    message.effect = {.name = "fx", .folder = "folder", .sound = "snd"};
    return message;
}

} // namespace

// Every packet goes through the real protocol, as a server would send it, and the messages once more as JSON.
class ChatMessageTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void aMessageTellsWhatItMeans_data();
    void aMessageTellsWhatItMeans();
    void evidenceIsCountedFromZero();
    void partnersStandBeforeOrBehindTheSpeaker_data();
    void partnersStandBeforeOrBehindTheSpeaker();
    void emoteModifiersDecideWhatPlaysWhen_data();
    void emoteModifiersDecideWhatPlaysWhen();
    void featuresDecideWhatIsRead_data();
    void featuresDecideWhatIsRead();
    void charactersOutsideTheListAreIgnored_data();
    void charactersOutsideTheListAreIgnored();
    void brokenMessagesAreDroppedWithoutHarm_data();
    void brokenMessagesAreDroppedWithoutHarm();
    void aLongMessageArrivesWhole();
    void messagesGoToTheirPlayers();
    void aMessageIsSentAsTheServerExpects_data();
    void aMessageIsSentAsTheServerExpects();
    void aServerOfJsonGetsJson();

private:
    void join(const std::string &features);
    void receive(const std::string &frame);
    // The frame as the server would send it when it speaks JSON.
    std::string asJson(const std::string &frame);
    std::vector<ChatMessage> messagesOf(const std::string &frame, bool usesJson);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_player;
    std::unique_ptr<ServerSession> m_session;
    std::vector<std::string> m_sent;
};

void ChatMessageTest::init()
{
    m_server = std::make_unique<ServerProtocol>();
    m_player = PlayerSession::create(thread());
    m_session = std::make_unique<ServerSession>(hardwareId, m_player);
    m_sent.clear();
    connect(m_session.get(), &ServerSession::packetReady, this,
            [this](const OutgoingPacket &packet) { m_sent.push_back(m_server->encode(packet).value()); });
}

void ChatMessageTest::receive(const std::string &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet.has_value() ? "" : packet.error().reason.c_str());
    m_session->receive(*packet);
}

void ChatMessageTest::join(const std::string &features)
{
    receive("ID#1#tsuserver3#1#%");
    receive("FL#" + features + "#%");
    receive("SI#3#0#0#%");
    receive("SC#Phoenix#Edgeworth#Maya#%");
    m_sent.clear();
}

std::string ChatMessageTest::asJson(const std::string &frame)
{
    const auto packet = m_server->receive(frame);
    return aolib::encode(std::get<aolib::MSToClient>(packet.value().packet), aolib::WireMode::json);
}

std::vector<ChatMessage> ChatMessageTest::messagesOf(const std::string &frame, bool usesJson)
{
    const QSignalSpy spy(m_player.get(), &PlayerSession::chatMessageReceived);
    if (usesJson) {
        ServerProtocol json;
        const auto packet = json.receive(asJson(frame));
        if (!packet) {
            qWarning() << packet.error().reason;
            return {};
        }
        m_session->receive(*packet);
    } else {
        receive(frame);
    }
    std::vector<ChatMessage> messages;
    for (const QList<QVariant> &arguments : spy) {
        messages.push_back(*arguments.constFirst().value<std::shared_ptr<const ChatMessage>>());
    }
    return messages;
}

void ChatMessageTest::aMessageTellsWhatItMeans_data()
{
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<Check>("check");

    QTest::newRow("a plain message") << incoming() << Check([](const ChatMessage &message) {
        QCOMPARE(message.characterId, speaker);
        QCOMPARE(message.character, "Phoenix");
        QCOMPARE(message.emote, "normal");
        QCOMPARE(message.text, "Hello");
        QCOMPARE(message.position, "def");
        QCOMPARE(message.desk, aolib::DeskModifier::shown);
        QVERIFY(!message.preanimation);
        QVERIFY(!message.sound);
        QVERIFY(!message.evidence);
        QVERIFY(!message.partner);
        QVERIFY(!message.effect);
        QVERIFY(!message.frameEffects);
        QCOMPARE(message.shout, aolib::ShoutModifier::none);
        QCOMPARE(message.textColor, aolib::TextColor::white);
    });
    QTest::newRow("a position of the server's own")
        << incoming({{positionField, "the gallery"}})
        << Check([](const ChatMessage &message) { QCOMPARE(message.position, "the gallery"); });
    QTest::newRow("a message of no one") << incoming(
        {{characterIdField, "-1"}}) << Check([](const ChatMessage &message) { QCOMPARE(message.characterId, -1); });
    QTest::newRow("only spaces is no text")
        << incoming({{textField, " \t "}}) << Check([](const ChatMessage &message) { QVERIFY(message.text.empty()); });
    QTest::newRow("escaped text") << incoming({{textField, "50<percent> <and> <num>1"}})
                                  << Check([](const ChatMessage &message) { QCOMPARE(message.text, "50% & #1"); });
    QTest::newRow("a custom shout") << incoming({{shoutField, "4"}}) << Check([](const ChatMessage &message) {
        QCOMPARE(message.shout, aolib::ShoutModifier::custom);
    });
    QTest::newRow("a shout") << incoming({{shoutField, "2"}}) << Check([](const ChatMessage &message) {
        QCOMPARE(message.shout, aolib::ShoutModifier::objection);
    });
    QTest::newRow("a flipped speaker with colour")
        << incoming({{flipField, "1"}, {colorField, "3"}, {realizationField, "1"}})
        << Check([](const ChatMessage &message) {
               QVERIFY(message.isFlipped);
               QVERIFY(message.hasRealization);
               QCOMPARE(message.textColor, aolib::TextColor::orange);
           });
    QTest::newRow("a mirrored speaker is not flipped, as in AO2-Client")
        << incoming({{flipField, "2"}}) << Check([](const ChatMessage &message) { QVERIFY(!message.isFlipped); });
    QTest::newRow("a sound") << incoming({{soundField, "gavel"}, {soundDelayField, "3"}, {loopingField, "1"}})
                             << Check([](const ChatMessage &message) {
                                    QVERIFY(message.sound);
                                    QCOMPARE(message.sound->name, "gavel");
                                    QCOMPARE(message.sound->delay, std::chrono::milliseconds(120));
                                    QVERIFY(message.sound->loops);
                                });
    QTest::newRow("no sound by this name")
        << incoming({{soundField, "0"}}) << Check([](const ChatMessage &message) { QVERIFY(!message.sound); });
    QTest::newRow("a negative delay is none")
        << incoming({{soundField, "gavel"}, {soundDelayField, "-5"}}) << Check([](const ChatMessage &message) {
               QVERIFY(message.sound);
               QCOMPARE(message.sound->delay, std::chrono::milliseconds(0));
           });
    QTest::newRow("a message of the extensions") << incoming({{shownameField, "Nick"},
                                                              {offsetField, "5&-3"},
                                                              {shakeField, "1"},
                                                              {shakeFramesField, "a^"},
                                                              {realizationFramesField, "b^"},
                                                              {soundFramesField, "c^"},
                                                              {additiveField, "1"},
                                                              {effectField, "rain|nature|drops.wav"}})
                                                 << Check([](const ChatMessage &message) {
                                                        QCOMPARE(message.showname, "Nick");
                                                        QCOMPARE(message.offset.x, 5);
                                                        QCOMPARE(message.offset.y, -3);
                                                        QVERIFY(message.shakesScreen);
                                                        QVERIFY(message.isAdditive);
                                                        QVERIFY(message.frameEffects);
                                                        QCOMPARE(message.frameEffects->shake, "a^");
                                                        QCOMPARE(message.frameEffects->realization, "b^");
                                                        QCOMPARE(message.frameEffects->sound, "c^");
                                                        QVERIFY(message.effect);
                                                        QCOMPARE(message.effect->name, "rain");
                                                        QCOMPARE(message.effect->folder, "nature");
                                                        QCOMPARE(message.effect->sound, "drops.wav");
                                                    });
    QTest::newRow("an effect takes the place of the flash")
        << incoming({{realizationField, "1"}, {effectField, "rain||"}})
        << Check([](const ChatMessage &message) { QVERIFY(!message.hasRealization); });
    QTest::newRow("an effect without a name does not")
        << incoming({{realizationField, "1"}, {effectField, "||"}}) << Check([](const ChatMessage &message) {
               QVERIFY(message.hasRealization);
               QVERIFY(!message.effect);
           });
    QTest::newRow("an offset without the second number")
        << incoming({{offsetField, "7"}}) << Check([](const ChatMessage &message) {
               QCOMPARE(message.offset.x, 7);
               QCOMPARE(message.offset.y, 0);
           });
}

void ChatMessageTest::aMessageTellsWhatItMeans()
{
    QFETCH(std::string, frame);
    QFETCH(Check, check);

    for (const bool usesJson : {false, true}) {
        init();
        join(allFeatures);
        const auto messages = messagesOf(frame, usesJson);
        QCOMPARE(messages.size(), 1UZ);
        check(messages.front());
    }
}

void ChatMessageTest::evidenceIsCountedFromZero()
{
    join(allFeatures);

    QCOMPARE(messagesOf(incoming({{evidenceField, "3"}}), false).front().evidence, std::optional(2));
    QVERIFY(!messagesOf(incoming({{evidenceField, "0"}}), false).front().evidence);
    QVERIFY(!messagesOf(incoming({{evidenceField, "-2"}}), true).front().evidence);
}

void ChatMessageTest::partnersStandBeforeOrBehindTheSpeaker_data()
{
    QTest::addColumn<std::string>("features");
    QTest::addColumn<Changes>("changes");
    QTest::addColumn<bool>("hasPartner");
    QTest::addColumn<bool>("isSpeakerInFront");
    QTest::addColumn<bool>("isFlipped");

    const auto with = [](const Changes &more) {
        Changes changes{{partnerFolderField, "Edgeworth"}, {partnerEmoteField, "arms"}};
        changes.insert(more.begin(), more.end());
        return changes;
    };
    const std::string flipping = allFeatures;
    const std::string unflipped = "cccc_ic_support";

    QTest::newRow("in front") << flipping << with({{partnerIdField, "0^0"}}) << true << true << false;
    QTest::newRow("behind") << flipping << with({{partnerIdField, "0^1"}}) << true << false << false;
    QTest::newRow("without an order") << flipping << with({{partnerIdField, "0"}}) << true << true << false;
    QTest::newRow("an order of no meaning") << flipping << with({{partnerIdField, "0^7"}}) << true << true << false;
    QTest::newRow("flipped") << flipping << with({{partnerIdField, "0"}, {partnerFlipField, "1"}}) << true << true
                             << true;
    QTest::newRow("a server that does not flip")
        << unflipped << with({{partnerIdField, "0"}, {partnerFlipField, "1"}}) << true << true << false;
    QTest::newRow("no one") << flipping << with({{partnerIdField, "-1"}}) << false << true << false;
    QTest::newRow("no folder") << flipping << Changes{{partnerIdField, "0^1"}} << false << true << false;
}

void ChatMessageTest::partnersStandBeforeOrBehindTheSpeaker()
{
    QFETCH(std::string, features);
    QFETCH(Changes, changes);
    QFETCH(bool, hasPartner);
    QFETCH(bool, isSpeakerInFront);
    QFETCH(bool, isFlipped);

    for (const bool usesJson : {false, true}) {
        init();
        join(features);
        const auto messages = messagesOf(incoming(changes), usesJson);
        QCOMPARE(messages.size(), 1UZ);
        QCOMPARE(messages.front().partner.has_value(), hasPartner);
        if (hasPartner) {
            const Partner &partner = *messages.front().partner;
            QCOMPARE(partner.characterId, 0);
            QCOMPARE(partner.folder, "Edgeworth");
            QCOMPARE(partner.emote, "arms");
            QCOMPARE(partner.isSpeakerInFront, isSpeakerInFront);
            QCOMPARE(partner.isFlipped, isFlipped);
        }
    }
}

void ChatMessageTest::emoteModifiersDecideWhatPlaysWhen_data()
{
    QTest::addColumn<std::string>("modifier");
    QTest::addColumn<std::string>("immediate");
    QTest::addColumn<std::string>("preanimation");
    QTest::addColumn<bool>("isPlayed");
    QTest::addColumn<bool>("textWaits");
    QTest::addColumn<bool>("zooms");

    QTest::newRow("none") << std::string("0") << std::string("0") << std::string("pre") << false << false << false;
    QTest::newRow("together with the text")
        << std::string("0") << std::string("1") << std::string("pre") << true << false << false;
    QTest::newRow("before the text") << std::string("1") << std::string("0") << std::string("pre") << true << true
                                     << false;
    QTest::newRow("before the text, immediate counts for nothing")
        << std::string("1") << std::string("1") << std::string("pre") << true << true << false;
    QTest::newRow("old way of the same") << std::string("2") << std::string("0") << std::string("pre") << true << true
                                         << false;
    QTest::newRow("a number of no meaning")
        << std::string("3") << std::string("0") << std::string("pre") << false << false << false;
    QTest::newRow("old way of zooming with one")
        << std::string("4") << std::string("0") << std::string("pre") << true << true << true;
    QTest::newRow("zoom") << std::string("5") << std::string("0") << std::string("pre") << false << false << true;
    QTest::newRow("zoom together with the text")
        << std::string("5") << std::string("1") << std::string("pre") << true << false << true;
    QTest::newRow("zoom with preanimation")
        << std::string("6") << std::string("0") << std::string("pre") << true << true << true;
    QTest::newRow("no preanimation to wait for")
        << std::string("1") << std::string("0") << std::string("") << false << false << false;
    QTest::newRow("a dash is no preanimation")
        << std::string("1") << std::string("0") << std::string("-") << false << false << false;
}

void ChatMessageTest::emoteModifiersDecideWhatPlaysWhen()
{
    QFETCH(std::string, modifier);
    QFETCH(std::string, immediate);
    QFETCH(std::string, preanimation);
    QFETCH(bool, isPlayed);
    QFETCH(bool, textWaits);
    QFETCH(bool, zooms);

    for (const bool usesJson : {false, true}) {
        init();
        join(allFeatures);
        const auto messages = messagesOf(
            incoming({{emoteModifierField, modifier}, {immediateField, immediate}, {preanimationField, preanimation}}),
            usesJson);
        QCOMPARE(messages.size(), 1UZ);
        const ChatMessage &message = messages.front();
        QCOMPARE(message.preanimation.has_value(), isPlayed);
        if (isPlayed) {
            QCOMPARE(message.preanimation->name, preanimation);
            QCOMPARE(message.preanimation->textWaits, textWaits);
        }
        QCOMPARE(message.zooms, zooms);
    }
}

void ChatMessageTest::featuresDecideWhatIsRead_data()
{
    QTest::addColumn<std::string>("features");
    QTest::addColumn<std::size_t>("count");
    QTest::addColumn<bool>("isRead");

    QTest::newRow("a server of the extensions")
        << std::string(allFeatures) << static_cast<std::size_t>(fieldCount) << true;
    QTest::newRow("a message of old on such") << std::string(allFeatures) << oldFieldCount << false;
    QTest::newRow("a server without them")
        << std::string("flipping#effects") << static_cast<std::size_t>(fieldCount) << false;
}

void ChatMessageTest::featuresDecideWhatIsRead()
{
    QFETCH(std::string, features);
    QFETCH(std::size_t, count);
    QFETCH(bool, isRead);
    join(features);

    const auto messages = messagesOf(incoming({{shownameField, "Nick"},
                                               {partnerIdField, "0"},
                                               {partnerFolderField, "Edgeworth"},
                                               {immediateField, "1"},
                                               {preanimationField, "pre"},
                                               {offsetField, "4&4"},
                                               {loopingField, "1"},
                                               {soundField, "gavel"},
                                               {shakeField, "1"},
                                               {additiveField, "1"},
                                               {effectField, "rain||"}},
                                              count),
                                     false);

    QCOMPARE(messages.size(), 1UZ);
    const ChatMessage &message = messages.front();
    QCOMPARE(message.showname == "Nick", isRead);
    QCOMPARE(message.partner.has_value(), isRead);
    QCOMPARE(message.preanimation.has_value(), isRead);
    QCOMPARE(message.offset.x == 4, isRead);
    QCOMPARE(message.shakesScreen, isRead);
    QCOMPARE(message.isAdditive, isRead);
    QCOMPARE(message.effect.has_value(), isRead);
    // The first fifteen fields count on every server.
    QVERIFY(message.sound);
    QCOMPARE(message.sound->loops, isRead);
    QCOMPARE(message.text, "Hello");
}

void ChatMessageTest::charactersOutsideTheListAreIgnored_data()
{
    QTest::addColumn<std::string>("characterId");
    QTest::addColumn<bool>("isShown");

    QTest::newRow("the first") << std::string("0") << true;
    QTest::newRow("the last") << std::to_string(characterCount - 1) << true;
    QTest::newRow("no one") << std::string("-1") << true;
    QTest::newRow("after the last") << std::to_string(characterCount) << false;
    QTest::newRow("before no one") << std::string("-2") << false;
    QTest::newRow("far away") << std::string("2147483647") << false;
}

void ChatMessageTest::charactersOutsideTheListAreIgnored()
{
    QFETCH(std::string, characterId);
    QFETCH(bool, isShown);

    for (const bool usesJson : {false, true}) {
        init();
        join(allFeatures);
        QCOMPARE(messagesOf(incoming({{characterIdField, characterId}}), usesJson).size(), isShown ? 1UZ : 0UZ);
    }
}

void ChatMessageTest::brokenMessagesAreDroppedWithoutHarm_data()
{
    QTest::addColumn<std::string>("frame");

    QTest::newRow("a character that is no number") << incoming({{characterIdField, "Phoenix"}});
    QTest::newRow("a desk that is none of them") << incoming({{deskField, "9"}});
    QTest::newRow("an emote modifier that is none of them") << incoming({{emoteModifierField, "99"}});
    QTest::newRow("a shout that is none of them") << incoming({{shoutField, "12"}});
    QTest::newRow("a colour that is none of them") << incoming({{colorField, "77"}});
    QTest::newRow("an offset that is text") << incoming({{offsetField, "left"}});
    QTest::newRow("a flag that is no flag") << incoming({{realizationField, "maybe"}});
}

void ChatMessageTest::brokenMessagesAreDroppedWithoutHarm()
{
    QFETCH(std::string, frame);
    join(allFeatures);
    const QSignalSpy messages(m_player.get(), &PlayerSession::chatMessageReceived);

    const auto packet = m_server->receive(frame);
    if (packet) {
        m_session->receive(*packet);
    }

    QCOMPARE(messages.size(), 0);
    QVERIFY(m_sent.empty());
    receive(incoming());
    QCOMPARE(messages.size(), 1);
}

void ChatMessageTest::aLongMessageArrivesWhole()
{
    constexpr std::size_t length = 5'000'000;
    join(allFeatures);

    const auto messages = messagesOf(incoming({{textField, std::string(length, 'a')}}), false);

    QCOMPARE(messages.size(), 1UZ);
    QCOMPARE(messages.front().text.size(), length);
}

void ChatMessageTest::messagesGoToTheirPlayers()
{
    join(std::string(allFeatures) + "#several_players");
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    m_session->addPlayer(second);
    receive("AP#7#%");
    const QSignalSpy first(m_player.get(), &PlayerSession::chatMessageReceived);
    const QSignalSpy other(second.get(), &PlayerSession::chatMessageReceived);

    receive(incoming());
    QCOMPARE(first.size(), 1);
    QCOMPARE(other.size(), 1);

    receive("@7#" + incoming());
    QCOMPARE(first.size(), 1);
    QCOMPARE(other.size(), 2);
}

void ChatMessageTest::aMessageIsSentAsTheServerExpects_data()
{
    QTest::addColumn<std::string>("features");
    QTest::addColumn<Change>("change");
    QTest::addColumn<std::string>("frame");

    const auto nothing = Change([](OutgoingChatMessage &) { });
    const std::string every = std::string(allFeatures) + "#deskmod#expanded_desk_mods#customobjections";

    QTest::newRow("a server of old, which has a number where the flip goes")
        << std::string("") << nothing << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%");
    QTest::newRow("everything a server has")
        << every << Change([](OutgoingChatMessage &message) { message = everything(); })
        << std::string("MS#2#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#4#5#1#1#2#Nick#0^1#5&-3#1#1#1#a^#b^#c^#1#"
                       "fx|folder|snd#%");
    QTest::newRow("less than everything")
        << std::string("deskmod#cccc_ic_support")
        << Change([](OutgoingChatMessage &message) { message = everything(); })
        << std::string("MS#1#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#0#5#2#1#2#Nick#0#5#1#%");
    QTest::newRow("a flip where the server has it")
        << std::string("flipping") << Change([](OutgoingChatMessage &message) { message.isFlipped = true; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#1#0#0#%");
    QTest::newRow("a server without the extensions leaves out their fields, as AO2-Client does")
        << std::string("effects") << Change([](OutgoingChatMessage &message) { message = everything(); })
        << std::string("MS#1#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#0#5#2#1#2#fx|folder|snd#%");
    QTest::newRow("no pair order without effects")
        << std::string("cccc_ic_support#flipping") << Change([](OutgoingChatMessage &message) {
               message.partnerId = 0;
               message.isSpeakerInFront = false;
           })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##0#0#0#%");
    QTest::newRow("the speaker in front")
        << std::string("cccc_ic_support#flipping#effects")
        << Change([](OutgoingChatMessage &message) { message.partnerId = 0; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##0^0#0#0#||#%");
    QTest::newRow("no pair with oneself")
        << std::string("cccc_ic_support#flipping")
        << Change([](OutgoingChatMessage &message) { message.partnerId = ourCharacter; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##-1#0#0#%");
    QTest::newRow("no pair that is no character")
        << std::string("cccc_ic_support#flipping")
        << Change([](OutgoingChatMessage &message) { message.partnerId = -1; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##-1#0#0#%");
    QTest::newRow("a desk of the new kind on a server of the old")
        << std::string("deskmod") << Change([](OutgoingChatMessage &message) {
               message.desk = aolib::DeskModifier::hide_and_center_during_preanim;
           })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%");
    QTest::newRow("a desk of the other new kind") << std::string("deskmod") << Change([](OutgoingChatMessage &message) {
        message.desk = aolib::DeskModifier::show_during_preanim;
    }) << std::string("MS#0##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%");
    QTest::newRow("no desk to choose") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.desk = aolib::DeskModifier::hidden;
    }) << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%");
    QTest::newRow("the emote modifiers of old") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.emoteModifier = aolib::EmoteModifier::unused_4;
    }) << std::string("MS#1##Phoenix#normal#Hello#def#1#5#2#0#0#0#2#0#0#%");
    QTest::newRow("an objection that is a preanimation") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.emoteModifier = aolib::EmoteModifier::preanim_and_objection;
    }) << std::string("MS#1##Phoenix#normal#Hello#def#1#1#2#0#0#0#2#0#0#%");
    QTest::newRow("a zoom with preanimation stays") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.emoteModifier = aolib::EmoteModifier::objection_zoom;
    }) << std::string("MS#1##Phoenix#normal#Hello#def#1#6#2#0#0#0#2#0#0#%");
    QTest::newRow("evidence counts from one")
        << std::string("") << Change([](OutgoingChatMessage &message) { message.evidence = 0; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#1#2#0#0#%");
    QTest::newRow("evidence that is none")
        << std::string("") << Change([](OutgoingChatMessage &message) { message.evidence = -4; })
        << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%");
    QTest::newRow("a shout the server knows") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.shout = aolib::ShoutModifier::take_that;
    }) << std::string("MS#1##Phoenix#normal#Hello#def#1#0#2#0#3#0#2#0#0#%");
    QTest::newRow("a sound is waited for in steps") << std::string("") << Change([](OutgoingChatMessage &message) {
        message.sound = "gavel";
        message.soundDelay = std::chrono::milliseconds(119);
    }) << std::string("MS#1##Phoenix#normal#Hello#def#gavel#0#2#2#0#0#2#0#0#%");
    QTest::newRow("a sound that is waited for before it begins is none")
        << std::string("") << Change([](OutgoingChatMessage &message) {
               message.sound = "gavel";
               message.soundDelay = std::chrono::milliseconds(-400);
           })
        << std::string("MS#1##Phoenix#normal#Hello#def#gavel#0#2#0#0#0#2#0#0#%");
    QTest::newRow("text that needs escaping")
        << std::string("") << Change([](OutgoingChatMessage &message) { message.text = "50% & #1 $"; })
        << std::string("MS#1##Phoenix#normal#50<percent> <and> <num>1 <dollar>#def#1#0#2#0#0#0#2#0#0#%");
}

void ChatMessageTest::aMessageIsSentAsTheServerExpects()
{
    QFETCH(std::string, features);
    QFETCH(Change, change);
    QFETCH(std::string, frame);
    join(features);
    OutgoingChatMessage message = hello();
    change(message);

    m_player->sendChatMessage(message);

    QCOMPARE(m_sent.size(), 1UZ);
    QCOMPARE(m_sent.front(), frame);
}

void ChatMessageTest::aServerOfJsonGetsJson()
{
    join(std::string(allFeatures) + "#deskmod#customobjections");
    receive("decryptor#json#%");
    m_sent.clear();

    m_player->sendChatMessage(everything());

    QCOMPARE(m_sent.size(), 1UZ);
    const QJsonObject packet = QJsonDocument::fromJson(QByteArray::fromStdString(m_sent.front())).object();
    QCOMPARE(packet[u"$header"].toString(), u"MS");
    QCOMPARE(packet[u"message"].toString(), u"Hello");
    // This server has no expanded desks.
    QCOMPARE(packet[u"desk_modifier"].toString(), u"shown");
    QCOMPARE(packet[u"emote_modifier"].toString(), u"preanim");
    QCOMPARE(packet[u"shout_modifier"].toString(), u"custom");
    QCOMPARE(packet[u"evidence_id"].toInt(), 5);
    QCOMPARE(packet[u"flip"].toString(), u"horizontal");
    QCOMPARE(packet[u"showname"].toString(), u"Nick");
    QCOMPARE(packet[u"paired_charid"].toInt(), 0);
    QCOMPARE(packet[u"paired_order"].toInt(), 1);
    QCOMPARE(packet[u"effect"].toObject()[u"name"].toString(), u"fx");
}

QTEST_GUILESS_MAIN(ChatMessageTest)
#include "tst_chatmessage.moc"
