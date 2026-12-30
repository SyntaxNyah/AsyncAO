// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "network/proxybypass.h"

#include <QRegularExpression>

#include <algorithm>

namespace ao::network {

namespace {

constexpr int bitsPerOctet = 8;
constexpr int ipv4AddressBits = 32;
constexpr int ipv6AddressBits = 128;

QString withoutBrackets(QString host)
{
    if (host.startsWith(u'[') && host.endsWith(u']')) {
        return host.sliced(1, host.size() - 2);
    }
    return host;
}

} // namespace

ProxyBypass::ProxyBypass(const QString &list)
{
    static const QRegularExpression separator(QStringLiteral("[;,]"));
    const QStringList entries = list.toLower().split(separator, Qt::SkipEmptyParts);
    for (const QString &entry : entries) {
        add(entry.trimmed());
    }
}

ProxyBypass::Subnet ProxyBypass::parseSubnet(const QString &entry)
{
    if (entry.contains(u'/')) {
        return QHostAddress::parseSubnet(entry);
    }
    if (entry.endsWith(QStringLiteral(".*"))) {
        const QString octets = entry.chopped(2);
        const auto octetCount = octets.count(u'.') + 1;
        return QHostAddress::parseSubnet(QStringLiteral("%1/%2").arg(octets).arg(octetCount * bitsPerOctet));
    }
    const QHostAddress address(entry);
    const bool isIpv6 = address.protocol() == QAbstractSocket::IPv6Protocol;
    return {address, isIpv6 ? ipv6AddressBits : ipv4AddressBits};
}

void ProxyBypass::add(const QString &entry)
{
    if (entry.isEmpty() || entry == u"<-loopback>") {
        return;
    }
    if (entry == u"*") {
        m_everything = true;
        return;
    }
    if (entry == u"<local>") {
        m_namesWithoutDot = true;
        return;
    }

    const Subnet subnet = parseSubnet(withoutBrackets(entry));
    if (!subnet.first.isNull()) {
        m_subnets.append(subnet);
        return;
    }

    // "*.example.com", ".example.com" and "example.com" all mean the domain and everything under it.
    QString domain = entry;
    if (domain.startsWith(u'*')) {
        domain.removeFirst();
    }
    if (domain.startsWith(u'.')) {
        domain.removeFirst();
    }
    if (!domain.isEmpty()) {
        m_domains.append(domain);
    }
}

bool ProxyBypass::matches(const QString &host) const
{
    const QString name = withoutBrackets(host.toLower());
    const QHostAddress address(name);
    if (name == u"localhost" || name.endsWith(QStringLiteral(".localhost")) || address.isLoopback()) {
        return true;
    }
    if (m_everything) {
        return true;
    }
    return address.isNull() ? matchesName(name) : matchesAddress(address);
}

bool ProxyBypass::matchesAddress(const QHostAddress &address) const
{
    return std::ranges::any_of(m_subnets, [&address](const Subnet &subnet) { return address.isInSubnet(subnet); });
}

bool ProxyBypass::matchesName(const QString &name) const
{
    if (m_namesWithoutDot && !name.contains(u'.')) {
        return true;
    }
    return std::ranges::any_of(m_domains, [&name](const QString &domain) {
        const QString subdomainEnding = u'.' + domain;
        return name == domain || name.endsWith(subdomainEnding);
    });
}

} // namespace ao::network
