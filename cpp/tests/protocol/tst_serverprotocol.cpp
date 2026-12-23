#include "protocol/serverprotocol.h"

#include <QFile>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QTest>

#include <memory>
#include <string>

using ao::protocol::AddPlayer;
using ao::protocol::AddPlayerAnswer;
using ao::protocol::OutgoingPacket;
using ao::protocol::RemovePlayer;
using ao::protocol::ServerPacket;
using ao::protocol::ServerProtocol;

namespace {

std::string headerOf(const ServerPacket &packet)
{
    return std::visit([](const auto &typed) { return typed.header(); }, packet);
}

OutgoingPacket helloPacket()
{
    aolib::HI hello;
    hello.hdid = "hdid";
    return {.player = {}, .packet = std::make_shared<const aolib::HI>(hello)};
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
    void theDecryptorGreetingCanAnnounceJson_data();
    void theDecryptorGreetingCanAnnounceJson();
    void escapedFieldsArriveUnescaped();
    void repliesAreEscaped();
    void marksNameThePlayer_data();
    void marksNameThePlayer();
    void playersAreAddedAndRemovedInBothForms();
    void badFramesAreErrors_data();
    void badFramesAreErrors();
};

// aolib's conformance vectors hold one example of every packet, in both wire forms.
void ServerProtocolTest::everyPacketAServerSendsArrivesAsItsType_data()
{
    QTest::addColumn<QByteArray>("frame");
    QTest::addColumn<QByteArray>("header");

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
        const QByteArray header = vector[u"header"].toString().toUtf8();
        const QByteArray fanta = vector[u"fanta"].toString().toUtf8();
        const QByteArray json = QJsonDocument(vector[u"json"].toObject()).toJson(QJsonDocument::Compact);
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
    QFETCH(QByteArray, frame);
    QFETCH(QByteArray, header);

    ServerProtocol protocol;
    const auto packet = protocol.receive(frame.toStdString());

    QVERIFY2(packet.has_value(), packet ? "" : packet.error().reason.c_str());
    QCOMPARE(headerOf(packet->packet), header.toStdString());
}

void ServerProtocolTest::repliesUseFantaUntilTheServerUsesJson()
{
    const ServerProtocol protocol;

    const auto frame = protocol.encode(helloPacket());

    QVERIFY(frame.has_value());
    QCOMPARE(*frame, std::string("HI#hdid#%"));
}

void ServerProtocolTest::aJsonFrameSwitchesRepliesToJson()
{
    ServerProtocol protocol;

    QVERIFY(protocol.receive(R"({"$header":"CT","name":"Judge","message":"Order!"})").has_value());
    const auto frame = protocol.encode(helloPacket());

    QVERIFY(frame.has_value());
    QVERIFY(frame->starts_with('{'));
    QVERIFY(frame->contains(R"("$header":"HI")"));
}

void ServerProtocolTest::theDecryptorGreetingCanAnnounceJson_data()
{
    QTest::addColumn<QByteArray>("frame");
    QTest::addColumn<bool>("usesJson");

    QTest::newRow("upper case") << QByteArray("decryptor#JSON#%") << true;
    QTest::newRow("lower case") << QByteArray("decryptor#json#%") << true;
    QTest::newRow("legacy key") << QByteArray("decryptor#34#%") << false;
}

void ServerProtocolTest::theDecryptorGreetingCanAnnounceJson()
{
    QFETCH(QByteArray, frame);
    QFETCH(bool, usesJson);

    ServerProtocol protocol;
    QVERIFY(protocol.receive(frame.toStdString()).has_value());

    QCOMPARE(protocol.usesJson(), usesJson);
}

void ServerProtocolTest::escapedFieldsArriveUnescaped()
{
    ServerProtocol protocol;

    const auto packet = protocol.receive("CT#Phoenix#100<percent> <num>1 <and> <dollar>x#%");

    QVERIFY(packet.has_value());
    const auto *chat = std::get_if<aolib::CTToClient>(&packet->packet);
    QVERIFY(chat != nullptr);
    QCOMPARE(chat->message, std::string("100% #1 & $x"));
}

void ServerProtocolTest::repliesAreEscaped()
{
    const ServerProtocol protocol;
    aolib::CTToServer chat;
    chat.name = "Phoenix";
    chat.message = "100% #1 & $x";

    const auto frame = protocol.encode({.player = {}, .packet = std::make_shared<const aolib::CTToServer>(chat)});

    QVERIFY(frame.has_value());
    QCOMPARE(*frame, std::string("CT#Phoenix#100<percent> <num>1 <and> <dollar>x#%"));
}

void ServerProtocolTest::marksNameThePlayer_data()
{
    QTest::addColumn<std::string>("frame");
    QTest::addColumn<int>("player");
    constexpr int nobody = -1;
    constexpr int marked = 12;

    QTest::newRow("marked") << std::string("@12#CT#Judge#Order!#0#%") << marked;
    QTest::newRow("marked json") << std::string(R"(@12#{"$header":"CT","name":"Judge","message":"#1"})") << marked;
    QTest::newRow("unmarked") << std::string("CT#@12#Order!#0#%") << nobody;
}

void ServerProtocolTest::marksNameThePlayer()
{
    QFETCH(std::string, frame);
    QFETCH(int, player);
    ServerProtocol protocol;

    const auto received = protocol.receive(frame);

    QVERIFY(received.has_value());
    QCOMPARE(received->player.value_or(-1), player);
    QCOMPARE(headerOf(received->packet), "CT");
}

void ServerProtocolTest::playersAreAddedAndRemovedInBothForms()
{
    ServerProtocol protocol;
    constexpr int number = 4;
    QCOMPARE(protocol.encode({.player = {}, .packet = AddPlayer()}).value(), "AP#%");
    QCOMPARE(protocol.encode({.player = number, .packet = RemovePlayer()}).value(), "@4#RP#%");
    const auto refused = protocol.receive("AP#-1#No <num>1#%");
    QCOMPARE(std::get<AddPlayerAnswer>(refused.value().packet).refusal, "No #1");
    QVERIFY(!std::get<AddPlayerAnswer>(refused.value().packet).player.has_value());

    const auto added = protocol.receive(R"({"$header":"AP","player_id":4,"refusal":""})");
    QCOMPARE(std::get<AddPlayerAnswer>(added.value().packet).player, number);
    QVERIFY(protocol.receive(R"({"$header":"CT","name":"Judge","message":"Order!"})").has_value());
    QCOMPARE(protocol.encode({.player = number, .packet = RemovePlayer()}).value(), R"(@4#{"$header":"RP"})");
}

void ServerProtocolTest::badFramesAreErrors_data()
{
    QTest::addColumn<QByteArray>("frame");

    QTest::newRow("empty") << QByteArray();
    QTest::newRow("unknown header") << QByteArray("NOTAPACKET#1#%");
    QTest::newRow("packet only a server reads") << QByteArray("HI#hdid#%");
    QTest::newRow("broken json") << QByteArray(R"({"$header":"CT",)");
    QTest::newRow("number field with text") << QByteArray("HP#defense#full#%");
    QTest::newRow("number too large") << QByteArray("HP#1#99999999999999999999#%");
    QTest::newRow("json number too large") << QByteArray(R"({"$header":"HP","bar":"defense","value":1e300})");
    QTest::newRow("invalid UTF-8") << QByteArray("{\"$header\":\"CT\",\"name\":\"\xff\",\"message\":\"\"}");
}

void ServerProtocolTest::badFramesAreErrors()
{
    QFETCH(QByteArray, frame);

    ServerProtocol protocol;

    QVERIFY(!protocol.receive(frame.toStdString()).has_value());
}

QTEST_GUILESS_MAIN(ServerProtocolTest)
#include "tst_serverprotocol.moc"
