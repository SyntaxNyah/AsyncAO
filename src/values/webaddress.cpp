// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/webaddress.h"

namespace ao::values {

bool isWebAddress(QStringView text)
{
    return text.startsWith(u"http://", Qt::CaseInsensitive) || text.startsWith(u"https://", Qt::CaseInsensitive);
}

bool isWebPage(const QUrl &address)
{
    return address.isValid() && !address.host().isEmpty()
        && (address.scheme() == u"https" || address.scheme() == u"http");
}

} // namespace ao::values
