// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "network/proxy.h"

#include "network/proxybypass.h"

#include <QCoreApplication>
#include <QNetworkProxyFactory>
#include <QNetworkProxyQuery>

namespace ao::network {

namespace {

constexpr int defaultProxyPort = 80;

QString proxyText(const char *text)
{
    return QCoreApplication::translate("Proxy", text);
}

QNetworkProxy systemProxy(const QUrl &url)
{
    // Systems keep proxies per scheme and know none for WebSockets, which need the tunnel that https uses.
    QUrl tunnelUrl = url;
    tunnelUrl.setScheme(QStringLiteral("https"));
    const QList<QNetworkProxy> proxies = QNetworkProxyFactory::systemProxyForQuery(QNetworkProxyQuery(tunnelUrl));
    for (const QNetworkProxy &proxy : proxies) {
        if (proxy.type() == QNetworkProxy::NoProxy
            || proxy.capabilities().testFlag(QNetworkProxy::TunnelingCapability)) {
            return proxy;
        }
    }
    return QNetworkProxy::NoProxy;
}

} // namespace

std::expected<QNetworkProxy, QString> manualProxy(const QString &address, const ProxyLogin &login)
{
    QString text = address.trimmed();
    if (!text.contains(QStringLiteral("://"))) {
        text.prepend(QStringLiteral("http://"));
    }
    const QUrl url(text, QUrl::StrictMode);
    if (url.scheme() == u"https") {
        return std::unexpected(proxyText(
            QT_TRANSLATE_NOOP("Proxy", "The proxy address in Settings starts with https://, which is not supported.")));
    }
    if (url.scheme() != u"http" || url.host().isEmpty()) {
        return std::unexpected(
            proxyText(QT_TRANSLATE_NOOP("Proxy", "The proxy address in Settings could not be read.")));
    }
    if (!url.userInfo().isEmpty()) {
        return std::unexpected(proxyText(
            QT_TRANSLATE_NOOP("Proxy", "The user name and the password of the proxy have fields of their own.")));
    }
    const auto port = static_cast<quint16>(url.port(defaultProxyPort));
    return QNetworkProxy(QNetworkProxy::HttpProxy, url.host(), port, login.user, login.password);
}

std::expected<QNetworkProxy, QString> proxyFor(const QUrl &url, const ProxySettings &settings)
{
    const bool manual = settings.mode == ProxyMode::Manual;
    const ProxyBypass bypass(manual ? settings.bypass : QString());
    if (settings.mode == ProxyMode::Direct || bypass.matches(url.host())) {
        return QNetworkProxy(QNetworkProxy::NoProxy);
    }
    if (manual) {
        return manualProxy(settings.address, settings.login);
    }
    return systemProxy(url);
}

} // namespace ao::network
