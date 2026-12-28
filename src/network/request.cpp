// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "network/request.h"

#include <QCoreApplication>

namespace ao::network {

using namespace Qt::StringLiterals;

QNetworkRequest requestFor(const QUrl &address)
{
    QNetworkRequest request(address);
    request.setHeader(
        QNetworkRequest::UserAgentHeader,
        u"%1/%2 (Desktop)"_s.arg(QCoreApplication::applicationName(), QCoreApplication::applicationVersion()));
    return request;
}

QNetworkRequest fileRequest(const QUrl &address, std::chrono::milliseconds quiet)
{
    constexpr int mostRedirects = 5;
    QNetworkRequest request = requestFor(address);
    request.setTransferTimeout(quiet);
    request.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::NoLessSafeRedirectPolicy);
    request.setMaximumRedirectsAllowed(mostRedirects);
    return request;
}

} // namespace ao::network
