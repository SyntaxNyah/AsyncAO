// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QHostAddress>
#include <QList>
#include <QString>
#include <QStringList>

#include <utility>

namespace ao::network {

// The hosts that are reached without the proxy, in the syntax Windows, macOS and environment variables use.
class ProxyBypass
{
public:
    explicit ProxyBypass(const QString &list);

    // This computer itself always matches, because a proxy cannot reach it for us.
    [[nodiscard]] bool matches(const QString &host) const;

private:
    // An address and how many of its leading bits must match.
    using Subnet = std::pair<QHostAddress, int>;

    [[nodiscard]] static Subnet parseSubnet(const QString &entry);
    void add(const QString &entry);
    [[nodiscard]] bool matchesAddress(const QHostAddress &address) const;
    [[nodiscard]] bool matchesName(const QString &name) const;

    bool m_everything = false;
    bool m_namesWithoutDot = false;
    QStringList m_domains;
    QList<Subnet> m_subnets;
};

} // namespace ao::network
