// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "protocol/serverprotocol.h"

#include <QFile>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::protocol::LegacyFields;
using ao::protocol::LoginPacket;
using ao::protocol::OutgoingPacket;
using ao::protocol::ServerProtocol;

namespace {

QString headerOf(const ao2::PacketToClient &packet)
{
    const QString frame = ao2::writePacket(packet, ao2::WireFormat::Json).value();
    return ao2::readHeader(frame).value();
}

OutgoingPacket helloPacket(std::optional<int> player = {}, LegacyFields legacy = {})
{
    return {.player = player, .packet = ao2::HI{.hdid = u"hdid"_s, .extras = {}}, .legacy = std::move(legacy)};
}

OutgoingPacket chatPacket(const QString &message)
{
    return {
        .player = {}, .packet = ao2::CTToServer{.name = u"Phoenix"_s, .message = message, .extras = {}}, .legacy = {}};
}

} // namespace

class ServerProtocolTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void everyPacketAServerSendsArrivesAsItsType_data();
    void everyPacketAServerSendsArrivesAsItsType();
    void repliesUseFantaUntilTheServerUsesJson();
    void aJsonFrameSwitchesRepliesToJson();
    void areasAndSongsAreAskedForAsText();
    void theDecryptorGreetingCanAnnounceJson_data();
    void theDecryptorGreetingCanAnnounceJson();
    void aDamagedFrameDoesNotSwitchToJson();
    void escapedFieldsArriveUnescaped();
    void repliesAreEscaped();
    void marksNameThePlayer_data();
    void marksNameThePlayer();
    void repliesCarryThePlayerMark_data();
    void repliesCarryThePlayerMark();
    void aNegativePlayerCannotBeMarked();
    void playersAreAddedAndRemovedInBothForms();
    void serversOfOldGetFewerFields_data();
    void serversOfOldGetFewerFields();
    void jsonIgnoresWhatServersOfOldNeed();
    void looksAndGroupsAreAlwaysText();
    void aLoginIsWrittenInBothForms();
    void badFramesAreErrors_data();
    void badFramesAreErrors();
    void errorsNameTheirPacket();
};

// aolib's conformance vectors hold one example of every packet, in both wire forms.
void ServerProtocolTest::everyPacketAServerSendsArrivesAsItsType_data()
{
    QTest::addColumn<QString>("frame");
    QTest::addColumn<QString>("header");

    QFile file(QStringLiteral(AOLIB_VECTORS_FILE));
    QVERIFY(file.open(QIODevice::ReadOnly));
    const QJsonArray vectors = QJsonDocument::fromJson(file.readAll()).array();
    QVERIFY(!vectors.isEmpty());

    for (const auto &value : vectors) {
        const QJsonObject vector = value.toObject();
        if (vector[u"receiver"].toString() != u"client") {
            continue;
        }
        const QByteArray id = vector[u"id"].toString().toUtf8();
        const QString header = vector[u"header"].toString();
        const QString fanta = vector[u"fanta"].toString();
        const QString json
            = QString::fromUtf8(QJsonDocument(vector[u"json"].toObject()).toJson(QJsonDocument::Compact));
        const QByteArray fantaRow = id + " fanta";
        const QByteArray jsonRow = id + " json";
        // Some packets only exist as JSON.
        if (!vector[u"fanta"].isNull()) {
            QTest::newRow(fantaRow.constData()) << fanta << header;
        }
        QTest::newRow(jsonRow.constData()) << json << header;
    }
}

void ServerProtocolTest::everyPacketAServerSendsArrivesAsItsType()
{
    QFETCH(QString, frame);
    QFETCH(QString, header);

    ServerProtocol protocol;
    const auto packet = protocol.receive(frame);

    QVERIFY2(packet.has_value(), packet ? "" : qPrintable(packet.error().reason));
    QCOMPARE(headerOf(packet->packet), header);
}

void ServerProtocolTest::repliesUseFantaUntilTheServerUsesJson()
{
    const ServerProtocol protocol;

    const auto frame = protocol.encode(helloPacket());

    QVERIFY(frame.has_value());
    QCOMPARE(*frame, u"HI#hdid#%"_s);
}

void ServerProtocolTest::aJsonFrameSwitchesRepliesToJson()
{
    ServerProtocol protocol;

    QVERIFY(protocol.receive(uR"({"$header":"CT","name":"Judge","message":"Order!"})"_s).has_value());
    const auto frame = protocol.encode(helloPacket());

    QVERIFY(frame.has_value());
    QVERIFY(frame->startsWith(u'{'));
    QVERIFY(frame->contains(uR"("$header":"HI")"_s));
}

// Servers with an older aolib refuse the whole packet in JSON, for a field that they do not know.
void ServerProtocolTest::areasAndSongsAreAskedForAsText()
{
    ServerProtocol protocol;
    QVERIFY(protocol.receive(u"decryptor#json#%"_s).has_value());
    ao2::MusicEffects once;
    once.no_repeat = true;
    const auto frame = protocol.encode(
        {.player = {},
         .packet = ao2::MCToServer{.name = u"Lobby"_s, .char_id = 2, .showname = {}, .effects = once, .extras = {}},
         .legacy = {}});
    QVERIFY(frame.has_value());
    QCOMPARE(*frame, u"MC#Lobby#2##8#%"_s);
}

void ServerProtocolTest::theDecryptorGreetingCanAnnounceJson_data()
{
    QTest::addColumn<QString>("frame");
    QTest::addColumn<bool>("usesJson");

    QTest::newRow("upper case") << u"decryptor#JSON#%"_s << true;
    QTest::newRow("lower case") << u"decryptor#json#%"_s << true;
    QTest::newRow("legacy key") << u"decryptor#34#%"_s << false;
}

void ServerProtocolTest::theDecryptorGreetingCanAnnounceJson()
{
    QFETCH(QString, frame);
    QFETCH(bool, usesJson);

    ServerProtocol protocol;
    QVERIFY(protocol.receive(frame).has_value());

    QCOMPARE(protocol.usesJson(), usesJson);
}

void ServerProtocolTest::aDamagedFrameDoesNotSwitchToJson()
{
    ServerProtocol protocol;

    QVERIFY(!protocol.receive(uR"({"$header":"CT",)"_s).has_value());

    QVERIFY(!protocol.usesJson());
}

void ServerProtocolTest::escapedFieldsArriveUnescaped()
{
    ServerProtocol protocol;

    const auto packet = protocol.receive(u"CT#Phoenix#100<percent> <num>1 <and> <dollar>x#%"_s);

    QVERIFY(packet.has_value());
    const auto *chat = std::get_if<ao2::CTToClient>(&packet->packet);
    QVERIFY(chat != nullptr);
    QCOMPARE(chat->message, u"100% #1 & $x"_s);
}

void ServerProtocolTest::repliesAreEscaped()
{
    const ServerProtocol protocol;

    const auto frame = protocol.encode(chatPacket(u"100% #1 & $x"_s));

    QVERIFY(frame.has_value());
    QCOMPARE(*frame, u"CT#Phoenix#100<percent> <num>1 <and> <dollar>x#%"_s);
}

void ServerProtocolTest::marksNameThePlayer_data()
{
    QTest::addColumn<QString>("frame");
    QTest::addColumn<int>("player");
    constexpr int nobody = -1;
    constexpr int marked = 12;

    QTest::newRow("marked") << u"@12#CT#Judge#Order!#0#%"_s << marked;
    QTest::newRow("marked json") << uR"(@12#{"$header":"CT","name":"Judge","message":"#1"})"_s << marked;
    QTest::newRow("unmarked") << u"CT#@12#Order!#0#%"_s << nobody;
}

void ServerProtocolTest::marksNameThePlayer()
{
    QFETCH(QString, frame);
    QFETCH(int, player);
    ServerProtocol protocol;

    const auto received = protocol.receive(frame);

    QVERIFY(received.has_value());
    QCOMPARE(received->player.value_or(-1), player);
    QCOMPARE(headerOf(received->packet), u"CT"_s);
}

void ServerProtocolTest::repliesCarryThePlayerMark_data()
{
    QTest::addColumn<bool>("usesJson");
    QTest::addColumn<QString>("frame");

    QTest::newRow("text") << false << u"@4#HI#hdid#%"_s;
    QTest::newRow("json") << true << uR"(@4#{"$header":"HI","hdid":"hdid"})"_s;
}

void ServerProtocolTest::repliesCarryThePlayerMark()
{
    QFETCH(bool, usesJson);
    QFETCH(QString, frame);
    constexpr int number = 4;
    ServerProtocol protocol;
    if (usesJson) {
        QVERIFY(protocol.receive(u"decryptor#json#%"_s).has_value());
    }

    const auto encoded = protocol.encode(helloPacket(number));

    QVERIFY(encoded.has_value());
    QCOMPARE(*encoded, frame);
    // What the server reads back is the same packet for the same player.
    const auto marked = ao2::splitPlayerMark(*encoded);
    QCOMPARE(marked.player, std::optional(number));
    QVERIFY(ao2::readPacketToServer(marked.frame).has_value());
}

void ServerProtocolTest::aNegativePlayerCannotBeMarked()
{
    const ServerProtocol protocol;

    const auto frame = protocol.encode(helloPacket(-1));

    QVERIFY(!frame.has_value());
}

void ServerProtocolTest::playersAreAddedAndRemovedInBothForms()
{
    ServerProtocol protocol;
    constexpr int number = 4;
    const OutgoingPacket add{.player = {}, .packet = ao2::APToServer(), .legacy = {}};
    const OutgoingPacket remove{.player = number, .packet = ao2::RP(), .legacy = {}};
    QCOMPARE(protocol.encode(add).value(), u"AP#%"_s);
    QCOMPARE(protocol.encode(remove).value(), u"@4#RP#%"_s);

    const auto refused = protocol.receive(u"AP#-1#No <num>1#%"_s);
    const auto &refusal = std::get<ao2::APToClient>(refused.value().packet);
    QCOMPARE(refusal.refusal, u"No #1"_s);
    QCOMPARE(refusal.player_id, -1);

    const auto added = protocol.receive(uR"({"$header":"AP","player_id":4,"refusal":""})"_s);
    QCOMPARE(std::get<ao2::APToClient>(added.value().packet).player_id, number);
    QCOMPARE(protocol.encode(add).value(), uR"({"$header":"AP"})"_s);
    QCOMPARE(protocol.encode(remove).value(), uR"(@4#{"$header":"RP"})"_s);
}

void ServerProtocolTest::serversOfOldGetFewerFields_data()
{
    QTest::addColumn<LegacyFields>("legacy");
    QTest::addColumn<QString>("frame");

    // CT#name#message has two fields; the second is counted from 1.
    QTest::newRow("nothing changed") << LegacyFields{} << u"CT#Phoenix#hello#%"_s;
    QTest::newRow("the tail") << LegacyFields{.omitted = {{.first = 1}}, .replaced = {}} << u"CT#Phoenix#%"_s;
    QTest::newRow("all fields") << LegacyFields{.omitted = {{.first = 0}}, .replaced = {}} << u"CT#%"_s;
    QTest::newRow("the first") << LegacyFields{.omitted = {{.first = 0, .end = 1}}, .replaced = {}} << u"CT#hello#%"_s;
    QTest::newRow("a range beyond the packet")
        << LegacyFields{.omitted = {{.first = 5, .end = 9}}, .replaced = {}} << u"CT#Phoenix#hello#%"_s;
    QTest::newRow("one replaced") << LegacyFields{.omitted = {}, .replaced = {{1, u"bye"_s}}} << u"CT#Phoenix#bye#%"_s;
    QTest::newRow("a replacement that is left out")
        << LegacyFields{.omitted = {{.first = 1}}, .replaced = {{1, u"bye"_s}}} << u"CT#Phoenix#%"_s;
    QTest::newRow("a place beyond the packet")
        << LegacyFields{.omitted = {}, .replaced = {{7, u"bye"_s}}} << u"CT#Phoenix#hello#%"_s;
}

void ServerProtocolTest::serversOfOldGetFewerFields()
{
    QFETCH(LegacyFields, legacy);
    QFETCH(QString, frame);
    const ServerProtocol protocol;
    OutgoingPacket packet = chatPacket(u"hello"_s);
    packet.legacy = legacy;

    QCOMPARE(protocol.encode(packet).value(), frame);
}

void ServerProtocolTest::jsonIgnoresWhatServersOfOldNeed()
{
    ServerProtocol protocol;
    QVERIFY(protocol.receive(u"decryptor#json#%"_s).has_value());
    OutgoingPacket packet = chatPacket(u"hello"_s);
    packet.legacy = {.omitted = {{.first = 0}}, .replaced = {{0, u"x"_s}}};

    const QJsonObject json = QJsonDocument::fromJson(protocol.encode(packet).value().toUtf8()).object();

    QCOMPARE(json[u"name"].toString(), u"Phoenix"_s);
    QCOMPARE(json[u"message"].toString(), u"hello"_s);
}

void ServerProtocolTest::aLoginIsWrittenInBothForms()
{
    ServerProtocol protocol;
    constexpr int number = 4;
    OutgoingPacket login{.player = {}, .packet = LoginPacket{{u"root"_s, u"50% & <$#"_s}}, .legacy = {}};
    QCOMPARE(protocol.encode(login).value(), u"AUTH#root#50<percent> <and> <<dollar><num>#%"_s);
    login.player = number;
    QVERIFY(protocol.encode(login).value().startsWith(u"@4#AUTH#root#"));

    QVERIFY(protocol.receive(u"decryptor#json#%"_s).has_value());
    login.player.reset();
    QCOMPARE(protocol.encode(login).value(), uR"({"$header":"AUTH","credentials":["root","50% & <$#"]})"_s);
}

void ServerProtocolTest::looksAndGroupsAreAlwaysText()
{
    ServerProtocol protocol;
    QVERIFY(protocol.receive(u"decryptor#json#%"_s).has_value());
    const OutgoingPacket looks{.player = {},
                               .packet
                               = ao2::MEXToServer{.look = u"glow"_s, .text_effects = u"0.3.wave"_s, .extras = {}},
                               .legacy = {}};
    QCOMPARE(protocol.encode(looks).value(), u"MEX#glow#0.3.wave#%"_s);
    const OutgoingPacket request{.player = {}, .packet = ao2::MEXToServer{}, .legacy = {}};
    QVERIFY(protocol.encode(request).value().startsWith(u"MEX#"));
    const OutgoingPacket group{.player = {}, .packet = ao2::PGToServer{}, .legacy = {}};
    QCOMPARE(protocol.encode(group).value(), u"PG#%"_s);
    const OutgoingPacket place{.player = {},
                               .packet
                               = ao2::PGP{.offset = {.x = 20, .y = -5}, .flip = ao2::Flip::horizontal, .extras = {}},
                               .legacy = {}};
    QCOMPARE(protocol.encode(place).value(), u"PGP#20&-5#1#%"_s);
}

void ServerProtocolTest::badFramesAreErrors_data()
{
    QTest::addColumn<QString>("frame");

    QTest::newRow("empty") << QString();
    QTest::newRow("unknown header") << u"NOTAPACKET#1#%"_s;
    QTest::newRow("packet only a server reads") << u"HI#hdid#%"_s;
    QTest::newRow("broken json") << uR"({"$header":"CT",)"_s;
    QTest::newRow("json that is no object") << u"{}"_s;
    QTest::newRow("number field with text") << u"HP#defense#full#%"_s;
    QTest::newRow("number too large") << u"HP#1#99999999999999999999#%"_s;
    QTest::newRow("json number too large") << uR"({"$header":"HP","bar":"defense","value":1e300})"_s;
    QTest::newRow("json number with a fraction") << uR"({"$header":"HP","bar":"defense","value":1.5})"_s;
    QTest::newRow("a mark and nothing else") << u"@4#"_s;
    // Without a valid mark the whole frame is read, and "@x" is no header.
    QTest::newRow("a mark that is no number") << u"@x#CT#Judge#Order!#0#%"_s;
}

void ServerProtocolTest::badFramesAreErrors()
{
    QFETCH(QString, frame);

    ServerProtocol protocol;

    QVERIFY(!protocol.receive(frame).has_value());
}

void ServerProtocolTest::errorsNameTheirPacket()
{
    ServerProtocol protocol;

    const auto unknown = protocol.receive(u"NOTAPACKET#1#%"_s);
    const auto damaged = protocol.receive(u"HP#1#99999999999999999999#%"_s);

    QCOMPARE(unknown.error().header, u"NOTAPACKET"_s);
    QCOMPARE(damaged.error().header, u"HP"_s);
    QVERIFY(!damaged.error().reason.isEmpty());
}

QTEST_GUILESS_MAIN(ServerProtocolTest)
#include "tst_serverprotocol.moc"
