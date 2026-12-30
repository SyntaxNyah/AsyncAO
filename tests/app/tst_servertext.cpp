// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/servertext.h"

#include <QRandomGenerator>
#include <QTest>
#include <QUrl>

using namespace Qt::StringLiterals;

class ServerTextTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void oneLine_data();
    void oneLine();
    void wordsKnowTheirLinks();
    void visits_data();
    void visits();
    void randomTexts();
};

void ServerTextTest::oneLine_data()
{
    QTest::addColumn<QString>("description");
    QTest::addColumn<QString>("line");
    QTest::newRow("empty") << QString() << QString();
    QTest::newRow("lines") << u"  First  line \n\n second"_s << u"First line · second"_s;
    QTest::newRow("no dot after a full stop") << u"First.\nSecond"_s << u"First. Second"_s;
    QTest::newRow("a link is its host") << u"Read the rules at https://www.example.org/rules, please"_s
                                        << u"Read the rules at example.org, please"_s;
    QTest::newRow("only a label and a link")
        << u"Trials all day.\nDiscord:https://discord.gg/x"_s << u"Trials all day."_s;
    QTest::newRow("a label alone stays") << u"Discord: https://discord.gg/x"_s << u"Discord: discord.gg"_s;
    QTest::newRow("only a link") << u"https://example.org"_s << QString();
}

void ServerTextTest::oneLine()
{
    QFETCH(QString, description);
    QFETCH(QString, line);
    QCOMPARE(ao::app::onOneLine(ao::app::tidied(description)), line);
}

void ServerTextTest::wordsKnowTheirLinks()
{
    const auto words
        = ao::app::wordsOf(u"See (https://example.org/a).\nwww.example.org javascript:alert(1) file:///c"_s);
    QCOMPARE(words.size(), 5);
    QCOMPARE(words.at(0).link, QString());
    QCOMPARE(words.at(1).text, u"(https://example.org/a)."_s);
    QCOMPARE(words.at(1).link, u"https://example.org/a"_s);
    QVERIFY(!words.at(1).startsLine);
    QCOMPARE(words.at(2).link, u"https://www.example.org"_s);
    QVERIFY(words.at(2).startsLine);
    QCOMPARE(words.at(3).link, QString());
    QCOMPARE(words.at(4).link, QString());
}

void ServerTextTest::visits_data()
{
    QTest::addColumn<QDate>("day");
    QTest::addColumn<QString>("text");
    QTest::newRow("today") << QDate(2026, 12, 23) << u"today"_s;
    // Clocks can be wrong.
    QTest::newRow("tomorrow") << QDate(2026, 12, 24) << u"today"_s;
    QTest::newRow("yesterday") << QDate(2026, 12, 22) << u"yesterday"_s;
    QTest::newRow("days") << QDate(2026, 12, 17) << u"6 days ago"_s;
    QTest::newRow("last week") << QDate(2026, 12, 16) << u"last week"_s;
    QTest::newRow("weeks") << QDate(2026, 12, 9) << u"2 weeks ago"_s;
    QTest::newRow("this year") << QDate(2026, 3, 1) << u"in March"_s;
    QTest::newRow("another year") << QDate(2024, 3, 1) << u"in March 2024"_s;
}

void ServerTextTest::visits()
{
    QFETCH(QDate, day);
    QFETCH(QString, text);
    QCOMPARE(ao::app::visitedWhen(day, QDate(2026, 12, 23)), text);
}

// Anybody can put a server on the public list and write its text.
void ServerTextTest::randomTexts()
{
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 20'000;
    constexpr int mostPieces = 12;
    const QStringList pieces{u" "_s,
                             u"\n"_s,
                             u"."_s,
                             u"!"_s,
                             u":"_s,
                             u"("_s,
                             u")"_s,
                             u"\""_s,
                             u"http://"_s,
                             u"https://"_s,
                             u"www."_s,
                             u"a"_s,
                             u"[::1]"_s,
                             u"%"_s,
                             u"\u0000"_s,
                             u"é"_s,
                             QString(QChar(0xD800)),
                             u"@"_s,
                             u":99999"_s,
                             u"example.org"_s};
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QString text;
        for (int i = random.bounded(mostPieces); i > 0; --i) {
            text += pieces.at(random.bounded(pieces.size()));
        }
        const QString tidied = ao::app::tidied(text);
        QVERIFY(!ao::app::onOneLine(tidied).contains(u'\n'));
        for (const ao::app::Word &word : ao::app::wordsOf(tidied)) {
            QVERIFY(!word.text.isEmpty());
            const QString scheme = QUrl(word.link).scheme();
            QVERIFY2(word.link.isEmpty() || scheme == u"http" || scheme == u"https", qPrintable(word.link));
        }
    }
}

QTEST_APPLESS_MAIN(ServerTextTest)
#include "tst_servertext.moc"
