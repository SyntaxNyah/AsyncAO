// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/links.h"

#include "values/webaddress.h"

#include <QDesktopServices>
#include <QRegularExpression>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// What ends a sentence around the address is not part of it, nor is a bracket that was opened before it.
QStringView withoutSentence(QStringView address)
{
    while (!address.isEmpty()) {
        const QChar last = address.back();
        const bool closes = last == u')' || last == u']';
        const QChar opening = last == u')' ? u'(' : u'[';
        const bool isAround = closes && address.count(last) > address.count(opening);
        if (!isAround && !u".,;:!?'*"_s.contains(last)) {
            break;
        }
        address.chop(1);
    }
    return address;
}

} // namespace

void openWebPage(const QUrl &address)
{
    if (values::isWebPage(address)) {
        QDesktopServices::openUrl(address);
    }
}

QList<TextPiece> findLinks(const QString &text)
{
    static const QRegularExpression start(uR"((?<!\w)(?:https?://|www\.)[^\s<>"]+)"_s,
                                          QRegularExpression::CaseInsensitiveOption);
    QList<TextPiece> pieces;
    qsizetype done = 0;
    for (const auto &match : start.globalMatch(text)) {
        const QString address = withoutSentence(match.capturedView()).toString();
        const QUrl page(address.startsWith(u"www."_s, Qt::CaseInsensitive) ? u"https://"_s + address : address);
        if (!values::isWebPage(page)) {
            continue;
        }
        if (match.capturedStart() > done) {
            pieces.append({.text = text.sliced(done, match.capturedStart() - done), .page = {}});
        }
        pieces.append({.text = address, .page = page});
        done = match.capturedStart() + address.size();
    }
    if (done < text.size()) {
        pieces.append({.text = text.sliced(done), .page = {}});
    }
    return pieces;
}

} // namespace ao::app
