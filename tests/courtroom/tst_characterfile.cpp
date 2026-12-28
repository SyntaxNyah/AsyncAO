// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/characterfile.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using std::chrono::milliseconds;

class CharacterFileTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void valuesAreFoundAsQSettingsFindsThem();
    void anEmptyFileGivesTheUsualAnswers();
    void theFileDecides();
    void emotesHaveTheirOwnSettings();
    void emotesHaveTheirOwnNamesAndBlips();
    void textCanComeWithThePreanimation();
    void timesAreLimited();
    void emotesAreListed();
    void aListCannotBeEndless();
    void anEmoteDecidesAboutItsMessage_data();
    void anEmoteDecidesAboutItsMessage();
    void customShoutsAreListed();
    void customShoutsHaveLimits();
    void anyFileIsRead();
    void shoutsHaveTheirText();
};

void CharacterFileTest::valuesAreFoundAsQSettingsFindsThem()
{
    const IniFile file("\xEF\xBB\xBF"
                       "first = 1\r\n[Options]\r\nName = Ph\xC3\xB6nix = x ; a comment\n"
                       ";name = no\n[ emotions ]\n1=\" a \"\nno value\n=nothing\nTWICE=1\ntwice=2\n");
    QCOMPARE(file.value(QString(), u"first"_s), u"1"_s);
    QCOMPARE(file.value(u"options"_s, u"NAME"_s), u"Ph\u00f6nix = x"_s);
    QCOMPARE(file.value(u"Emotions"_s, u"1"_s), u" a "_s);
    QCOMPARE(file.value(u"Emotions"_s, u"twice"_s), u"2"_s);
    QVERIFY(file.value(u"Emotions"_s, u"no value"_s).isEmpty());
}

void CharacterFileTest::anEmptyFileGivesTheUsualAnswers()
{
    const CharacterFile file;
    QCOMPARE(file.showname(u"Phoenix"_s), u"Phoenix"_s);
    QCOMPARE(file.blips(), u"male"_s);
    QVERIFY(file.chatbox().isEmpty());
    QCOMPARE(file.scaling(u"normal"_s), PictureScaling::Automatic);
    QVERIFY(!file.isStretched(u"normal"_s));
    QVERIFY(!file.textDelay(u"wave"_s));
}

void CharacterFileTest::theFileDecides()
{
    const CharacterFile file("[Options]\nshowname=Nick\nblips=typewriter\ngender=female\nchat=aa\nrealization=boom\n");
    QCOMPARE(file.showname(u"Phoenix"_s), u"Nick"_s);
    QCOMPARE(file.blips(), u"typewriter"_s);
    QCOMPARE(file.chatbox(), u"aa"_s);
    QCOMPARE(file.realizationSound(), u"boom"_s);
    QCOMPARE(CharacterFile("[Options]\ngender=female\n").blips(), u"female"_s);
    QCOMPARE(CharacterFile("[Options]\nshowname=Nick\nneeds_showname=false\n").showname(u"Phoenix"_s), QString());
}

void CharacterFileTest::emotesHaveTheirOwnNamesAndBlips()
{
    const CharacterFile file("[Options]\nshowname=Nick\nblips=male\n[Emotions]\nnumber=3\n1=A#-#a#0\n2=B#-#b#0\n"
                             "3=C#-#c#0\n[OptionsN]\n2=1\n3=7\n[Options1]\nshowname=Larry\nblips=typewriter\n");
    const QList<Emote> emotes = file.emotes();
    QCOMPARE(file.showname(u"Phoenix"_s, emotes.at(0)), u"Nick"_s);
    QCOMPARE(file.showname(u"Phoenix"_s, emotes.at(1)), u"Larry"_s);
    QCOMPARE(file.blips(emotes.at(1)), u"typewriter"_s);
    // There is no [Options7].
    QCOMPARE(file.showname(u"Phoenix"_s, emotes.at(2)), u"Nick"_s);
    QCOMPARE(file.blips(emotes.at(2)), u"male"_s);
}

void CharacterFileTest::emotesHaveTheirOwnSettings()
{
    const CharacterFile file("[Options]\nscaling=smooth\nstretch=true\n[scaling]\nwave=pixel\n[stretch]\nwave=false\n");
    QCOMPARE(file.scaling(u"normal"_s), PictureScaling::Smooth);
    QCOMPARE(file.scaling(u"Wave"_s), PictureScaling::Pixels);
    QVERIFY(file.isStretched(u"normal"_s));
    QVERIFY(!file.isStretched(u"wave"_s));
}

void CharacterFileTest::emotesAreListed()
{
    const CharacterFile file("[Options]\nside=pro\n[Emotions]\nnumber=4\n1=Normal#-#normal#0#1\n"
                             "2=Point#pointing#point#1\n3=broken\n4=Close#zoom#close#5#9\n5=not counted#-#x#0#1\n"
                             "[SoundN]\n2=whack\n[SoundT]\n2=4\n[SoundL]\n2=1\n");
    QCOMPARE(file.position(), u"pro"_s);
    QCOMPARE(CharacterFile().position(), u"wit"_s);
    const QList<Emote> emotes = file.emotes();
    QCOMPARE(emotes.size(), 4);
    QCOMPARE(emotes.at(0).name, u"Normal"_s);
    QCOMPARE(emotes.at(0).preanimation, u"-"_s);
    QCOMPARE(emotes.at(0).desk, ao2::DeskModifier::shown);
    QVERIFY(!emotes.at(0).sound);
    QCOMPARE(emotes.at(0).soundDelay, milliseconds(40));
    QCOMPARE(emotes.at(1).picture, u"point"_s);
    QVERIFY(emotes.at(1).wantsPreanimation());
    QVERIFY(!emotes.at(1).desk);
    QCOMPARE(emotes.at(1).sound, u"whack"_s);
    QCOMPARE(emotes.at(1).soundDelay, milliseconds(160));
    QVERIFY(emotes.at(1).soundLoops);
    QCOMPARE(emotes.at(2).picture, u"normal"_s);
    QCOMPARE(emotes.at(3).modifier, ao2::EmoteModifier::zoom);
    QVERIFY(!emotes.at(3).desk);
}

void CharacterFileTest::aListCannotBeEndless()
{
    QCOMPARE(CharacterFile("[Emotions]\nnumber=2000000000\n").emotes().size(), 5000);
    QVERIFY(CharacterFile("[Emotions]\nnumber=-1\n").emotes().isEmpty());
    QVERIFY(CharacterFile().emotes().isEmpty());
}

void CharacterFileTest::anEmoteDecidesAboutItsMessage_data()
{
    using ao2::DeskModifier;
    using ao2::EmoteModifier;
    QTest::addColumn<QByteArray>("line");
    QTest::addColumn<bool>("playsPreanimation");
    QTest::addColumn<EmoteModifier>("modifier");
    QTest::addColumn<DeskModifier>("desk");
    QTest::addColumn<bool>("hasSound");
    QTest::newRow("nothing special") << QByteArray("a#-#a#0#1") << false << EmoteModifier::no_preanim
                                     << DeskModifier::shown << false;
    QTest::newRow("with its preanimation")
        << QByteArray("a#p#a#1#1") << true << EmoteModifier::preanim << DeskModifier::shown << true;
    QTest::newRow("without it") << QByteArray("a#p#a#1#0") << false << EmoteModifier::no_preanim << DeskModifier::hidden
                                << false;
    QTest::newRow("a preanimation where there usually is none")
        << QByteArray("a#p#a#0#1") << true << EmoteModifier::preanim << DeskModifier::shown << true;
    QTest::newRow("a zoom hides the desk")
        << QByteArray("a#p#a#5") << false << EmoteModifier::zoom << DeskModifier::hidden << false;
    QTest::newRow("a zoom with a preanimation")
        << QByteArray("a#p#a#5#1") << true << EmoteModifier::objection_zoom << DeskModifier::shown << true;
    QTest::newRow("a zoom of old") << QByteArray("a#p#a#4") << false << EmoteModifier::zoom << DeskModifier::shown
                                   << false;
    QTest::newRow("what does not exist") << QByteArray("a#p#a#77#77") << false << EmoteModifier::no_preanim
                                         << DeskModifier::shown << false;
}

void CharacterFileTest::anEmoteDecidesAboutItsMessage()
{
    QFETCH(QByteArray, line);
    QFETCH(bool, playsPreanimation);
    QFETCH(bool, hasSound);
    const CharacterFile file("[Emotions]\nnumber=1\n1=" + line + "\n[SoundN]\n1=whack\n");
    const OutgoingChatMessage message = messageWith(
        file.emotes().constFirst(), playsPreanimation ? PreanimationUse::BeforeText : PreanimationUse::None);
    QCOMPARE(message.emote, u"a"_s);
    QTEST(message.emoteModifier, "modifier");
    QTEST(message.desk, "desk");
    QCOMPARE(message.sound.has_value(), hasSound);
}

void CharacterFileTest::textCanComeWithThePreanimation()
{
    using ao2::EmoteModifier;
    const CharacterFile file("[Emotions]\nnumber=2\n1=a#p#a#1#1\n2=b#p#b#5#1\n[SoundN]\n1=whack\n");
    const OutgoingChatMessage message = messageWith(file.emotes().constFirst(), PreanimationUse::WithText);
    // Any other modifier would make the text wait.
    QCOMPARE(message.emoteModifier, EmoteModifier::no_preanim);
    QCOMPARE(message.preanimation, u"p"_s);
    QCOMPARE(message.sound, u"whack"_s);
    QVERIFY(message.preanimationDoesNotWait);
    QCOMPARE(messageWith(file.emotes().constLast(), PreanimationUse::WithText).emoteModifier, EmoteModifier::zoom);
}

void CharacterFileTest::timesAreLimited()
{
    const CharacterFile file("[stay_time]\nwave=10\nbow=0\nnod=-1\nrun=2000000000\n");
    QCOMPARE(file.textDelay(u"wave"_s), milliseconds(400));
    QCOMPARE(file.textDelay(u"bow"_s), milliseconds(0));
    QVERIFY(!file.textDelay(u"nod"_s));
    QCOMPARE(file.textDelay(u"run"_s), milliseconds(60000));
}

void CharacterFileTest::customShoutsAreListed()
{
    const auto list = [](const QByteArray &file) {
        QStringList shouts;
        for (const CustomShout &shout : CharacterFile(file).customShouts()) {
            shouts.append(shout.file + u':' + shout.name);
        }
        return shouts.join(u' ');
    };
    QCOMPARE(list("[Shouts]\nnot so_name=Not so fast\nHoldIt_name=a\nobjection_name=b\ntakethat_name=c\n"
                  "Bang_NAME=\ncustom_message=hey\ncustom_Name=Gotcha\nbang_name=Boom\n[Other]\nx_name=y\n"),
             u":Gotcha Bang:Boom not so:Not so fast"_s);
    QCOMPARE(list("[shouts]\ncustom_message=hey\n"), u":"_s);
    QCOMPARE(list("[Shouts]\nwhy_name=Why\n"), u"why:Why"_s);
    QCOMPARE(list("[Shouts]\nholdit_message=hey\n"), QString());
    QCOMPARE(list(""), QString());
}

void CharacterFileTest::customShoutsHaveLimits()
{
    QVERIFY(CharacterFile("[Shouts]\n_name=a\n../up_name=b\na\\b_name=c\n").customShouts().isEmpty());
    QByteArray file = "[Shouts]\n";
    for (int i = 0; i < 500; ++i) {
        file += QByteArray::number(i) + "_name=x\n";
    }
    QCOMPARE(CharacterFile(file).customShouts().size(), 100);
}

void CharacterFileTest::anyFileIsRead()
{
    constexpr int rounds = 5000;
    constexpr int longest = 60;
    const QByteArray characters = "[]=;\"\r\n optionsblips1\xC3\xFF\xEF\xBB\xBF";
    QRandomGenerator random(5);
    for (int round = 0; round < rounds; ++round) {
        QByteArray file = random.bounded(2) == 0 ? "[options]\nblips=" : "";
        for (int i = random.bounded(longest); i > 0; --i) {
            file += characters.at(random.bounded(static_cast<int>(characters.size())));
        }
        QVERIFY(!CharacterFile(file).blips().isEmpty());
    }
}

void CharacterFileTest::shoutsHaveTheirText()
{
    using ao2::ShoutModifier;
    const CharacterFile own("[Shouts]\nobjection_message=Nope!\ngotcha_message=Got you!\n");
    QCOMPARE(own.shoutText(ShoutModifier::objection, {}), u"Nope!"_s);
    QCOMPARE(own.shoutText(ShoutModifier::hold_it, {}), u"HOLD IT!"_s);
    QCOMPARE(own.shoutText(ShoutModifier::custom, u"gotcha.gif"_s), u"Got you!"_s);
    QCOMPARE(own.shoutText(ShoutModifier::custom, u"other"_s), u"other"_s);
    QCOMPARE(own.shoutText(ShoutModifier::custom, {}), u"CUSTOM OBJECTION!"_s);
    QVERIFY(own.shoutText(ShoutModifier::none, {}).isEmpty());
}

QTEST_GUILESS_MAIN(CharacterFileTest)

#include "tst_characterfile.moc"
