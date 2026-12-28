// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "discordstub.h"
#include "presence/discordconnection.h"

#include <QRandomGenerator>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::presence::Activity;
using ao::presence::DiscordConnection;
using ao::presence::stubs::DiscordStub;

namespace {

constexpr std::chrono::milliseconds shortRetry{50};
// For tests in which an answer that is late on a busy computer must not count as missing.
constexpr std::chrono::milliseconds longerRetry{1000};
constexpr std::chrono::milliseconds enoughForAWrongMessage{150};

Activity court(const QString &name)
{
    return {.details = name, .state = {}, .start = {}};
}

} // namespace

class DiscordConnectionTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void anActivityReachesDiscord();
    void discordIsFoundAtAnyAddress();
    void discordCanStartLater();
    void aLostConnectionComesBackWithTheActivity();
    void anUnansweredGreetingIsTriedAgain();
    void onlyTheNewestActivityFollowsAnAnswer();
    void nothingTakesTheActivityAwayAndEndsTheConnection();
    void withoutAnActivityDiscordIsNotLookedFor();
    void aRefusalDoesNotRepeatTheActivity();
    void aPingIsAnswered();
    void textsKeepDiscordsLimits_data();
    void textsKeepDiscordsLimits();
    void damagedFramesAreSurvived_data();
    void damagedFramesAreSurvived();
    void randomBytesAreSurvived();

private:
    std::unique_ptr<DiscordStub> m_discord;
};

void DiscordConnectionTest::init()
{
    m_discord = std::make_unique<DiscordStub>();
}

void DiscordConnectionTest::anActivityReachesDiscord()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()});
    const QDateTime start = QDateTime::fromSecsSinceEpoch(1'700'000'000);

    connection.show(Activity{.details = u"Phoenix Court"_s, .state = u"Trial"_s, .start = start});

    QTRY_COMPARE(m_discord->frames().size(), 2);
    const auto &greeting = m_discord->frames().constFirst();
    QCOMPARE(greeting.opcode, 0U);
    QCOMPARE(greeting.content, QJsonObject({{u"v"_s, 1}, {u"client_id"_s, u"123"_s}}));
    const auto &command = m_discord->frames().constLast();
    QCOMPARE(command.opcode, 1U);
    QCOMPARE(command.content.value(u"cmd"_s).toString(), u"SET_ACTIVITY"_s);
    QCOMPARE(command.content.value(u"args"_s).toObject().value(u"pid"_s).toInteger(),
             QCoreApplication::applicationPid());
    const QJsonObject activity = m_discord->activity();
    QCOMPARE(activity.value(u"details"_s).toString(), u"Phoenix Court"_s);
    QCOMPARE(activity.value(u"state"_s).toString(), u"Trial"_s);
    QCOMPARE(activity.value(u"timestamps"_s).toObject().value(u"start"_s).toInteger(), start.toSecsSinceEpoch());
}

void DiscordConnectionTest::discordIsFoundAtAnyAddress()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {DiscordStub().address(), DiscordStub().address(), m_discord->address()});

    connection.show(court(u"Phoenix Court"_s));

    QTRY_COMPARE(m_discord->frames().size(), 2);
}

void DiscordConnectionTest::discordCanStartLater()
{
    DiscordConnection connection(u"123"_s, {m_discord->address()}, shortRetry);
    connection.show(court(u"Phoenix Court"_s));

    QVERIFY(m_discord->start());

    QTRY_COMPARE(m_discord->activity().value(u"details"_s).toString(), u"Phoenix Court"_s);
}

void DiscordConnectionTest::aLostConnectionComesBackWithTheActivity()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()}, longerRetry);
    connection.show(court(u"Phoenix Court"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);

    m_discord->disconnect();

    QTRY_COMPARE(m_discord->frames().size(), 4);
    QCOMPARE(m_discord->connections(), 2);
    QCOMPARE(m_discord->activity().value(u"details"_s).toString(), u"Phoenix Court"_s);
}

void DiscordConnectionTest::anUnansweredGreetingIsTriedAgain()
{
    QVERIFY(m_discord->start());
    m_discord->answerAll(false);
    DiscordConnection connection(u"123"_s, {m_discord->address()}, shortRetry);
    connection.show(court(u"Phoenix Court"_s));
    QTRY_VERIFY(m_discord->connections() >= 2);

    m_discord->answerAll(true);

    QTRY_COMPARE(m_discord->activity().value(u"details"_s).toString(), u"Phoenix Court"_s);
}

void DiscordConnectionTest::onlyTheNewestActivityFollowsAnAnswer()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()});
    connection.show(court(u"First"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);
    QTest::qWait(enoughForAWrongMessage);
    m_discord->answerAll(false);
    connection.show(court(u"Second"_s));
    QTRY_COMPARE(m_discord->frames().size(), 3);

    connection.show(court(u"Third"_s));
    connection.show(court(u"Fourth"_s));
    QTest::qWait(enoughForAWrongMessage);
    QCOMPARE(m_discord->frames().size(), 3);
    m_discord->answerAll(true);
    m_discord->send(1, "{}");

    QTRY_COMPARE(m_discord->activity().value(u"details"_s).toString(), u"Fourth"_s);
    QCOMPARE(m_discord->frames().size(), 4);
}

void DiscordConnectionTest::nothingTakesTheActivityAwayAndEndsTheConnection()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()}, longerRetry);
    connection.show(court(u"Phoenix Court"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);

    connection.show(std::nullopt);

    QTRY_COMPARE(m_discord->frames().size(), 3);
    QVERIFY(!m_discord->frames().constLast().content.value(u"args"_s).toObject().contains(u"activity"_s));
    QTRY_VERIFY(!m_discord->isConnected());
    QTest::qWait(longerRetry + enoughForAWrongMessage);
    QCOMPARE(m_discord->connections(), 1);
}

void DiscordConnectionTest::withoutAnActivityDiscordIsNotLookedFor()
{
    DiscordConnection connection(u"123"_s, {m_discord->address()}, shortRetry);
    connection.show(court(u"Phoenix Court"_s));
    connection.show(std::nullopt);
    QVERIFY(m_discord->start());

    QTest::qWait(enoughForAWrongMessage);

    QCOMPARE(m_discord->connections(), 0);
}

void DiscordConnectionTest::aRefusalDoesNotRepeatTheActivity()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()});
    connection.show(court(u"Phoenix Court"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);
    QTest::qWait(enoughForAWrongMessage);
    m_discord->answerAll(false);
    connection.show(court(u"Cinder Hall"_s));
    QTRY_COMPARE(m_discord->frames().size(), 3);
    QTest::ignoreMessage(QtWarningMsg, R"(Discord refused the activity: "child \"activity\" fails")");

    m_discord->send(1, R"({"evt":"ERROR","data":{"message":"child \"activity\" fails"}})");
    QTest::qWait(enoughForAWrongMessage);
    QCOMPARE(m_discord->frames().size(), 3);

    // It is sent only once the refusal has arrived.
    connection.show(court(u"Another Hall"_s));
    QTRY_COMPARE(m_discord->frames().size(), 4);
    QCOMPARE(m_discord->activity().value(u"details"_s).toString(), u"Another Hall"_s);
    QCOMPARE(m_discord->connections(), 1);
}

void DiscordConnectionTest::aPingIsAnswered()
{
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()});
    connection.show(court(u"Phoenix Court"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);
    m_discord->answerAll(false);

    m_discord->send(3, R"({"count":7})");

    QTRY_COMPARE(m_discord->frames().size(), 3);
    QCOMPARE(m_discord->frames().constLast().opcode, 4U);
    QCOMPARE(m_discord->frames().constLast().content, QJsonObject({{u"count"_s, 7}}));
}

void DiscordConnectionTest::textsKeepDiscordsLimits_data()
{
    constexpr qsizetype most = 128;
    QTest::addColumn<QString>("name");
    QTest::addColumn<QString>("shown");
    QTest::newRow("too short") << u"A"_s << QString();
    QTest::newRow("only spaces") << u"    "_s << QString();
    QTest::newRow("shortest") << u"AO"_s << u"AO"_s;
    QTest::newRow("too long") << QString(most + 1, u'x') << QString(most, u'x');
}

void DiscordConnectionTest::textsKeepDiscordsLimits()
{
    QFETCH(QString, name);
    QFETCH(QString, shown);
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()});

    connection.show(court(name));

    QTRY_COMPARE(m_discord->frames().size(), 2);
    QCOMPARE(m_discord->activity().value(u"details"_s).toString(), shown);
    QCOMPARE(m_discord->activity().contains(u"details"_s), !shown.isEmpty());
}

void DiscordConnectionTest::damagedFramesAreSurvived_data()
{
    QTest::addColumn<QByteArray>("bytes");
    QTest::addColumn<QByteArray>("warning");
    QTest::newRow("too large") << "\x01\x00\x00\x00\xff\xff\xff\xff"_ba << "Discord sent a frame that is too large"_ba;
    QTest::newRow("closed by Discord") << "\x02\x00\x00\x00\x10\x00\x00\x00{\"message\":\"no\"}"_ba
                                       << "Discord ended the connection: \"no\""_ba;
    QTest::newRow("no JSON") << "\x01\x00\x00\x00\x03\x00\x00\x00{{{"_ba << QByteArray();
    QTest::newRow("unknown opcode") << "\x09\x00\x00\x00\x00\x00\x00\x00"_ba << QByteArray();
}

void DiscordConnectionTest::damagedFramesAreSurvived()
{
    QFETCH(QByteArray, bytes);
    QFETCH(QByteArray, warning);
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()}, shortRetry);
    connection.show(court(u"Phoenix Court"_s));
    QTRY_COMPARE(m_discord->frames().size(), 2);
    if (!warning.isEmpty()) {
        QTest::ignoreMessage(QtWarningMsg, warning.constData());
    }

    m_discord->sendRaw(bytes);
    QTest::qWait(enoughForAWrongMessage);
    connection.show(court(u"Cinder Hall"_s));

    QTRY_COMPARE(m_discord->activity().value(u"details"_s).toString(), u"Cinder Hall"_s);
}

void DiscordConnectionTest::randomBytesAreSurvived()
{
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 100;
    constexpr int longest = 64;
    // Most of what is sent has a possible opcode and length, so that it gets past the header.
    constexpr quint32 opcodes = 6;
    QTest::failOnWarning(QRegularExpression(u"QLocalSocket|QIODevice"_s));
    QRandomGenerator random(seed);
    QVERIFY(m_discord->start());
    DiscordConnection connection(u"123"_s, {m_discord->address()}, shortRetry);
    connection.show(court(u"Phoenix Court"_s));

    for (int round = 0; round < rounds; ++round) {
        QTRY_VERIFY(m_discord->isConnected());
        QByteArray bytes(random.bounded(longest), Qt::Uninitialized);
        for (char &byte : bytes) {
            byte = static_cast<char>(random.bounded(256));
        }
        m_discord->send(random.bounded(opcodes), bytes);
        QCoreApplication::processEvents();
    }
    connection.show(court(u"Cinder Hall"_s));

    QTRY_COMPARE(m_discord->activity().value(u"details"_s).toString(), u"Cinder Hall"_s);
}

QTEST_GUILESS_MAIN(DiscordConnectionTest)
#include "tst_discordconnection.moc"
