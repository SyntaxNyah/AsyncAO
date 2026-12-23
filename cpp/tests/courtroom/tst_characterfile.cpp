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
    void timesAreLimited();
    void anyFileIsRead();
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
    QVERIFY(!file.longestPreanimation(u"wave"_s));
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

void CharacterFileTest::emotesHaveTheirOwnSettings()
{
    const CharacterFile file("[Options]\nscaling=smooth\nstretch=true\n[scaling]\nwave=pixel\n[stretch]\nwave=false\n");
    QCOMPARE(file.scaling(u"normal"_s), PictureScaling::Smooth);
    QCOMPARE(file.scaling(u"Wave"_s), PictureScaling::Pixels);
    QVERIFY(file.isStretched(u"normal"_s));
    QVERIFY(!file.isStretched(u"wave"_s));
}

void CharacterFileTest::timesAreLimited()
{
    const CharacterFile file("[Time]\nwave=1200\nbow=0\nnod=-5\n[stay_time]\nwave=10\nbow=0\nnod=-1\nrun=2000000000\n");
    QCOMPARE(file.longestPreanimation(u"wave"_s), milliseconds(1200));
    QVERIFY(!file.longestPreanimation(u"bow"_s));
    QVERIFY(!file.longestPreanimation(u"nod"_s));
    QCOMPARE(file.textDelay(u"wave"_s), milliseconds(400));
    QCOMPARE(file.textDelay(u"bow"_s), milliseconds(0));
    QVERIFY(!file.textDelay(u"nod"_s));
    QCOMPARE(file.textDelay(u"run"_s), milliseconds(60000));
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

QTEST_GUILESS_MAIN(CharacterFileTest)

#include "tst_characterfile.moc"
