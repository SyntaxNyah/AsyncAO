#include "courtroom/assetaddresses.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::courtroom::AssetAddresses;

class AssetAddressesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theBaseEndsInOneSlash_data();
    void theBaseEndsInOneSlash();
    void characterIcons_data();
    void characterIcons();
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

QTEST_GUILESS_MAIN(AssetAddressesTest)
#include "tst_assetaddresses.moc"
