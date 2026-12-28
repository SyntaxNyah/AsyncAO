// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/assetaddresses.h"

#include <QTest>

#include <utility>

using namespace Qt::StringLiterals;
using ao::courtroom::AssetAddresses;
using ao::courtroom::EmotePicture;

class AssetAddressesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theBaseEndsInOneSlash_data();
    void theBaseEndsInOneSlash();
    void characterIcons_data();
    void characterIcons();
    void filesOfAMessage_data();
    void filesOfAMessage();
};

void AssetAddressesTest::theBaseEndsInOneSlash_data()
{
    QTest::addColumn<QString>("address");
    QTest::addColumn<QString>("base");
    QTest::newRow("without") << u"https://files.example/base"_s << u"https://files.example/base/"_s;
    QTest::newRow("several") << u"http://files.example/base///"_s << u"http://files.example/base/"_s;
    QTest::newRow("only a host") << u" http://files.example "_s << u"http://files.example/"_s;
    QTest::newRow("a query") << u"http://files.example/base?a=b#c"_s << u"http://files.example/base/"_s;
    QTest::newRow("a file") << u"file:///C:/Windows"_s << QString();
    QTest::newRow("no host") << u"http:///base"_s << QString();
    QTest::newRow("nothing") << QString() << QString();
}

void AssetAddressesTest::theBaseEndsInOneSlash()
{
    QFETCH(QString, address);
    QFETCH(QString, base);
    const AssetAddresses addresses(address);
    QCOMPARE(addresses.base().toString(), base);
    QCOMPARE(addresses.isEmpty(), base.isEmpty());
    QCOMPARE(addresses.iniswapList().isEmpty(), base.isEmpty());
}

void AssetAddressesTest::characterIcons_data()
{
    QTest::addColumn<QString>("character");
    QTest::addColumn<QByteArray>("path");
    QTest::newRow("small letters") << u"Phoenix"_s << "phoenix/char_icon"_ba;
    QTest::newRow("spaces") << u"Miles Edgeworth (AJ)"_s << "miles%20edgeworth%20(aj)/char_icon"_ba;
    QTest::newRow("a folder inside") << u"DGS/Ryunosuke"_s << "dgs/ryunosuke/char_icon"_ba;
    QTest::newRow("signs of an address") << u"What?#100%"_s << "what%3F%23100%25/char_icon"_ba;
    QTest::newRow("other letters") << u"成歩堂"_s << "%E6%88%90%E6%AD%A9%E5%A0%82/char_icon"_ba;
    QTest::newRow("backslashes") << u"dgs\\Ryu"_s << "dgs/ryu/char_icon"_ba;
}

void AssetAddressesTest::characterIcons()
{
    QFETCH(QString, character);
    QFETCH(QByteArray, path);
    const AssetAddresses addresses(u"http://files.example/base"_s);
    QCOMPARE(addresses.characterIcon(character).toEncoded(), "http://files.example/base/characters/" + path);
    // Never out of the server's folder.
    const QString outside = addresses.characterIcon(u"../../../../"_s + character).toString();
    QVERIFY2(outside.startsWith(u"http://files.example/base/"_s), qPrintable(outside));
}

void AssetAddressesTest::filesOfAMessage_data()
{
    using ao2::ShoutModifier;
    const AssetAddresses from(u"http://files.example"_s);
    const QString nick = u"Phoenix"_s;
    QTest::addColumn<QList<QUrl>>("urls");
    QTest::addColumn<QStringList>("paths");
    QTest::newRow("standing") << from.emote(nick, u"Normal"_s, EmotePicture::Idle)
                              << QStringList{u"characters/phoenix/(a)normal"_s, u"characters/phoenix/(a)/normal"_s,
                                             u"characters/phoenix/normal"_s};
    QTest::newRow("talking") << from.emote(nick, u"poses/normal"_s, EmotePicture::Talking)
                             << QStringList{u"characters/phoenix/(b)poses/normal"_s,
                                            u"characters/phoenix/(b)/poses/normal"_s,
                                            u"characters/phoenix/poses/normal"_s};
    QTest::newRow("after the text") << from.emote(nick, u"normal"_s, EmotePicture::AfterText)
                                    << QStringList{u"characters/phoenix/(c)normal"_s,
                                                   u"characters/phoenix/(c)/normal"_s};
    QTest::newRow("a shout") << from.shoutPicture(nick, u"AA"_s, ShoutModifier::hold_it, QString())
                             << QStringList{u"characters/phoenix/holdit_bubble"_s, u"misc/aa/holdit_bubble"_s,
                                            u"misc/default/holdit_bubble"_s};
    QTest::newRow("its sound") << from.shoutSound(nick, QString(), ShoutModifier::take_that, QString())
                               << QStringList{u"characters/phoenix/takethat"_s, u"misc/default/takethat"_s};
    QTest::newRow("a custom shout") << from.shoutPicture(nick, QString(), ShoutModifier::custom, QString())
                                    << QStringList{u"characters/phoenix/custom"_s, u"misc/default/custom"_s};
    QTest::newRow("a custom shout with a name")
        << from.shoutPicture(nick, u"default"_s, ShoutModifier::custom, u"Not so fast.gif"_s)
        << QStringList{u"characters/phoenix/custom_objections/not so fast"_s,
                       u"misc/default/custom_objections/not so fast"_s};
    QTest::newRow("a sticker") << from.sticker(nick, QString()) << QStringList{u"themes/default/sticker/phoenix"_s};
    QTest::newRow("a sticker of a chatbox")
        << from.sticker(nick, u"AA"_s)
        << QStringList{u"misc/aa/sticker/phoenix"_s, u"themes/default/sticker/phoenix"_s};
    QTest::newRow("speed lines") << from.speedLines(nick, QString(), u"wit"_s)
                                 << QStringList{u"characters/phoenix/prosecution_speedlines"_s,
                                                u"misc/default/prosecution_speedlines"_s};
    QTest::newRow("speed lines of the others")
        << from.speedLines(nick, QString(), u"jud"_s)
        << QStringList{u"characters/phoenix/defense_speedlines"_s, u"misc/default/defense_speedlines"_s};
    QTest::newRow("blips") << from.blips(
        u"Male"_s) << QStringList{u"sounds/blips/male"_s, u"sounds/general/sfx-blipmale"_s, u"sounds/general/male"_s};
    QTest::newRow("a background") << QList{from.backgroundPicture(u"Gs4"_s, u"defenseempty"_s),
                                           from.backgroundFile(u"../Gs4"_s)}
                                  << QStringList{u"background/gs4/defenseempty"_s, u"gs4/design.ini"_s};
    QTest::newRow("single files") << QList{from.characterFile(nick), from.preanimation(nick, u"Point"_s),
                                           from.sound(u"sfx-Gavel"_s)}
                                  << QStringList{u"characters/phoenix/char.ini"_s, u"characters/phoenix/point"_s,
                                                 u"sounds/general/sfx-gavel"_s};
}

void AssetAddressesTest::filesOfAMessage()
{
    QFETCH(QList<QUrl>, urls);
    QFETCH(QStringList, paths);
    QStringList found;
    for (const QUrl &url : std::as_const(urls)) {
        QCOMPARE(url.host(), u"files.example"_s);
        found << url.path(QUrl::FullyDecoded).sliced(1);
    }
    QCOMPARE(found, paths);
}

QTEST_GUILESS_MAIN(AssetAddressesTest)
#include "tst_assetaddresses.moc"
