// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../presence/discordstub.h"
#include "app/presence.h"

#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Presence;
using ao::config::Settings;
using ao::presence::stubs::DiscordStub;

class PresenceTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void nothingReachesDiscordUntilItIsTurnedOn();
    void turningItOffTakesTheActivityAway();
    void theServerShowsWithTheTimeOnIt();
    void aServerWithoutAPublicNameIsNotNamed();
    void theServerCanStayUnnamed();
    void leavingAServerLeadsBackToTheLobby();
    void thePlayerShowsAsFarAsTheyLike();
    void aNameLikeTheCharacterIsSaidOnce();

private:
    [[nodiscard]] QString details() const { return m_discord->activity().value(u"details"_s).toString(); }
    [[nodiscard]] QString state() const { return m_discord->activity().value(u"state"_s).toString(); }

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<DiscordStub> m_discord;
    std::unique_ptr<Presence> m_presence;
};

void PresenceTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_discord = std::make_unique<DiscordStub>();
    QVERIFY(m_discord->start());
    m_presence = std::make_unique<Presence>(*m_settings, QStringList{m_discord->address()});
}

void PresenceTest::cleanup()
{
    m_presence.reset();
    m_discord.reset();
    m_settings.reset();
}

void PresenceTest::nothingReachesDiscordUntilItIsTurnedOn()
{
    constexpr int enoughForAWrongMessage = 150;
    m_presence->enterServer(u"Phoenix Court"_s);
    QTest::qWait(enoughForAWrongMessage);
    QCOMPARE(m_discord->connections(), 0);

    m_settings->discordPresence.set(true);

    QTRY_COMPARE(details(), u"Phoenix Court"_s);
}

void PresenceTest::turningItOffTakesTheActivityAway()
{
    m_settings->discordPresence.set(true);
    QTRY_COMPARE(details(), u"In the lobby"_s);

    m_settings->discordPresence.set(false);

    QTRY_VERIFY(m_discord->activity().isEmpty());
    QTRY_VERIFY(!m_discord->isConnected());
}

void PresenceTest::theServerShowsWithTheTimeOnIt()
{
    m_settings->discordPresence.set(true);
    const qint64 before = QDateTime::currentSecsSinceEpoch();

    m_presence->enterServer(u"Phoenix Court"_s);

    QTRY_COMPARE(details(), u"Phoenix Court"_s);
    const qint64 start = m_discord->activity().value(u"timestamps"_s).toObject().value(u"start"_s).toInteger();
    QVERIFY(start >= before && start <= QDateTime::currentSecsSinceEpoch());
}

void PresenceTest::aServerWithoutAPublicNameIsNotNamed()
{
    m_settings->discordPresence.set(true);

    m_presence->enterServer({});

    QTRY_COMPARE(details(), u"In court"_s);
}

void PresenceTest::theServerCanStayUnnamed()
{
    m_settings->discordPresence.set(true);
    m_presence->enterServer(u"Phoenix Court"_s);
    QTRY_COMPARE(details(), u"Phoenix Court"_s);

    m_settings->discordServer.set(false);

    QTRY_COMPARE(details(), u"In court"_s);
}

void PresenceTest::leavingAServerLeadsBackToTheLobby()
{
    m_settings->discordPresence.set(true);
    m_presence->enterServer(u"Phoenix Court"_s);
    QTRY_COMPARE(details(), u"Phoenix Court"_s);

    m_presence->leaveServer();

    QTRY_COMPARE(details(), u"In the lobby"_s);
    QVERIFY(!m_discord->activity().contains(u"timestamps"_s));
}

void PresenceTest::thePlayerShowsAsFarAsTheyLike()
{
    m_settings->discordPresence.set(true);
    m_presence->enterServer(u"Phoenix Court"_s);
    QTRY_COMPARE(details(), u"Phoenix Court"_s);
    QCOMPARE(state(), QString());

    m_presence->setLocation({.character = u"Phoenix"_s, .showname = u"Nick"_s, .area = u"Courtroom 1"_s});
    QTRY_COMPARE(state(), u"Nick as Phoenix"_s);
    m_settings->discordArea.set(true);
    QTRY_COMPARE(state(), u"Nick as Phoenix — Courtroom 1"_s);
    m_settings->discordShowname.set(false);
    QTRY_COMPARE(state(), u"As Phoenix — Courtroom 1"_s);
    m_settings->discordCharacter.set(false);
    QTRY_COMPARE(state(), u"Courtroom 1"_s);

    // Nothing of it is taken along.
    m_presence->enterServer(u"Another Court"_s);
    QTRY_COMPARE(details(), u"Another Court"_s);
    QCOMPARE(state(), QString());
}

void PresenceTest::aNameLikeTheCharacterIsSaidOnce()
{
    m_settings->discordPresence.set(true);
    m_presence->enterServer(u"Phoenix Court"_s);

    m_presence->setLocation({.character = u"phoenix"_s, .showname = u"Phoenix"_s, .area = {}});

    QTRY_COMPARE(state(), u"Phoenix"_s);
}

QTEST_GUILESS_MAIN(PresenceTest)
#include "tst_presence.moc"
