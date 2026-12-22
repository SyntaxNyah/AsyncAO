#include "protocol/serverprotocol.h"

#include <QFile>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QTest>

using ao::protocol::ServerPacket;
using ao::protocol::ServerProtocol;

namespace {

std::string headerOf(const ServerPacket &packet)
{
    return std::visit([](const auto &typed) { return typed.header(); }, packet);
}

aolib::HI helloPacket()
{
    aolib::HI hello;
    hello.hdid = "hdid";
    return hello;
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
        QTest::newRow(fantaRow.constData()) << fanta << header;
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
    QCOMPARE(headerOf(*packet), header.toStdString());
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
    const auto *chat = std::get_if<aolib::CTToClient>(&*packet);
    QVERIFY(chat != nullptr);
    QCOMPARE(chat->message, std::string("100% #1 & $x"));
}

void ServerProtocolTest::repliesAreEscaped()
{
    const ServerProtocol protocol;
    aolib::CTToServer chat;
    chat.name = "Phoenix";
    chat.message = "100% #1 & $x";

    const auto frame = protocol.encode(chat);

    QVERIFY(frame.has_value());
    QCOMPARE(*frame, std::string("CT#Phoenix#100<percent> <num>1 <and> <dollar>x#%"));
}

void ServerProtocolTest::badFramesAreErrors_data()
{
    QTest::addColumn<QByteArray>("frame");

    QTest::newRow("empty") << QByteArray();
    QTest::newRow("unknown header") << QByteArray("NOTAPACKET#1#%");
    QTest::newRow("packet only a server reads") << QByteArray("HI#hdid#%");
    QTest::newRow("broken json") << QByteArray(R"({"$header":"CT",)");
    QTest::newRow("number field with text") << QByteArray("HP#defense#full#%");
}

void ServerProtocolTest::badFramesAreErrors()
{
    QFETCH(QByteArray, frame);

    ServerProtocol protocol;

    QVERIFY(!protocol.receive(frame.toStdString()).has_value());
}

QTEST_GUILESS_MAIN(ServerProtocolTest)
#include "tst_serverprotocol.moc"
