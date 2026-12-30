// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "demo/scriptchanges.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::demo;

namespace {

QString says(const QString &text, const QString &showname = {})
{
    return u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#%2#%"_s.arg(text, showname);
}

Script scriptOf(const QStringList &records)
{
    return ao::demo::scriptOf(records.join(u'\n'));
}

QStringList changed(Script script, const Records &records)
{
    for (const auto &[place, record] : records.asKeyValueRange()) {
        script[place] = record;
    }
    return textOf(script).split(u'\n', Qt::SkipEmptyParts);
}

} // namespace

class ScriptChangesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void whatStillCountsStays();
    void clocksGoOn();
    void onlyARunningTestimonyStays();
    void stoppedMusicStaysAway();
    void everythingLaterGoes();
    void oocLeavesTheTimeAlone();
    void theSameNameChangesEverywhere();
    void charactersCanGetAName();
    void aShortenedFileIsReadAsItIs();
};

void ScriptChangesTest::whatStillCountsStays()
{
    const Script script = scriptOf({u"SC#Phoenix#%"_s, u"BN#old#%"_s, u"HP#1#9#%"_s, u"HP#2#8#%"_s, says(u"One"_s),
                                    u"wait#500#%"_s, u"BN#court#%"_s, u"MC#a.mp3#0#%"_s, u"CT#Maya#Hi#0#%"_s,
                                    u"wait#500#%"_s, u"MC#b.mp3#0#%"_s, u"MC#Lobby#0#%"_s, u"HP#1#3#%"_s,
                                    u"MEX#style#%"_s, says(u"Two"_s), u"wait#700#%"_s, says(u"Three"_s)});
    const qsizetype record = script.size() - 1;
    QCOMPARE(changed(script, startingWith(script, record)),
             QStringList({u"SC#Phoenix#%"_s, u"HP#2#8#%"_s, u"BN#court#%"_s, u"MC#b.mp3#0#%"_s, u"HP#1#3#%"_s,
                          says(u"Three"_s)}));
    // The first line of all has nothing before it that could go.
    const Script short_ = scriptOf({u"SC#Phoenix#%"_s, says(u"One"_s)});
    QVERIFY(startingWith(short_, 1).isEmpty());
}

void ScriptChangesTest::clocksGoOn()
{
    const Script script
        = scriptOf({u"wait#1000#%"_s, u"TI#0#2#0#%"_s, u"TI#0#0#60000#%"_s, u"TI#1#0#2000#%"_s, u"TI#2#1#5000#%"_s,
                    u"wait#4000#%"_s, says(u"One"_s), u"wait#6000#%"_s, says(u"Two"_s)});
    const QStringList left = changed(script, startingWith(script, script.size() - 1));
    QCOMPARE(left.size(), 5);
    QVERIFY(left.at(0).startsWith(u"TI#0#2#"));
    QVERIFY2(left.at(1).startsWith(u"TI#0#0#50000#"), qPrintable(left.at(1)));
    QVERIFY(left.at(2).startsWith(u"TI#1#0#0#"));
    QCOMPARE(left.at(3), u"TI#2#1#5000#%"_s);
}

void ScriptChangesTest::onlyARunningTestimonyStays()
{
    const auto leftOf = [](const QStringList &before) {
        const Script script = scriptOf(before + QStringList{says(u"One"_s)});
        const QStringList left = changed(script, startingWith(script, script.size() - 1));
        return left.first(left.size() - 1);
    };
    QCOMPARE(leftOf({u"RT#testimony1#%"_s, u"RT#own#%"_s}), QStringList(u"RT#testimony1#%"_s));
    QCOMPARE(leftOf({u"RT#testimony1#%"_s, u"RT#testimony2#%"_s}), QStringList());
    QCOMPARE(leftOf({u"RT#testimony1#%"_s, u"BN#court#%"_s}), QStringList(u"BN#court#%"_s));
}

void ScriptChangesTest::stoppedMusicStaysAway()
{
    const Script script = scriptOf({u"MC#a.mp3#0#%"_s, u"MC#~stop.mp3#0#%"_s, says(u"One"_s)});
    QCOMPARE(changed(script, startingWith(script, 2)), QStringList(says(u"One"_s)));
}

void ScriptChangesTest::everythingLaterGoes()
{
    const Script script
        = scriptOf({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#10#%"_s, u"BN#court#%"_s, says(u"Two"_s), u"HP#1#3#%"_s});
    QCOMPARE(changed(script, endingWith(script, 1)), QStringList({u"SC#Phoenix#%"_s, says(u"One"_s)}));
    QVERIFY(endingWith(script, script.size() - 1).isEmpty());
}

void ScriptChangesTest::oocLeavesTheTimeAlone()
{
    const Script script = scriptOf(
        {says(u"One"_s), u"wait#400#%"_s, u"CT#Maya#Hi#0#%"_s, u"wait#600#%"_s, says(u"Two"_s), u"CT#Maya#Bye#0#%"_s});
    QCOMPARE(changed(script, withoutOoc(script)), QStringList({says(u"One"_s), u"wait#1000#%"_s, says(u"Two"_s)}));
}

void ScriptChangesTest::theSameNameChangesEverywhere()
{
    const Script script = scriptOf({says(u"One"_s, u"Nik"_s), says(u"Two"_s), u"CT#Nik#Hi#0#%"_s,
                                    u"MC#a.mp3#0#Nik#1#0#0#%"_s, says(u"Three"_s, u"Nikki"_s)});
    const auto namesOf = [&script](const Records &records) {
        QStringList names;
        for (qsizetype i = 0; i < script.size(); ++i) {
            names.append(wordsOf(records.value(i, script.at(i))).value_or(Words()).name);
        }
        return names.join(u',');
    };
    QCOMPARE(namesOf(renamed(script, 0, u"Nick"_s)), u"Nick,,Nick,Nick,Nikki"_s);
    // The chat has no character to be named after.
    QCOMPARE(namesOf(renamed(script, 0, {})), u",,Nik,,Nikki"_s);
}

void ScriptChangesTest::charactersCanGetAName()
{
    const Script script
        = scriptOf({u"SC#Maya#Phoenix#%"_s, says(u"One"_s), u"MC#a.mp3#1#%"_s, u"MC#a.mp3#0#%"_s, says(u"Two"_s)});
    const Records records = renamed(script, 1, u"Nick"_s);
    QList<qsizetype> places = records.keys();
    std::ranges::sort(places);
    QCOMPARE(places, QList<qsizetype>({1, 2, 4}));
}

void ScriptChangesTest::aShortenedFileIsReadAsItIs()
{
    // As it is once everything before the characters is deleted.
    const Script script{{.pause = {}, .packets = {u"SC#Phoenix#%"_s}},
                        {.pause = std::chrono::milliseconds(10), .packets = {says(u"One"_s)}},
                        {.pause = std::chrono::milliseconds(20), .packets = {}}};
    QCOMPARE(ao::demo::scriptOf(textOf(script)), script.first(2));
}

QTEST_GUILESS_MAIN(ScriptChangesTest)

#include "tst_scriptchanges.moc"
