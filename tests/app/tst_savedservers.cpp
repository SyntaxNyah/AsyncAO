// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/savedservers.h"

#include <QRandomGenerator>
#include <QTemporaryDir>
#include <QTest>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::SavedServer;
using ao::app::SavedServers;
using ao::config::Settings;

namespace {

SavedServer server(const QString &name, const QString &address)
{
    return {.name = name, .url = QUrl(address), .description = {}};
}

} // namespace

class SavedServersTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void theySurviveARestart();
    void savingAgainChangesTheName();
    void changing();
    void moving();
    void sharing();
    void theLastVisitComesFirst();
    void damagedTexts();

private:
    [[nodiscard]] QString names() const;
    void saveThree();

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<SavedServers> m_servers;
};

void SavedServersTest::init()
{
    m_servers.reset();
    m_settings.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_servers = std::make_unique<SavedServers>(*m_settings);
}

QString SavedServersTest::names() const
{
    QStringList names;
    for (const SavedServer &each : m_servers->saved()) {
        names.append(each.name);
    }
    return names.join(u' ');
}

void SavedServersTest::saveThree()
{
    m_servers->save(server(u"a"_s, u"ws://a.example:1"_s));
    m_servers->save(server(u"b"_s, u"ws://b.example:1"_s));
    m_servers->save(server(u"c"_s, u"wss://c.example:1"_s));
}

void SavedServersTest::theySurviveARestart()
{
    saveThree();
    m_servers->visited({.name = u"b"_s, .url = QUrl(u"ws://b.example:1"_s), .at = QDateTime::fromSecsSinceEpoch(1000)});
    m_servers.reset();
    m_settings.reset();

    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_servers = std::make_unique<SavedServers>(*m_settings);

    QCOMPARE(names(), u"a b c"_s);
    QCOMPARE(m_servers->visits().size(), 1);
    QCOMPARE(m_servers->visits().constFirst().at.toSecsSinceEpoch(), 1000);
}

void SavedServersTest::savingAgainChangesTheName()
{
    saveThree();
    m_servers->save(server(u"new"_s, u"ws://b.example:1"_s));
    QCOMPARE(names(), u"a new c"_s);
    m_servers->remove(QUrl(u"ws://a.example:1"_s));
    QCOMPARE(names(), u"new c"_s);
}

void SavedServersTest::changing()
{
    saveThree();
    const QUrl url(u"ws://b.example:1"_s);
    QVERIFY(m_servers->change(url, server(u"B"_s, u"ws://b.example:2"_s)));
    QCOMPARE(names(), u"a B c"_s);
    QVERIFY(!m_servers->change(url, server(u"gone"_s, u"ws://b.example:3"_s)));
    QVERIFY(!m_servers->change(QUrl(u"ws://b.example:2"_s), server(u"taken"_s, u"ws://a.example:1"_s)));
    QCOMPARE(names(), u"a B c"_s);
}

void SavedServersTest::moving()
{
    saveThree();
    m_servers->move(QUrl(u"ws://a.example:1"_s), 1);
    QCOMPARE(names(), u"b a c"_s);
    m_servers->move(QUrl(u"wss://c.example:1"_s), -10);
    QCOMPARE(names(), u"c b a"_s);
    m_servers->move(QUrl(u"wss://c.example:1"_s), 10);
    QCOMPARE(names(), u"b a c"_s);
    m_servers->move(QUrl(u"ws://unknown.example:1"_s), 1);
    QCOMPARE(names(), u"b a c"_s);
}

void SavedServersTest::sharing()
{
    saveThree();
    const QByteArray text = m_servers->asText();
    QCOMPARE(m_servers->addFromText(text), 0);
    m_servers->remove(QUrl(u"ws://a.example:1"_s));
    QCOMPARE(m_servers->addFromText(text), 1);
    QCOMPARE(names(), u"b c a"_s);

    // As AsyncAO 2 writes it; what is no server is left out.
    const QByteArray others = "[{\"name\":\"d\",\"url\":\"ws://d.example:1\"},{\"name\":\"bad\",\"url\":\"http://x\"},"
                              "7,{\"url\":\"ws://e.example:1\"}]";
    QCOMPARE(m_servers->addFromText(others), 2);
    QCOMPARE(names(), u"b c a d e.example:1"_s);
    QCOMPARE(m_servers->addFromText("{}"), std::nullopt);
    QCOMPARE(m_servers->addFromText("hello"), std::nullopt);
}

void SavedServersTest::theLastVisitComesFirst()
{
    for (int i = 0; i < SavedServers::mostVisits + 5; ++i) {
        m_servers->visited({.name = QString::number(i),
                            .url = QUrl(u"ws://%1.example:1"_s.arg(i)),
                            .at = QDateTime::fromSecsSinceEpoch(i)});
    }
    QCOMPARE(m_servers->visits().size(), SavedServers::mostVisits);
    QCOMPARE(m_servers->visits().constFirst().name, QString::number(SavedServers::mostVisits + 4));

    m_servers->visited({.name = u"again"_s, .url = QUrl(u"ws://50.example:1"_s), .at = QDateTime::currentDateTime()});
    QCOMPARE(m_servers->visits().constFirst().name, u"again"_s);
    QCOMPARE(m_servers->visits().size(), SavedServers::mostVisits);
}

// The text comes from the clipboard, so it can be anything.
void SavedServersTest::damagedTexts()
{
    saveThree();
    const QByteArray whole = m_servers->asText();
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 2'000;
    constexpr int mostChanges = 6;
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QByteArray text = whole.first(random.bounded(2) == 0 ? whole.size() : random.bounded(whole.size()));
        for (int i = random.bounded(mostChanges); i > 0 && !text.isEmpty(); --i) {
            text[random.bounded(text.size())] = static_cast<char>(random.bounded(256));
        }
        (void)m_servers->addFromText(text);
        const auto saved = m_servers->saved();
        QVERIFY(saved.size() <= SavedServers::mostSaved);
        QVERIFY(std::ranges::all_of(
            saved, [](const SavedServer &each) { return !each.name.isEmpty() && !each.url.host().isEmpty(); }));
    }
}

QTEST_GUILESS_MAIN(SavedServersTest)
#include "tst_savedservers.moc"
