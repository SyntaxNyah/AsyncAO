// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "demo/demofile.h"

#include <QTest>

#include <ao2/codec.h>

using namespace Qt::StringLiterals;
using namespace ao::demo;
using std::chrono::milliseconds;

namespace {

constexpr auto phoenixSays = "MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#%"_L1;

QString says(const QString &text)
{
    return QString(phoenixSays).arg(text);
}

std::expected<Demo, QString> readDemo(const QString &text)
{
    return ao::demo::readDemo(scriptOf(text));
}

QString textOf(const Event &event)
{
    const auto *message = std::get_if<Message>(&event.what);
    return message != nullptr ? (*message)->text : QString();
}

// The texts of the messages and when they come.
QString messagesOf(const Demo &demo)
{
    QStringList texts;
    for (const Event &event : demo.events) {
        if (std::holds_alternative<Message>(event.what)) {
            texts.append(u"%1@%2"_s.arg(textOf(event)).arg(event.time.count()));
        }
    }
    return texts.join(u' ');
}

} // namespace

class DemoFileTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void packetsBecomeEvents()
    {
        const auto demo = readDemo(QStringList{u"SC#Phoenix#Maya#%"_s, u"ASS#http://example.com/base/#%"_s,
                                               u"BN#court#%"_s, u"wait#1000#%"_s, says(u"One"_s), u"wait#500#%"_s,
                                               u"CT#Maya#Two\nlines#0#%"_s, u"wait#2000#%"_s, says(u"Three"_s)}
                                       .join(u"\r\n"));
        QVERIFY(demo.has_value());
        QCOMPARE(demo->assets, u"http://example.com/base/"_s);
        QCOMPARE(demo->characters, (QStringList{u"Phoenix"_s, u"Maya"_s}));
        QCOMPARE(messagesOf(*demo), u"One@1000 Three@3500"_s);
        QCOMPARE(demo->events.size(), 4);
        QCOMPARE(std::get<ao::courtroom::AreaBackground>(demo->events.at(0).what).name, u"court"_s);
        QCOMPARE(std::get<OocMessage>(demo->events.at(2).what).text, u"Two\nlines"_s);
        QVERIFY(demo->length > milliseconds(3500));
        QCOMPARE(demo->length, milliseconds(3500) + lengthOf(*std::get<Message>(demo->events.at(3).what)));
    }

    // AO2-Client 2.9.0 wrote each pause behind its packet.
    void oldFilesAreRepaired()
    {
        const auto demo = readDemo(QStringList{u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#100#%"_s, says(u"Two"_s),
                                               u"wait#200#%"_s, says(u"Three"_s), u"wait#400#%"_s}
                                       .join(u'\n'));
        QVERIFY(demo.has_value());
        QCOMPARE(messagesOf(*demo), u"One@100 Two@300 Three@700"_s);
    }

    void damagedPacketsAreLeftOut()
    {
        const auto demo = readDemo(QStringList{u"SC#Phoenix#%"_s, u"MS#1#%"_s, u"nothing at all%"_s, says(u"One"_s),
                                               u"wait#-5#%"_s, u"wait#abc#%"_s, says(u"Two"_s), u"MS#cut"_s}
                                       .join(u'\n'));
        QVERIFY(demo.has_value());
        QCOMPARE(messagesOf(*demo), u"One@0 Two@0"_s);
    }

    void aFileWithoutEventsIsNoDemo_data()
    {
        QTest::addColumn<QString>("text");
        QTest::newRow("empty") << QString();
        QTest::newRow("other") << u"Dear diary,\nthis is 100%\nnot a demo"_s;
        QTest::newRow("characters only") << u"SC#Phoenix#%"_s;
    }

    void aFileWithoutEventsIsNoDemo()
    {
        QFETCH(const QString, text);
        const auto demo = readDemo(text);
        QVERIFY(!demo.has_value());
        QVERIFY(!demo.error().isEmpty());
    }

    void momentsKnowWhatWasBefore()
    {
        const auto demo = readDemo(QStringList{
            u"SC#Phoenix#Maya#%"_s, u"BN#court#%"_s, u"HP#1#8#%"_s, u"wait#1000#%"_s, says(u"One"_s), u"MC#a.mp3#0#%"_s,
            u"TI#1#2#0#%"_s, u"TI#1#0#5000#%"_s, u"wait#1000#%"_s, u"LE#Knife&Bloody&knife.png#%"_s, u"HP#1#3#%"_s,
            says(u"Two"_s), says(u"Three"_s), u"wait#1000#%"_s, u"BN#gallery#wit#%"_s}
                                       .join(u'\n'));
        QVERIFY(demo.has_value());
        const auto defense = static_cast<std::size_t>(ao2::PenaltyBar::defense);

        const Moment start = momentAt(*demo, milliseconds(0));
        QCOMPARE(start.background.name, u"court"_s);
        QCOMPARE(start.health.at(defense), 8);
        QVERIFY(!start.message);
        QVERIFY(!start.songs.front());

        const Moment first = momentAt(*demo, milliseconds(1999));
        QCOMPARE(textOf(demo->events.at(*first.message)), u"One"_s);
        QVERIFY(first.songs.front());
        QVERIFY(first.evidence.isEmpty());
        QVERIFY(first.clocks.at(1).isVisible);
        QCOMPARE(first.clocks.at(1).remaining(ao::courtroom::ServerClock::Clock::time_point(milliseconds(4000))),
                 milliseconds(2000));

        const Moment both = momentAt(*demo, milliseconds(2000));
        QCOMPARE(textOf(demo->events.at(*both.message)), u"Three"_s);
        QCOMPARE(both.evidence.size(), 1);
        QCOMPARE(both.health.at(defense), 3);
        const Moment between = momentAfter(*demo, *both.message - 1);
        QCOMPARE(textOf(demo->events.at(*between.message)), u"Two"_s);

        const Moment end = momentAt(*demo, demo->length);
        QCOMPARE(end.background.name, u"gallery"_s);
        QVERIFY(!end.message);
        QCOMPARE(end.next, demo->events.size());
    }

    void onlyWhatHappensIsRecorded_data()
    {
        QTest::addColumn<QString>("packet");
        QTest::addColumn<bool>("isRecorded");
        QTest::newRow("message") << says(u"Hi"_s) << true;
        QTest::newRow("characters") << u"SC#Phoenix#%"_s << true;
        QTest::newRow("assets") << u"ASS#http://example.com/#%"_s << true;
        QTest::newRow("several lines") << u"CT#Maya#a\nb#0#%"_s << true;
        QTest::newRow("a name of a player") << u"PU#1#0#Maya#%"_s << true;
        QTest::newRow("the ipid of a player") << u"PU#1#4#abcdef#%"_s << false;
        QTest::newRow("features") << u"FL#flipping#%"_s << false;
        QTest::newRow("areas") << u"FA#Lobby#%"_s << false;
        QTest::newRow("a login") << u"AUTH#1#%"_s << false;
        QTest::newRow("an answer to a ping") << u"CHECK#%"_s << false;
    }

    void onlyWhatHappensIsRecorded()
    {
        QFETCH(const QString, packet);
        QFETCH(const bool, isRecorded);
        const auto read = ao2::readPacketToClient(packet);
        QVERIFY2(read.has_value(), read.has_value() ? "" : qPrintable(read.error().reason));
        const auto record = recordOf(*read);
        QCOMPARE(record.has_value(), isRecorded);
        if (record) {
            QCOMPARE(ao2::readPacketToClient(*record), read);
        }
    }

    void scriptsKeepWhatTheyDoNotKnow()
    {
        const QString text
            = u"SC#Phoenix#%\nMS#1#%\nwait#1000#%\nCT#Maya#a\nb#0#%\nnothing at all%\nBN#court#%\nwait#5#%\n"_s;
        // Without the characters it is no file of AO2-Client 2.9.0, whose last pause would be moved.
        const QString withoutRepair = text.sliced(text.indexOf(u"MS"));
        QCOMPARE(ao::demo::textOf(scriptOf(withoutRepair)), withoutRepair);
        QCOMPARE(scriptOf(ao::demo::textOf(scriptOf(text))), scriptOf(text));
    }

    void aStyleStaysWithItsMessage()
    {
        const Script script = scriptOf(QStringList{u"BN#court#%"_s, u"wait#100#%"_s, u"MEX#style#%"_s, u"wait#2#%"_s,
                                                   says(u"One"_s), u"MEX#style#%"_s, u"BN#court#%"_s}
                                           .join(u'\n'));
        QCOMPARE(script.size(), 4);
        QCOMPARE(script.at(1).packets, (QStringList{u"MEX#style#%"_s, says(u"One"_s)}));
        QCOMPARE(script.at(1).pause, milliseconds(102));
        QCOMPARE(wordsOf(script.at(1))->text, u"One"_s);
    }

    void aGroupStaysWithItsMessage()
    {
        const QString group = uR"(PGS#commentary#1#2#{"uid":2}#%)"_s;
        const Script script = scriptOf(
            QStringList{group, u"MEX#style#%"_s, says(u"One"_s), u"wait#5#%"_s, group, says(u"Two"_s)}.join(u'\n'));
        QCOMPARE(script.size(), 2);
        QCOMPARE(script.at(0).packets, (QStringList{group, u"MEX#style#%"_s, says(u"One"_s)}));
        QCOMPARE(script.at(1).packets, (QStringList{group, says(u"Two"_s)}));

        // A comment leaves the stage to whoever has it.
        const auto demo = readDemo(scriptOf(QStringList{says(u"Main"_s), group, says(u"Comment"_s)}.join(u'\n')));
        QVERIFY(demo.has_value());
        QCOMPARE(demo->events.size(), 2);
        QCOMPARE(ao::demo::momentAfter(*demo, 1).message, 0);
        // What only concerned the player is not in the file.
        QVERIFY(!ao::demo::recordOf(ao2::PGToClient{}));
        QVERIFY(!ao::demo::recordOf(ao2::PGI{}));
        QVERIFY(ao::demo::recordOf(ao2::PGS{}));
    }

    void wordsCanBeChanged_data()
    {
        QTest::addColumn<QString>("packet");
        QTest::addColumn<bool>("hasText");
        QTest::newRow("message") << says(u"Hi"_s) << true;
        QTest::newRow("ooc") << u"CT#Maya#Hi#1#%"_s << true;
        QTest::newRow("song") << u"MC#a.mp3#0#Maya#1#0#0#%"_s << false;
    }

    void wordsCanBeChanged()
    {
        QFETCH(const QString, packet);
        QFETCH(const bool, hasText);
        const Record record{.pause = milliseconds(7), .packets = {packet}};
        const auto before = wordsOf(record);
        QVERIFY(before.has_value());
        QCOMPARE(before->text.has_value(), hasText);
        const Words wanted{.name = u"Nick & #1"_s, .text = hasText ? std::optional(u"100% {sure}$"_s) : std::nullopt};
        const auto changed = withWords(record, wanted);
        QVERIFY(changed.has_value());
        QCOMPARE(changed->pause, record.pause);
        QCOMPARE(wordsOf(*changed), wanted);
        // Everything else is as it was.
        const auto back = withWords(*changed, *before);
        QCOMPARE(ao2::readPacketToClient(back->packets.constFirst()), ao2::readPacketToClient(packet));
    }

    void otherRecordsHaveNoWords()
    {
        for (const QString &packet : {u"BN#court#%"_s, u"nothing at all%"_s, QString()}) {
            const Record record{.pause = {}, .packets = {packet}};
            QVERIFY(!wordsOf(record));
            QVERIFY(!withWords(record, {}));
        }
        QVERIFY(!wordsOf({}));
    }

    void pausesAreRecorded() { QCOMPARE(recordOf(milliseconds(1234)), u"wait#1234#%"_s); }
};

QTEST_GUILESS_MAIN(DemoFileTest)

#include "tst_demofile.moc"
