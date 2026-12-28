// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/commands.h"

#include <QTest>

#include <algorithm>
#include <iterator>

using namespace Qt::StringLiterals;
using ao::courtroom::Command;
using ao::courtroom::CommandHint;
using ao::courtroom::CommandList;
using ao::courtroom::CommandValue;

class CommandsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theListIsRead();
    void hintsFollowTheLine_data();
    void hintsFollowTheLine();
    void severalValues_data();
    void severalValues();
    void hintsExplain();
    void aLineIsMadeOfItsArguments();

private:
    static QList<CommandValue> known(const QString &list);
    static CommandList usualList();
};

QList<CommandValue> CommandsTest::known(const QString &list)
{
    if (list == u"person") {
        return {{.text = u"4"_s, .detail = u"Phoenix"_s},
                {.text = u"7"_s, .detail = u"Maya"_s},
                {.text = u"40"_s, .detail = {}}};
    }
    return list == u"character"
        ? QList<CommandValue>{{.text = u"Phoenix Wright"_s, .detail = {}}, {.text = u"Apollo"_s, .detail = {}}}
        : QList<CommandValue>();
}

CommandList CommandsTest::usualList()
{
    return CommandList({
        uR"({"name":"mute","aliases":["silence"],"description":"Mutes a person.","group":"People","forms":[)"
        uR"({"usage":"/mute <person> [loud]","arguments":[{"name":"person","type":"person"},)"
        uR"({"name":"loud","type":"yes_no","default":"no","optional":true}]}]})"_s,
        uR"({"name":"area_lock","description":"Locks.","group":"Area","section":"Here","forms":[)"
        uR"({"usage":"/area_lock <mode>","arguments":[{"name":"mode","type":"choice","choices":["open","closed"]}]}]})"_s,
        u"not json"_s,
        uR"({"name":"pm","forms":[{"usage":"/pm <text>","arguments":[{"name":"text","type":"text","rest":true}]}]})"_s,
        uR"({"name":"help","forms":[{"usage":"/help <command>","arguments":[{"name":"command","list":"command"}]}]})"_s,
    });
}

void CommandsTest::theListIsRead()
{
    const CommandList list = usualList();
    QStringList names;
    std::ranges::transform(list.all(), std::back_inserter(names), &Command::name);
    QCOMPARE(names, (QStringList{u"area_lock"_s, u"help"_s, u"mute"_s, u"pm"_s}));
    QCOMPARE(list.groups(), (QStringList{u"People"_s, u"Area"_s, QString()}));
    QCOMPARE(list.find(u"SILENCE"_s), list.find(u"mute"_s));
    QCOMPARE(list.find(u"area_lock"_s)->section, u"Here"_s);
    QCOMPARE(list.find(u"nothing"_s), nullptr);
    QVERIFY(CommandList().hints(u"/"_s, known).isEmpty());
}

void CommandsTest::hintsFollowTheLine_data()
{
    QTest::addColumn<QString>("line");
    QTest::addColumn<QStringList>("texts");
    // With the first one.
    QTest::addColumn<QString>("taken");
    QTest::newRow("all") << u"/"_s << QStringList{u"/area_lock"_s, u"/help"_s, u"/mute"_s, u"/pm"_s}
                         << u"/area_lock "_s;
    QTest::newRow("another name") << u"/si"_s << QStringList{u"/silence"_s} << u"/silence "_s;
    QTest::newRow("large letters") << u"/MU"_s << QStringList{u"/mute"_s} << u"/mute "_s;
    QTest::newRow("choices") << u"/area_lock "_s << QStringList{u"open"_s, u"closed"_s, u"/area_lock <mode>"_s}
                             << u"/area_lock open "_s;
    QTest::newRow("a choice") << u"/area_lock cl"_s << QStringList{u"closed"_s, u"/area_lock <mode>"_s}
                              << u"/area_lock closed "_s;
    QTest::newRow("people") << u"/silence "_s << QStringList{u"4"_s, u"7"_s, u"40"_s, u"/mute <person> [loud]"_s}
                            << u"/silence 4 "_s;
    QTest::newRow("a person by name") << u"/mute may"_s << QStringList{u"7"_s, u"/mute <person> [loud]"_s}
                                      << u"/mute 7 "_s;
    QTest::newRow("yes or no") << u"/mute 4 n"_s << QStringList{u"no"_s, u"/mute <person> [loud]"_s}
                               << u"/mute 4 no "_s;
    QTest::newRow("commands") << u"/help p"_s << QStringList{u"pm"_s, u"help"_s, u"mute"_s, u"/help <command>"_s}
                              << u"/help pm "_s;
    QTest::newRow("only text") << u"/pm some long text"_s << QStringList{u"/pm <text>"_s} << QString();
    QTest::newRow("unknown") << u"/unknown x"_s << QStringList() << QString();
    QTest::newRow("chat") << u"hello"_s << QStringList() << QString();
}

void CommandsTest::hintsFollowTheLine()
{
    QFETCH(const QString, line);
    QFETCH(const QStringList, texts);
    QFETCH(const QString, taken);
    const QList<CommandHint> hints = usualList().hints(line, known);
    QStringList found;
    std::ranges::transform(hints, std::back_inserter(found), &CommandHint::text);
    QCOMPARE(found, texts);
    if (!hints.isEmpty()) {
        QCOMPARE(hints.constFirst().line, taken);
    }
}

void CommandsTest::severalValues_data()
{
    QTest::addColumn<QString>("line");
    QTest::addColumn<QStringList>("lines");
    QTest::newRow("none") << u"/kick "_s << QStringList{u"/kick 4"_s, u"/kick 7"_s, u"/kick 40"_s};
    QTest::newRow("one") << u"/kick 4"_s << QStringList{u"/kick 4,"_s, u"/kick 40"_s};
    QTest::newRow("a comma") << u"/kick 4,"_s << QStringList{u"/kick 4,7"_s, u"/kick 4,40"_s};
    QTest::newRow("two") << u"/kick 4,7"_s << QStringList{u"/kick 4,7,"_s};
    QTest::newRow("going on") << u"/kick 4,7 "_s << QStringList();
    QTest::newRow("with spaces") << u"/pair 4 "_s << QStringList{u"/pair 4 7 "_s, u"/pair 4 40 "_s};
    QTest::newRow("names") << u"/curse Apollo, pho"_s << QStringList{u"/curse Apollo, Phoenix Wright"_s};
}

void CommandsTest::severalValues()
{
    QFETCH(const QString, line);
    QFETCH(const QStringList, lines);
    const CommandList list({
        uR"({"name":"kick","forms":[{"usage":"k","arguments":[{"name":"uids","type":"person","separator":","},)"
        uR"({"name":"reason","type":"text","rest":true}]}]})"_s,
        uR"({"name":"pair","forms":[{"usage":"p","arguments":[)"
        uR"({"name":"uids","type":"person","rest":true,"separator":" "}]}]})"_s,
        uR"({"name":"curse","forms":[{"usage":"c","arguments":[)"
        uR"({"name":"characters","type":"text","rest":true,"separator":",","list":"character"}]}]})"_s,
    });
    QStringList found;
    for (const CommandHint &hint : list.hints(line, known)) {
        if (!hint.line.isEmpty()) {
            found.append(hint.line);
        }
    }
    QCOMPARE(found, lines);
}

void CommandsTest::hintsExplain()
{
    const CommandList list = usualList();
    QCOMPARE(list.hints(u"/mute 4 "_s, known).constLast().detail, u"loud (no if left out)"_s);
    // After all arguments, the command itself.
    QCOMPARE(list.hints(u"/mute 4 no more"_s, known).constLast().detail, u"Mutes a person."_s);
}

void CommandsTest::aLineIsMadeOfItsArguments()
{
    const CommandList list(
        {uR"({"name":"ban","forms":[{"arguments":[{"name":"who"},{"name":"how long","optional":true},)"
         uR"({"name":"why","optional":true,"rest":true}]}]})"_s});
    const ao::courtroom::CommandForm form = list.all().constFirst().forms.constFirst();
    QCOMPARE(form.line(u"ban"_s, {u" 4 "_s, u"1d"_s, u"being rude"_s}), u"/ban 4 1d being rude"_s);
    QCOMPARE(form.line(u"ban"_s, {u"4"_s}), u"/ban 4"_s);
    QCOMPARE(form.line(u"ban"_s, {}).error(), u"who"_s);
    // The server would take the reason for the time.
    QCOMPARE(form.line(u"ban"_s, {u"4"_s, {}, u"being rude"_s}).error(), u"how long"_s);
}

QTEST_GUILESS_MAIN(CommandsTest)
#include "tst_commands.moc"
