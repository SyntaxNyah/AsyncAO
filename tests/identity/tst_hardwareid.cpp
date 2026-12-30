// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "identity/hardwareid.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::identity::hardwareIdFor;

class HardwareIdTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theGoClientHasTheSame_data();
    void theGoClientHasTheSame();
    void aServerIsTheSameHoweverItIsWritten();
    void everyServerGetsAnother();
    void thisMachineHasOne();
};

void HardwareIdTest::theGoClientHasTheSame_data()
{
    QTest::addColumn<QUrl>("server");
    QTest::addColumn<QStringList>("machine");
    QTest::addColumn<QString>("expected");

    // Made with AsyncAO 2.
    QTest::newRow("Windows") << QUrl(u"ws://one.example.com:50001"_s)
                             << QStringList{u"sid=S-1-5-21-1"_s, u"machineguid=abc"_s}
                             << u"asyncao-3211516ede461b901b82d48ffc328a185691a1649ee16ae0260366a9475116fd"_s;
    QTest::newRow("Linux, IPv6") << QUrl(u"wss://[2001:db8::1]:443"_s) << QStringList{u"machineid=abc"_s}
                                 << u"asyncao-df209e62aeafbb166da26a821ab0cf75462a543db9aeae804d1d06da97c7d7b2"_s;
}

void HardwareIdTest::theGoClientHasTheSame()
{
    QFETCH(QUrl, server);
    QFETCH(QStringList, machine);
    QFETCH(QString, expected);

    QCOMPARE(hardwareIdFor(server, machine), expected);
}

void HardwareIdTest::aServerIsTheSameHoweverItIsWritten()
{
    const QString expected = hardwareIdFor(QUrl(u"ws://one.example.com:50001"_s));

    QCOMPARE(hardwareIdFor(QUrl(u"wss://One.Example.com:50001/"_s)), expected);
}

void HardwareIdTest::everyServerGetsAnother()
{
    QVERIFY(hardwareIdFor(QUrl(u"ws://one.example.com:50001"_s))
            != hardwareIdFor(QUrl(u"ws://one.example.com:50002"_s)));
}

void HardwareIdTest::thisMachineHasOne()
{
    const QUrl server(u"ws://one.example.com:50001"_s);

    QVERIFY(hardwareIdFor(server) != hardwareIdFor(server, {u"fallback=asyncao"_s}));
}

QTEST_GUILESS_MAIN(HardwareIdTest)
#include "tst_hardwareid.moc"
