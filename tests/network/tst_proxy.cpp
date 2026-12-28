// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "network/proxy.h"
#include "network/proxybypass.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::network::ProxyBypass;
using ao::network::proxyFor;
using ao::network::ProxyMode;
using ao::network::ProxySettings;

namespace {

QUrl serverAt(const QString &host)
{
    return QUrl(u"wss://%1:2096"_s.arg(host));
}

ProxySettings manualSettings(const QString &address, const QString &bypass = {})
{
    return {.mode = ProxyMode::Manual, .address = address, .bypass = bypass, .login = {}};
}

} // namespace

class ProxyTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void bypassMatches_data();
    void bypassMatches();
    void manualAddressIsRead_data();
    void manualAddressIsRead();
    void theLoginIsPassedOn();
    void unusableManualAddressIsAnError_data();
    void unusableManualAddressIsAnError();
    void aListedHostIsReachableDespiteABadAddress();
    void directModeUsesNoProxy();
    void thisComputerIsNeverProxied();
};

void ProxyTest::bypassMatches_data()
{
    QTest::addColumn<QString>("list");
    QTest::addColumn<QStringList>("matching");
    QTest::addColumn<QStringList>("others");

    QTest::newRow("real Windows list") << u"<local>;localhost;127.*;10.*;172.16.*;192.168.*"_s
                                       << QStringList{u"intranet"_s, u"localhost"_s,  u"127.0.0.1"_s,
                                                      u"10.0.0.7"_s, u"172.16.4.1"_s, u"192.168.99.240"_s}
                                       << QStringList{u"example.com"_s, u"11.0.0.7"_s, u"172.17.4.1"_s,
                                                      u"192.169.1.50"_s};
    QTest::newRow("<local> means names without a dot") << u"<local>"_s << QStringList{u"intranet"_s, u"build-server"_s}
                                                       << QStringList{u"intranet.corp.example"_s, u"10.0.0.7"_s};
    QTest::newRow("other lists leave names without a dot")
        << u"localhost"_s << QStringList{} << QStringList{u"intranet"_s};
    QTest::newRow("three octets") << u"192.168.1.*"_s << QStringList{u"192.168.1.255"_s}
                                  << QStringList{u"192.168.2.1"_s};
    QTest::newRow("name wildcard at the end matches nothing")
        << u"foo.*"_s << QStringList{} << QStringList{u"foo.com"_s, u"foo"_s};
    for (const char *rule : {"foo.com", ".foo.com", "*.foo.com"}) {
        QTest::newRow(rule) << QString::fromLatin1(rule)
                            << QStringList{u"foo.com"_s, u"api.foo.com"_s, u"a.b.foo.com"_s, u"FOO.COM"_s}
                            << QStringList{u"notfoo.com"_s, u"foo.com.evil.test"_s, u"barfoo.com"_s};
    }
    QTest::newRow("subnets, one in the short macOS form")
        << u"169.254/16,10.1.0.0/16"_s << QStringList{u"169.254.10.1"_s, u"10.1.2.3"_s}
        << QStringList{u"10.2.2.3"_s, u"169.253.0.1"_s};
    QTest::newRow("single addresses") << u"8.8.8.8;[2001:db8::1]"_s
                                      << QStringList{u"8.8.8.8"_s, u"2001:db8::1"_s, u"[2001:db8::1]"_s}
                                      << QStringList{u"8.8.8.9"_s, u"2001:db8::2"_s};
    QTest::newRow("this computer always")
        << u"<-loopback>"_s << QStringList{u"localhost"_s, u"app.localhost"_s, u"127.9.9.9"_s, u"::1"_s, u"[::1]"_s}
        << QStringList{u"example.com"_s};
    QTest::newRow("star means everything")
        << u"*"_s << QStringList{u"example.com"_s, u"10.0.0.1"_s, u"intranet"_s, u"2606:4700::1111"_s} << QStringList{};
    QTest::newRow("both separators and spaces")
        << u"a.test; b.test ,c.test,,"_s << QStringList{u"a.test"_s, u"b.test"_s, u"c.test"_s}
        << QStringList{u"d.test"_s};
    QTest::newRow("empty") << QString() << QStringList{} << QStringList{u"example.com"_s, u"10.0.0.1"_s};
}

void ProxyTest::bypassMatches()
{
    QFETCH(QString, list);
    QFETCH(QStringList, matching);
    QFETCH(QStringList, others);

    const ProxyBypass bypass(list);

    for (const QString &host : matching) {
        QVERIFY2(bypass.matches(host), qPrintable(host));
    }
    for (const QString &host : others) {
        QVERIFY2(!bypass.matches(host), qPrintable(host));
    }
}

void ProxyTest::manualAddressIsRead_data()
{
    QTest::addColumn<QString>("address");
    QTest::addColumn<QNetworkProxy>("expected");
    constexpr quint16 defaultPort = 80;
    constexpr quint16 typedPort = 8080;

    QTest::newRow("host and port") << u" proxy.test:8080 "_s
                                   << QNetworkProxy(QNetworkProxy::HttpProxy, u"proxy.test"_s, typedPort);
    QTest::newRow("no port") << u"http://proxy.test"_s
                             << QNetworkProxy(QNetworkProxy::HttpProxy, u"proxy.test"_s, defaultPort);
}

void ProxyTest::manualAddressIsRead()
{
    QFETCH(QString, address);
    QFETCH(QNetworkProxy, expected);

    const auto proxy = proxyFor(serverAt(u"example.test"_s), manualSettings(address));

    QVERIFY(proxy.has_value());
    QCOMPARE(*proxy, expected);
}

void ProxyTest::theLoginIsPassedOn()
{
    ProxySettings settings = manualSettings(u"proxy.test:8080"_s);
    settings.login = {.user = u"me"_s, .password = u"p@ss"_s};

    const auto proxy = proxyFor(serverAt(u"example.test"_s), settings);

    QVERIFY(proxy.has_value());
    QCOMPARE(proxy->user(), settings.login.user);
    QCOMPARE(proxy->password(), settings.login.password);
}

void ProxyTest::unusableManualAddressIsAnError_data()
{
    QTest::addColumn<QString>("address");

    QTest::newRow("empty") << u" "_s;
    QTest::newRow("ftp") << u"ftp://nope"_s;
    QTest::newRow("socks") << u"socks5://nope:1080"_s;
    QTest::newRow("https") << u"https://proxy.test:443"_s;
    QTest::newRow("no host") << u"http://:8080"_s;
    QTest::newRow("login in the address") << u"http://me:secret@proxy.test:8080"_s;
    QTest::newRow("only a name in the address") << u"me@proxy.test:8080"_s;
}

void ProxyTest::unusableManualAddressIsAnError()
{
    QFETCH(QString, address);

    QVERIFY(!proxyFor(serverAt(u"example.test"_s), manualSettings(address)).has_value());
}

void ProxyTest::aListedHostIsReachableDespiteABadAddress()
{
    const auto proxy = proxyFor(serverAt(u"lan.test"_s), manualSettings(u"ftp://nope"_s, u"lan.test"_s));

    QVERIFY(proxy.has_value());
    QCOMPARE(proxy->type(), QNetworkProxy::NoProxy);
}

void ProxyTest::directModeUsesNoProxy()
{
    const ProxySettings settings{.mode = ProxyMode::Direct, .address = u"proxy.test:8080"_s, .bypass = {}, .login = {}};

    const auto proxy = proxyFor(serverAt(u"example.test"_s), settings);

    QVERIFY(proxy.has_value());
    QCOMPARE(proxy->type(), QNetworkProxy::NoProxy);
}

void ProxyTest::thisComputerIsNeverProxied()
{
    for (const ProxySettings &settings : {ProxySettings{}, manualSettings(u"proxy.test:8080"_s)}) {
        const auto proxy = proxyFor(serverAt(u"127.0.0.1"_s), settings);
        QVERIFY(proxy.has_value());
        QCOMPARE(proxy->type(), QNetworkProxy::NoProxy);
    }
}

QTEST_GUILESS_MAIN(ProxyTest)
#include "tst_proxy.moc"
