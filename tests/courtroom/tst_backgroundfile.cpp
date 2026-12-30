// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/backgroundfile.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;
using std::chrono::milliseconds;

class BackgroundFileTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void withoutAFileTheUsualNamesHold();
    void positionsCanBeOnTheCourt();
    void aDeskCanHaveAnotherName();
    void onlyPartsOfOnePictureSlide();
    void picturesCanBeScaled();
    void judgesAreNamed();
    void itSaysWhereToStand();
};

namespace {

constexpr QByteArrayView court
    = "[court:def]\norigin=400\nslide_ms_pro=600\nslide_ms_wit=99999999\n"
      "[court:pro]\norigin=2000\nslide_ms_def=-1\n[court:wit]\norigin=1200\n[gallery:left]\norigin=5\n"
      "[overlays]\ncourt=court_desks\n";

} // namespace

void BackgroundFileTest::withoutAFileTheUsualNamesHold()
{
    const BackgroundFile file;
    QCOMPARE(file.pictures(u"def"_s), (QStringList{u"def"_s, u"defenseempty"_s, u"witnessempty"_s, u"wit"_s}));
    QCOMPARE(file.pictures(u"wit"_s), (QStringList{u"wit"_s, u"witnessempty"_s}));
    QCOMPARE(file.pictures(u"roof"_s), (QStringList{u"roof"_s, u"witnessempty"_s, u"wit"_s}));
    QCOMPARE(file.pictures(QString()), (QStringList{u"witnessempty"_s, u"wit"_s}));
    QCOMPARE(file.desk(u"defenseempty"_s), u"defensedesk"_s);
    QCOMPARE(file.desk(u"witnessempty"_s), u"stand"_s);
    QCOMPARE(file.desk(u"wit"_s), u"wit_overlay"_s);
    QVERIFY(!file.origin(u"def"_s));
    QVERIFY(!file.slideTime(u"def"_s, u"pro"_s));
}

void BackgroundFileTest::positionsCanBeOnTheCourt()
{
    const BackgroundFile file(court.toByteArray());
    QCOMPARE(file.pictures(u"def"_s),
             (QStringList{u"court"_s, u"def"_s, u"defenseempty"_s, u"witnessempty"_s, u"wit"_s}));
    QCOMPARE(file.origin(u"def"_s), 400);
    QCOMPARE(file.pictures(u"gallery:left"_s), (QStringList{u"gallery"_s, u"witnessempty"_s, u"wit"_s}));
    QCOMPARE(file.origin(u"gallery:left"_s), 5);
    QVERIFY(!file.origin(u"jud"_s));
}

void BackgroundFileTest::aDeskCanHaveAnotherName()
{
    const BackgroundFile file(court.toByteArray());
    QCOMPARE(file.desk(u"court"_s), u"court_desks"_s);
    QCOMPARE(file.desk(u"defenseempty"_s), u"defensedesk"_s);
}

void BackgroundFileTest::onlyPartsOfOnePictureSlide()
{
    const BackgroundFile file(court.toByteArray());
    QCOMPARE(file.slideTime(u"def"_s, u"pro"_s), milliseconds(600));
    QCOMPARE(file.slideTime(u"def"_s, u"wit"_s), milliseconds(10000));
    QVERIFY(!file.slideTime(u"def"_s, u"def"_s));
    QVERIFY(!file.slideTime(u"pro"_s, u"def"_s));
    QVERIFY(!file.slideTime(u"wit"_s, u"def"_s));
    QVERIFY(!file.slideTime(u"def"_s, u"gallery:left"_s));
    QVERIFY(!file.slideTime(u"def"_s, u"jud"_s));
}

void BackgroundFileTest::picturesCanBeScaled()
{
    QCOMPARE(BackgroundFile().scaling(), PictureScaling::Automatic);
    QVERIFY(!BackgroundFile().isStretched());
    const BackgroundFile file("scaling = pixel\nstretch = true\n[court:def]\nscaling=smooth\n");
    QCOMPARE(file.scaling(), PictureScaling::Pixels);
    QVERIFY(file.isStretched());
}

void BackgroundFileTest::itSaysWhereToStand()
{
    const QStringList usual{u"def"_s, u"pro"_s, u"wit"_s, u"jud"_s, u"hld"_s, u"hlp"_s, u"jur"_s, u"sea"_s};
    QCOMPARE(BackgroundFile().positions(), usual);
    const BackgroundFile file("positions=roof:left, ,wit,:x\n[court:def]\norigin=100\n");
    QCOMPARE(file.positions(), usual + QStringList{u"roof:left"_s});
    QCOMPARE(file.ownPictures(u"roof:left"_s), QStringList{u"roof"_s});
    QCOMPARE(file.ownPictures(u"def"_s), (QStringList{u"court"_s, u"def"_s, u"defenseempty"_s}));
    QCOMPARE(file.ownPictures(u"wit"_s), (QStringList{u"wit"_s, u"witnessempty"_s}));
}

void BackgroundFileTest::judgesAreNamed()
{
    QVERIFY(BackgroundFile().isJudge(u"jud"_s));
    QVERIFY(!BackgroundFile().isJudge(u"wit"_s));
    const BackgroundFile file("judges = throne, gallery\n");
    QVERIFY(file.isJudge(u"throne"_s));
    QVERIFY(file.isJudge(u"gallery"_s));
    QVERIFY(!file.isJudge(u"jud"_s));
}

QTEST_GUILESS_MAIN(BackgroundFileTest)

#include "tst_backgroundfile.moc"
