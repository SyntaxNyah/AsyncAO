// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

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

struct ProxyLogin
{
    QString user;
    QString password;
    bool operator==(const ProxyLogin &) const = default;
};

struct ProxySettings
{
    ProxyMode mode = ProxyMode::System;
    // The rest is used in manual mode only.
    QString address;
    QString bypass;
    ProxyLogin login;
    bool operator==(const ProxySettings &) const = default;
};

// The proxy at an address the player typed, or what is wrong with it. The address cannot hold the login, because it is
// saved where everyone can read it.
[[nodiscard]] std::expected<QNetworkProxy, QString> manualProxy(const QString &address, const ProxyLogin &login);

// The proxy for one connection, or why the settings do not allow it. It can block while the system runs a proxy
// script, so it is called on the thread pool.
[[nodiscard]] std::expected<QNetworkProxy, QString> proxyFor(const QUrl &url, const ProxySettings &settings);

} // namespace ao::network
