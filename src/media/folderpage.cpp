// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/folderpage.h"

#include <QRegularExpression>
#include <QSet>

namespace ao::media {

using namespace Qt::StringLiterals;

QStringList filesInPage(const QByteArray &html, const QUrl &folder)
{
    static const QRegularExpression link(uR"-(<a\s[^>]*?href\s*=\s*(?:"([^"]*)"|'([^']*)'))-"_s,
                                         QRegularExpression::CaseInsensitiveOption);
    QUrl page = folder;
    page.setPath(folder.path(QUrl::FullyDecoded) + u'/', QUrl::DecodedMode);
    QStringList files;
    QSet<QString> known;
    const QString text = QString::fromUtf8(html);
    for (const QRegularExpressionMatch &match : link.globalMatch(text)) {
        const QString address
            = (match.hasCaptured(1) ? match.captured(1) : match.captured(2)).replace(u"&amp;"_s, u"&"_s);
        const QUrl url = page.resolved(QUrl(address));
        const QString name = url.fileName(QUrl::FullyDecoded);
        // Those with a query sort the page.
        if (name.isEmpty() || url.hasQuery() || url.adjusted(QUrl::RemoveFilename) != page || known.contains(name)) {
            continue;
        }
        known.insert(name);
        files.append(name);
    }
    return files;
}

} // namespace ao::media
