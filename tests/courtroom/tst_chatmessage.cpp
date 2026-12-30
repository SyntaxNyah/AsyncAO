// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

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

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;
using Check = std::function<void(const ChatMessage &)>;
using Change = std::function<void(OutgoingChatMessage &)>;

namespace {

const QString hardwareId = u"test-id"_s;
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
    blipNameField,
    slideField,
    fieldCount,
};
constexpr std::size_t oldFieldCount = 15;

using Changes = std::map<Field, QString>;

QString joinFields(const std::vector<QString> &fields)
{
    QString frame = u"MS"_s;
    for (const QString &field : fields) {
        frame += u"#"_s + field;
    }
    return frame + u"#%"_s;
}

// A message of the speaker that says Hello, with every field the server knows.
QString incoming(const Changes &changes = {}, std::size_t count = fieldCount)
{
    std::vector<QString> fields(fieldCount);
    fields.at(deskField) = u"1"_s;
    fields.at(characterField) = u"Phoenix"_s;
    fields.at(emoteField) = u"normal"_s;
    fields.at(textField) = u"Hello"_s;
    fields.at(positionField) = u"def"_s;
    fields.at(soundField) = u"1"_s;
    fields.at(emoteModifierField) = u"0"_s;
    fields.at(characterIdField) = QString::number(speaker);
    fields.at(soundDelayField) = u"0"_s;
    fields.at(shoutField) = u"0"_s;
    fields.at(evidenceField) = u"0"_s;
    fields.at(flipField) = u"0"_s;
    fields.at(realizationField) = u"0"_s;
    fields.at(colorField) = u"0"_s;
    fields.at(partnerIdField) = u"-1"_s;
    fields.at(offsetField) = u"0&0"_s;
    fields.at(partnerOffsetField) = u"0&0"_s;
    fields.at(partnerFlipField) = u"0"_s;
    fields.at(immediateField) = u"0"_s;
    fields.at(loopingField) = u"0"_s;
    fields.at(shakeField) = u"0"_s;
    fields.at(additiveField) = u"0"_s;
    fields.at(slideField) = u"0"_s;
    for (const auto &[field, value] : changes) {
        fields.at(field) = value;
    }
    fields.resize(count);
    return joinFields(fields);
}

const QString allFeatures = u"cccc_ic_support#flipping#looping_sfx#additive#effects#y_offset"_s;

OutgoingChatMessage hello()
{
    OutgoingChatMessage message;
    message.character = u"Phoenix"_s;
    message.characterId = ourCharacter;
    message.emote = u"normal"_s;
    message.text = u"Hello"_s;
    message.position = u"def"_s;
    return message;
}

// What a player of a server with every feature can say.
OutgoingChatMessage everything()
{
    OutgoingChatMessage message = hello();
    message.desk = ao2::DeskModifier::hide_during_preanim;
    message.preanimation = u"pre"_s;
    message.emoteModifier = ao2::EmoteModifier::preanim;
    message.sound = u"sfx1"_s;
    message.soundDelay = std::chrono::milliseconds(120);
    message.shout = ao2::ShoutModifier::custom;
    message.evidence = 4;
    message.isFlipped = true;
    message.hasRealization = true;
    message.textColor = ao2::TextColor::red;
    message.showname = u"Nick"_s;
    message.partnerId = 0;
    message.isSpeakerInFront = false;
    message.offset = {.x = 5, .y = -3};
    message.preanimationDoesNotWait = true;
    message.soundLoops = true;
    message.shakesScreen = true;
    message.frameEffects = {.shake = u"a^"_s, .realization = u"b^"_s, .sound = u"c^"_s};
    message.isAdditive = true;
    message.effect = {.name = u"fx"_s, .folder = u"folder"_s, .sound = u"snd"_s};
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
    void customShoutsAndBlipsAreReadWithTheirFeatures_data();
    void customShoutsAndBlipsAreReadWithTheirFeatures();
    void numbersOfNoMeaningAreReadAsAO2ClientDoes_data();
    void numbersOfNoMeaningAreReadAsAO2ClientDoes();
    void charactersOutsideTheListAreIgnored_data();
    void charactersOutsideTheListAreIgnored();
    void brokenMessagesAreDroppedWithoutHarm_data();
    void brokenMessagesAreDroppedWithoutHarm();
    void aLongMessageArrivesWhole();
    void messagesGoToTheirPlayers();
    void aMessageIsSentAsTheServerExpects_data();
    void aMessageIsSentAsTheServerExpects();
    void aServerOfJsonGetsJson();
    void customShoutsAndBlipsAreSentWithTheirFeatures_data();
    void customShoutsAndBlipsAreSentWithTheirFeatures();

private:
    void join(const QString &features);
    void receive(const QString &frame);
    // The frame as the server would send it when it speaks JSON.
    QString asJson(const QString &frame);
    std::vector<ChatMessage> messagesOf(const QString &frame, bool usesJson);

    std::unique_ptr<ServerProtocol> m_server;
    std::shared_ptr<PlayerSession> m_player;
    std::unique_ptr<ServerSession> m_session;
    QStringList m_sent;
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

void ChatMessageTest::receive(const QString &frame)
{
    const auto packet = m_server->receive(frame);
    QVERIFY2(packet.has_value(), packet ? "" : qPrintable(packet.error().reason));
    m_session->receive(*packet);
}

void ChatMessageTest::join(const QString &features)
{
    receive(u"ID#1#tsuserver3#1#%"_s);
    receive(u"FL#"_s + features + u"#%"_s);
    receive(u"SI#3#0#0#%"_s);
    receive(u"SC#Phoenix#Edgeworth#Maya#%"_s);
    m_sent.clear();
}

QString ChatMessageTest::asJson(const QString &frame)
{
    const auto packet = m_server->receive(frame);
    return ao2::writePacket(packet.value().packet, ao2::WireFormat::Json).value();
}

std::vector<ChatMessage> ChatMessageTest::messagesOf(const QString &frame, bool usesJson)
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
    QTest::addColumn<QString>("frame");
    QTest::addColumn<Check>("check");

    QTest::newRow("a plain message") << incoming() << Check([](const ChatMessage &message) {
        QCOMPARE(message.characterId, speaker);
        QCOMPARE(message.character, u"Phoenix"_s);
        QCOMPARE(message.emote, u"normal"_s);
        QCOMPARE(message.text, u"Hello"_s);
        QCOMPARE(message.position, u"def"_s);
        QCOMPARE(message.desk, ao2::DeskModifier::shown);
        QVERIFY(!message.preanimation);
        QVERIFY(!message.sound);
        QVERIFY(!message.evidence);
        QVERIFY(!message.partner);
        QVERIFY(!message.effect);
        QVERIFY(!message.frameEffects);
        QCOMPARE(message.shout, ao2::ShoutModifier::none);
        QCOMPARE(message.textColor, ao2::TextColor::white);
    });
    QTest::newRow("a position of the server's own")
        << incoming({{positionField, u"the gallery"_s}})
        << Check([](const ChatMessage &message) { QCOMPARE(message.position, u"the gallery"_s); });
    QTest::newRow("a message of no one") << incoming(
        {{characterIdField, u"-1"_s}}) << Check([](const ChatMessage &message) { QCOMPARE(message.characterId, -1); });
    QTest::newRow("only spaces is no text")
        << incoming({{textField, u" \t "_s}})
        << Check([](const ChatMessage &message) { QVERIFY(message.text.isEmpty()); });
    QTest::newRow("escaped text") << incoming({{textField, u"50<percent> <and> <num>1"_s}})
                                  << Check([](const ChatMessage &message) { QCOMPARE(message.text, u"50% & #1"_s); });
    QTest::newRow("a custom shout") << incoming({{shoutField, u"4"_s}}) << Check([](const ChatMessage &message) {
        QCOMPARE(message.shout, ao2::ShoutModifier::custom);
    });
    QTest::newRow("a shout") << incoming({{shoutField, u"2"_s}}) << Check([](const ChatMessage &message) {
        QCOMPARE(message.shout, ao2::ShoutModifier::objection);
    });
    QTest::newRow("a flipped speaker with colour")
        << incoming({{flipField, u"1"_s}, {colorField, u"3"_s}, {realizationField, u"1"_s}})
        << Check([](const ChatMessage &message) {
               QVERIFY(message.isFlipped);
               QVERIFY(message.hasRealization);
               QCOMPARE(message.textColor, ao2::TextColor::orange);
           });
    QTest::newRow("a mirrored speaker is not flipped, as in AO2-Client")
        << incoming({{flipField, u"2"_s}}) << Check([](const ChatMessage &message) { QVERIFY(!message.isFlipped); });
    QTest::newRow("a sound") << incoming(
        {{emoteModifierField, u"1"_s}, {soundField, u"gavel"_s}, {soundDelayField, u"3"_s}, {loopingField, u"1"_s}})
                             << Check([](const ChatMessage &message) {
                                    QVERIFY(message.sound);
                                    QCOMPARE(message.sound->name, u"gavel"_s);
                                    QCOMPARE(message.sound->delay, std::chrono::milliseconds(120));
                                    QVERIFY(message.sound->loops);
                                });
    QTest::newRow("a shake waits as long as the sound of a preanimation")
        << incoming({{emoteModifierField, u"1"_s}, {soundDelayField, u"3"_s}, {shakeField, u"1"_s}})
        << Check([](const ChatMessage &message) { QCOMPARE(message.shakes, QList{std::chrono::milliseconds(120)}); });
    QTest::newRow("a shake without a preanimation comes at once")
        << incoming({{emoteModifierField, u"0"_s}, {soundDelayField, u"3"_s}, {shakeField, u"1"_s}})
        << Check([](const ChatMessage &message) { QCOMPARE(message.shakes, QList{std::chrono::milliseconds(0)}); });
    QTest::newRow("a preanimation beside the text shakes twice")
        << incoming({{immediateField, u"1"_s}, {soundDelayField, u"3"_s}, {shakeField, u"1"_s}})
        << Check([](const ChatMessage &message) {
               QCOMPARE(message.shakes, (QList{std::chrono::milliseconds(0), std::chrono::milliseconds(120)}));
           });
    QTest::newRow("no sound without a preanimation")
        << incoming({{soundField, u"gavel"_s}}) << Check([](const ChatMessage &message) { QVERIFY(!message.sound); });
    QTest::newRow("without a speaker a sound comes at once")
        << incoming({{emoteField, QString()}, {soundField, u"gavel"_s}, {soundDelayField, u"3"_s}})
        << Check([](const ChatMessage &message) {
               QVERIFY(message.sound);
               QCOMPARE(message.sound->delay, std::chrono::milliseconds(0));
           });
    QTest::newRow("no sound by this name")
        << incoming({{soundField, u"0"_s}}) << Check([](const ChatMessage &message) { QVERIFY(!message.sound); });
    QTest::newRow("a negative delay is none")
        << incoming({{emoteModifierField, u"1"_s}, {soundField, u"gavel"_s}, {soundDelayField, u"-5"_s}})
        << Check([](const ChatMessage &message) {
               QVERIFY(message.sound);
               QCOMPARE(message.sound->delay, std::chrono::milliseconds(0));
           });
    QTest::newRow("a message of the extensions") << incoming({{shownameField, u"Nick"_s},
                                                              {offsetField, u"5&-3"_s},
                                                              {shakeField, u"1"_s},
                                                              {shakeFramesField, u"a^"_s},
                                                              {realizationFramesField, u"b^"_s},
                                                              {soundFramesField, u"c^"_s},
                                                              {additiveField, u"1"_s},
                                                              {effectField, u"rain|nature|drops.wav"_s}})
                                                 << Check([](const ChatMessage &message) {
                                                        QCOMPARE(message.showname, u"Nick"_s);
                                                        QCOMPARE(message.offset.x, 5);
                                                        QCOMPARE(message.offset.y, -3);
                                                        QVERIFY(!message.shakes.isEmpty());
                                                        QVERIFY(message.isAdditive);
                                                        QVERIFY(message.frameEffects);
                                                        QCOMPARE(message.frameEffects->shake, u"a^"_s);
                                                        QCOMPARE(message.frameEffects->realization, u"b^"_s);
                                                        QCOMPARE(message.frameEffects->sound, u"c^"_s);
                                                        QVERIFY(message.effect);
                                                        QCOMPARE(message.effect->name, u"rain"_s);
                                                        QCOMPARE(message.effect->folder, u"nature"_s);
                                                        QCOMPARE(message.effect->sound, u"drops.wav"_s);
                                                    });
    QTest::newRow("an effect takes the place of the flash")
        << incoming({{realizationField, u"1"_s}, {effectField, u"rain||"_s}})
        << Check([](const ChatMessage &message) { QVERIFY(!message.hasRealization); });
    QTest::newRow("an effect without a name does not")
        << incoming({{realizationField, u"1"_s}, {effectField, u"||"_s}}) << Check([](const ChatMessage &message) {
               QVERIFY(message.hasRealization);
               QVERIFY(!message.effect);
           });
    QTest::newRow("an offset without the second number")
        << incoming({{offsetField, u"7"_s}}) << Check([](const ChatMessage &message) {
               QCOMPARE(message.offset.x, 7);
               QCOMPARE(message.offset.y, 0);
           });
}

void ChatMessageTest::aMessageTellsWhatItMeans()
{
    QFETCH(QString, frame);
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

    QCOMPARE(messagesOf(incoming({{evidenceField, u"3"_s}}), false).front().evidence, std::optional(2));
    QVERIFY(!messagesOf(incoming({{evidenceField, u"0"_s}}), false).front().evidence);
    QVERIFY(!messagesOf(incoming({{evidenceField, u"-2"_s}}), true).front().evidence);
}

void ChatMessageTest::partnersStandBeforeOrBehindTheSpeaker_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<Changes>("changes");
    QTest::addColumn<bool>("hasPartner");
    QTest::addColumn<bool>("isSpeakerInFront");
    QTest::addColumn<bool>("isFlipped");

    const auto with = [](const Changes &more) {
        Changes changes{{partnerFolderField, u"Edgeworth"_s}, {partnerEmoteField, u"arms"_s}};
        changes.insert(more.begin(), more.end());
        return changes;
    };
    const QString flipping = allFeatures;
    const QString unflipped = u"cccc_ic_support"_s;

    QTest::newRow("in front") << flipping << with({{partnerIdField, u"0^0"_s}}) << true << true << false;
    QTest::newRow("behind") << flipping << with({{partnerIdField, u"0^1"_s}}) << true << false << false;
    QTest::newRow("without an order") << flipping << with({{partnerIdField, u"0"_s}}) << true << true << false;
    QTest::newRow("an order of no meaning") << flipping << with({{partnerIdField, u"0^7"_s}}) << true << true << false;
    QTest::newRow("flipped") << flipping << with({{partnerIdField, u"0"_s}, {partnerFlipField, u"1"_s}}) << true << true
                             << true;
    QTest::newRow("a server that does not flip")
        << unflipped << with({{partnerIdField, u"0"_s}, {partnerFlipField, u"1"_s}}) << true << true << false;
    QTest::newRow("no one") << flipping << with({{partnerIdField, u"-1"_s}}) << false << true << false;
    QTest::newRow("no folder") << flipping << Changes{{partnerIdField, u"0^1"_s}} << false << true << false;
}

void ChatMessageTest::partnersStandBeforeOrBehindTheSpeaker()
{
    QFETCH(QString, features);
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
            QCOMPARE(partner.folder, u"Edgeworth"_s);
            QCOMPARE(partner.emote, u"arms"_s);
            QCOMPARE(partner.isSpeakerInFront, isSpeakerInFront);
            QCOMPARE(partner.isFlipped, isFlipped);
        }
    }
}

void ChatMessageTest::emoteModifiersDecideWhatPlaysWhen_data()
{
    QTest::addColumn<QString>("modifier");
    QTest::addColumn<QString>("immediate");
    QTest::addColumn<QString>("preanimation");
    QTest::addColumn<bool>("isPlayed");
    QTest::addColumn<bool>("textWaits");
    QTest::addColumn<bool>("zooms");

    QTest::newRow("none") << u"0"_s << u"0"_s << u"pre"_s << false << false << false;
    QTest::newRow("together with the text") << u"0"_s << u"1"_s << u"pre"_s << true << false << false;
    QTest::newRow("before the text") << u"1"_s << u"0"_s << u"pre"_s << true << true << false;
    QTest::newRow("before the text, immediate counts for nothing")
        << u"1"_s << u"1"_s << u"pre"_s << true << true << false;
    QTest::newRow("old way of the same") << u"2"_s << u"0"_s << u"pre"_s << true << true << false;
    QTest::newRow("a number of no meaning") << u"3"_s << u"0"_s << u"pre"_s << false << false << false;
    QTest::newRow("another old way, which does not zoom") << u"4"_s << u"0"_s << u"pre"_s << true << true << false;
    QTest::newRow("zoom") << u"5"_s << u"0"_s << u"pre"_s << false << false << true;
    QTest::newRow("zoom together with the text") << u"5"_s << u"1"_s << u"pre"_s << true << false << true;
    QTest::newRow("zoom with preanimation") << u"6"_s << u"0"_s << u"pre"_s << true << true << true;
    QTest::newRow("no preanimation to wait for") << u"1"_s << u"0"_s << u""_s << false << false << false;
    QTest::newRow("a dash is no preanimation") << u"1"_s << u"0"_s << u"-"_s << false << false << false;
}

void ChatMessageTest::emoteModifiersDecideWhatPlaysWhen()
{
    QFETCH(QString, modifier);
    QFETCH(QString, immediate);
    QFETCH(QString, preanimation);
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
    QTest::addColumn<QString>("features");
    QTest::addColumn<std::size_t>("count");
    QTest::addColumn<bool>("isRead");

    QTest::newRow("a server of the extensions") << QString(allFeatures) << static_cast<std::size_t>(fieldCount) << true;
    QTest::newRow("a message of old on such") << QString(allFeatures) << oldFieldCount << false;
    QTest::newRow("a server without them") << u"flipping#effects"_s << static_cast<std::size_t>(fieldCount) << false;
}

void ChatMessageTest::featuresDecideWhatIsRead()
{
    QFETCH(QString, features);
    QFETCH(std::size_t, count);
    QFETCH(bool, isRead);
    join(features);

    const auto messages = messagesOf(incoming({{shownameField, u"Nick"_s},
                                               {partnerIdField, u"0"_s},
                                               {partnerFolderField, u"Edgeworth"_s},
                                               {immediateField, u"1"_s},
                                               {preanimationField, u"pre"_s},
                                               {offsetField, u"4&4"_s},
                                               {loopingField, u"1"_s},
                                               {soundField, u"gavel"_s},
                                               {shakeField, u"1"_s},
                                               {additiveField, u"1"_s},
                                               {effectField, u"rain||"_s}},
                                              count),
                                     false);

    QCOMPARE(messages.size(), 1UZ);
    const ChatMessage &message = messages.front();
    QCOMPARE(message.showname == u"Nick"_s, isRead);
    QCOMPARE(message.partner.has_value(), isRead);
    QCOMPARE(message.preanimation.has_value(), isRead);
    QCOMPARE(message.offset.x == 4, isRead);
    QCOMPARE(!message.shakes.isEmpty(), isRead);
    // It plays only with a preanimation, which needs the feature here.
    QCOMPARE(message.sound.has_value(), isRead);
    QCOMPARE(message.sound && message.sound->loops, isRead);
    QCOMPARE(message.isAdditive, isRead);
    QCOMPARE(message.effect.has_value(), isRead);
    // The first fifteen fields count on every server.
    QCOMPARE(message.text, u"Hello"_s);
}

// As in AO2-Client, a shout's name needs no feature, and the slide only what every field after the first ones needs.
void ChatMessageTest::customShoutsAndBlipsAreReadWithTheirFeatures_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<QString>("customShout");
    QTest::addColumn<QString>("blipName");
    QTest::addColumn<bool>("slides");

    const QString both = allFeatures + u"#customobjections#custom_blips"_s;
    QTest::newRow("both features") << both << u"holdit"_s << u"female"_s << true;
    QTest::newRow("only shouts") << allFeatures + u"#customobjections"_s << u"holdit"_s << QString() << true;
    QTest::newRow("only blips") << allFeatures + u"#custom_blips"_s << u"holdit"_s << u"female"_s << true;
    QTest::newRow("neither") << allFeatures << u"holdit"_s << QString() << true;
    QTest::newRow("in capitals") << allFeatures + u"#CustomObjections# Custom_Blips"_s << u"holdit"_s << u"female"_s
                                 << true;
    QTest::newRow("a server of old") << u"customobjections#custom_blips"_s << u"holdit"_s << QString() << false;
}

void ChatMessageTest::customShoutsAndBlipsAreReadWithTheirFeatures()
{
    QFETCH(QString, features);
    QFETCH(QString, customShout);
    QFETCH(QString, blipName);
    QFETCH(bool, slides);

    for (const bool usesJson : {false, true}) {
        init();
        join(features);
        const auto messages = messagesOf(
            incoming({{shoutField, u"4&holdit"_s}, {blipNameField, u"female"_s}, {slideField, u"1"_s}}), usesJson);
        QCOMPARE(messages.size(), 1UZ);
        const ChatMessage &message = messages.front();
        QCOMPARE(message.shout, ao2::ShoutModifier::custom);
        QCOMPARE(message.customShout, customShout);
        QCOMPARE(message.blipName, blipName);
        QCOMPARE(message.slides, slides);
    }
}

// The server's numbers that name nothing become what AO2-Client makes of them.
void ChatMessageTest::numbersOfNoMeaningAreReadAsAO2ClientDoes_data()
{
    QTest::addColumn<Changes>("changes");
    QTest::addColumn<Check>("check");

    QTest::newRow("a desk that is none of them")
        << Changes{{deskField, u"9"_s}}
        << Check([](const ChatMessage &message) { QCOMPARE(message.desk, ao2::DeskModifier::shown); });
    QTest::newRow("an emote modifier that is none of them")
        << Changes{{emoteModifierField, u"99"_s}, {preanimationField, u"pre"_s}}
        << Check([](const ChatMessage &message) {
               QVERIFY(!message.preanimation);
               QVERIFY(!message.zooms);
           });
    QTest::newRow("a shout that is none of them")
        << Changes{{shoutField, u"12"_s}}
        << Check([](const ChatMessage &message) { QCOMPARE(message.shout, ao2::ShoutModifier::none); });
    QTest::newRow("a colour that is none of them")
        << Changes{{colorField, u"77"_s}}
        << Check([](const ChatMessage &message) { QCOMPARE(message.textColor, ao2::TextColor::white); });
    QTest::newRow("an offset that is text")
        << Changes{{offsetField, u"left"_s}}
        << Check([](const ChatMessage &message) { QCOMPARE(message.offset, (ao2::Offset{.x = 0, .y = 0})); });
    QTest::newRow("a flag that is no flag")
        << Changes{{realizationField, u"maybe"_s}}
        << Check([](const ChatMessage &message) { QVERIFY(!message.hasRealization); });
    QTest::newRow("a delay that is no number")
        << Changes{{emoteModifierField, u"1"_s}, {soundField, u"gavel"_s}, {soundDelayField, u"abc"_s}}
        << Check([](const ChatMessage &message) {
               QVERIFY(message.sound);
               QCOMPARE(message.sound->delay, std::chrono::milliseconds(0));
           });
}

void ChatMessageTest::numbersOfNoMeaningAreReadAsAO2ClientDoes()
{
    QFETCH(Changes, changes);
    QFETCH(Check, check);
    join(allFeatures);

    const auto messages = messagesOf(incoming(changes), false);

    QCOMPARE(messages.size(), 1UZ);
    check(messages.front());
}

void ChatMessageTest::charactersOutsideTheListAreIgnored_data()
{
    QTest::addColumn<QString>("characterId");
    QTest::addColumn<bool>("isShown");

    QTest::newRow("the first") << u"0"_s << true;
    QTest::newRow("the last") << QString::number(characterCount - 1) << true;
    QTest::newRow("no one") << u"-1"_s << true;
    QTest::newRow("after the last") << QString::number(characterCount) << false;
    QTest::newRow("before no one") << u"-2"_s << false;
    QTest::newRow("far away") << u"2147483647"_s << false;
}

void ChatMessageTest::charactersOutsideTheListAreIgnored()
{
    QFETCH(QString, characterId);
    QFETCH(bool, isShown);

    for (const bool usesJson : {false, true}) {
        init();
        join(allFeatures);
        QCOMPARE(messagesOf(incoming({{characterIdField, characterId}}), usesJson).size(), isShown ? 1UZ : 0UZ);
    }
}

void ChatMessageTest::brokenMessagesAreDroppedWithoutHarm_data()
{
    QTest::addColumn<QString>("frame");

    QTest::newRow("a character that is no number") << incoming({{characterIdField, u"Phoenix"_s}});
    QTest::newRow("a character number that is too large") << incoming({{characterIdField, u"99999999999999999999"_s}});
    QTest::newRow("too few fields") << incoming({}, oldFieldCount - 1);
}

void ChatMessageTest::brokenMessagesAreDroppedWithoutHarm()
{
    QFETCH(QString, frame);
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

    const auto messages = messagesOf(incoming({{textField, QString(length, u'a')}}), false);

    QCOMPARE(messages.size(), 1UZ);
    QCOMPARE(messages.front().text.size(), length);
}

void ChatMessageTest::messagesGoToTheirPlayers()
{
    join(QString(allFeatures) + u"#several_players"_s);
    const std::shared_ptr<PlayerSession> second = PlayerSession::create(thread());
    m_session->addPlayer(second);
    receive(u"AP#7#%"_s);
    const QSignalSpy first(m_player.get(), &PlayerSession::chatMessageReceived);
    const QSignalSpy other(second.get(), &PlayerSession::chatMessageReceived);

    receive(incoming());
    QCOMPARE(first.size(), 1);
    QCOMPARE(other.size(), 1);

    receive(u"@7#"_s + incoming());
    QCOMPARE(first.size(), 1);
    QCOMPARE(other.size(), 2);
}

void ChatMessageTest::aMessageIsSentAsTheServerExpects_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<Change>("change");
    QTest::addColumn<QString>("frame");

    const auto nothing = Change([](OutgoingChatMessage &) { });
    const QString every = QString(allFeatures) + u"#deskmod#expanded_desk_mods#customobjections"_s;

    QTest::newRow("a server of old, which has a number where the flip goes")
        << u""_s << nothing << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("everything a server has")
        << every << Change([](OutgoingChatMessage &message) { message = everything(); })
        << QString(u"MS#2#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#4#5#1#1#2#Nick#0^1#5&-3#1#1#1#a^#b^#c^#1#"_s
                   u"fx|folder|snd#%"_s);
    QTest::newRow("less than everything")
        << u"deskmod#cccc_ic_support"_s << Change([](OutgoingChatMessage &message) { message = everything(); })
        << u"MS#1#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#0#5#2#1#2#Nick#0#5#1#%"_s;
    QTest::newRow("a flip where the server has it")
        << u"flipping"_s << Change([](OutgoingChatMessage &message) { message.isFlipped = true; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#1#0#0#%"_s;
    QTest::newRow("a server without the extensions leaves out their fields, as AO2-Client does")
        << u"effects"_s << Change([](OutgoingChatMessage &message) { message = everything(); })
        << u"MS#1#pre#Phoenix#normal#Hello#def#sfx1#1#2#3#0#5#2#1#2#fx|folder|snd#%"_s;
    QTest::newRow("no pair order without effects")
        << u"cccc_ic_support#flipping"_s << Change([](OutgoingChatMessage &message) {
               message.partnerId = 0;
               message.isSpeakerInFront = false;
           })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##0#0#0#%"_s;
    QTest::newRow("the speaker in front")
        << u"cccc_ic_support#flipping#effects"_s << Change([](OutgoingChatMessage &message) { message.partnerId = 0; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##0^0#0#0#||#%"_s;
    QTest::newRow("no pair with oneself") << u"cccc_ic_support#flipping"_s << Change([](OutgoingChatMessage &message) {
        message.partnerId = ourCharacter;
    }) << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##-1#0#0#%"_s;
    QTest::newRow("no pair that is no character")
        << u"cccc_ic_support#flipping"_s << Change([](OutgoingChatMessage &message) { message.partnerId = -1; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#0#0#0##-1#0#0#%"_s;
    QTest::newRow("a desk of the new kind on a server of the old")
        << u"deskmod"_s << Change([](OutgoingChatMessage &message) {
               message.desk = ao2::DeskModifier::hide_and_center_during_preanim;
           })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("a desk of the other new kind") << u"deskmod"_s << Change([](OutgoingChatMessage &message) {
        message.desk = ao2::DeskModifier::show_during_preanim;
    }) << u"MS#0##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("no desk to choose") << u""_s << Change([](OutgoingChatMessage &message) {
        message.desk = ao2::DeskModifier::hidden;
    }) << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("the emote modifiers of old")
        << u""_s << Change([](OutgoingChatMessage &message) { message.emoteModifier = ao2::EmoteModifier::unused_4; })
        << u"MS#1##Phoenix#normal#Hello#def#1#5#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("an objection that is a preanimation") << u""_s << Change([](OutgoingChatMessage &message) {
        message.emoteModifier = ao2::EmoteModifier::preanim_and_objection;
    }) << u"MS#1##Phoenix#normal#Hello#def#1#1#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("a zoom with preanimation stays") << u""_s << Change([](OutgoingChatMessage &message) {
        message.emoteModifier = ao2::EmoteModifier::objection_zoom;
    }) << u"MS#1##Phoenix#normal#Hello#def#1#6#2#0#0#0#2#0#0#%"_s;
    const auto addsPreanimation = Change([](OutgoingChatMessage &message) {
        message.emoteModifier = ao2::EmoteModifier::objection_zoom;
        message.addsPreanimationToZoom = true;
    });
    QTest::newRow("a preanimation for a zoom")
        << u"prezoom"_s << addsPreanimation << u"MS#1##Phoenix#normal#Hello#def#1#6#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("a preanimation for a zoom on an old server")
        << u""_s << addsPreanimation << u"MS#1##Phoenix#normal#Hello#def#1#5#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("evidence counts from one")
        << u""_s << Change([](OutgoingChatMessage &message) { message.evidence = 0; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#1#2#0#0#%"_s;
    QTest::newRow("evidence that is none")
        << u""_s << Change([](OutgoingChatMessage &message) { message.evidence = -4; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("a shout the server knows")
        << u""_s << Change([](OutgoingChatMessage &message) { message.shout = ao2::ShoutModifier::take_that; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#3#0#2#0#0#%"_s;
    QTest::newRow("the character's own custom shout")
        << u"customobjections"_s
        << Change([](OutgoingChatMessage &message) { message.shout = ao2::ShoutModifier::custom; })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#4#0#2#0#0#%"_s;
    QTest::newRow("a custom shout with a name that needs escaping")
        << u"customobjections"_s << Change([](OutgoingChatMessage &message) {
               message.shout = ao2::ShoutModifier::custom;
               message.customShout = u"No & #2"_s;
           })
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#4&No <and> <num>2#0#2#0#0#%"_s;
    QTest::newRow("a name without a custom shout") << u"customobjections"_s << Change([](OutgoingChatMessage &message) {
        message.shout = ao2::ShoutModifier::objection;
        message.customShout = u"holdit"_s;
    }) << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#2#0#2#0#0#%"_s;
    QTest::newRow("a sound is waited for in steps") << u""_s << Change([](OutgoingChatMessage &message) {
        message.sound = u"gavel"_s;
        message.soundDelay = std::chrono::milliseconds(119);
    }) << u"MS#1##Phoenix#normal#Hello#def#gavel#0#2#2#0#0#2#0#0#%"_s;
    QTest::newRow("a sound that is waited for before it begins is none")
        << u""_s << Change([](OutgoingChatMessage &message) {
               message.sound = u"gavel"_s;
               message.soundDelay = std::chrono::milliseconds(-400);
           })
        << u"MS#1##Phoenix#normal#Hello#def#gavel#0#2#0#0#0#2#0#0#%"_s;
    QTest::newRow("text that needs escaping")
        << u""_s << Change([](OutgoingChatMessage &message) { message.text = u"50% & #1 $"_s; })
        << u"MS#1##Phoenix#normal#50<percent> <and> <num>1 <dollar>#def#1#0#2#0#0#0#2#0#0#%"_s;
}

void ChatMessageTest::aMessageIsSentAsTheServerExpects()
{
    QFETCH(QString, features);
    QFETCH(Change, change);
    QFETCH(QString, frame);
    join(features);
    OutgoingChatMessage message = hello();
    change(message);

    m_player->sendChatMessage(message);

    QCOMPARE(m_sent.size(), 1UZ);
    QCOMPARE(m_sent.front(), frame);
}

void ChatMessageTest::aServerOfJsonGetsJson()
{
    join(QString(allFeatures) + u"#deskmod#customobjections"_s);
    receive(u"decryptor#json#%"_s);
    m_sent.clear();

    m_player->sendChatMessage(everything());

    QCOMPARE(m_sent.size(), 1UZ);
    const QJsonObject packet = QJsonDocument::fromJson(m_sent.front().toUtf8()).object();
    QCOMPARE(packet[u"$header"].toString(), u"MS"_s);
    QCOMPARE(packet[u"message"].toString(), u"Hello"_s);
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

void ChatMessageTest::customShoutsAndBlipsAreSentWithTheirFeatures_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<QString>("frame");

    // The first ten fields, then the shout, then the rest of what a server with every feature gets.
    const QString start = u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#"_s;
    const QString rest = u"#0#0#0#0##-1#0&0#0#0#0####0#||"_s;

    QTest::newRow("a shout with its name")
        << allFeatures + u"#customobjections"_s << start + u"4&holdit"_s + rest + u"#%"_s;
    QTest::newRow("a shout without the feature") << allFeatures << start + u"0"_s + rest + u"#%"_s;
    QTest::newRow("blip and slide") << allFeatures + u"#custom_blips"_s << start + u"0"_s + rest + u"#female#1#%"_s;
    QTest::newRow("a server with little else gets them after the first fields")
        << u"customobjections#custom_blips"_s
        << u"MS#1##Phoenix#normal#Hello#def#1#0#2#0#4&holdit#0#2#0#0#female#1#%"_s;
}

void ChatMessageTest::customShoutsAndBlipsAreSentWithTheirFeatures()
{
    QFETCH(QString, features);
    QFETCH(QString, frame);
    join(features);
    OutgoingChatMessage message = hello();
    message.shout = ao2::ShoutModifier::custom;
    message.customShout = u"holdit"_s;
    message.blipName = u"female"_s;
    message.slides = true;

    m_player->sendChatMessage(message);

    QCOMPARE(m_sent.size(), 1UZ);
    QCOMPARE(m_sent.front(), frame);
}

QTEST_GUILESS_MAIN(ChatMessageTest)
#include "tst_chatmessage.moc"
