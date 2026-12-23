#pragma once

#include <QNetworkProxy>
#include <QObject>
#include <QString>
#include <QUrl>

#include <expected>

namespace ao::network {
Q_NAMESPACE

enum class ProxyMode {
    System,
    Direct,
    Manual,
};
Q_ENUM_NS(ProxyMode)

struct ProxySettings
{
    ProxyMode mode = ProxyMode::System;
    // Both are used in manual mode only.
    QString address;
    QString bypass;
    bool operator==(const ProxySettings &) const = default;
};

// The proxy at an address the player typed, or what is wrong with it.
[[nodiscard]] std::expected<QNetworkProxy, QString> manualProxy(const QString &address);

// The proxy for one connection, or why the settings do not allow it. It can block while the system runs a proxy
// script, so it is called on the thread pool.
[[nodiscard]] std::expected<QNetworkProxy, QString> proxyFor(const QUrl &url, const ProxySettings &settings);

} // namespace ao::network
