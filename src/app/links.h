// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>
#include <QUrl>

namespace ao::app {

// A piece of a text. One that is a web address has the page it leads to.
struct TextPiece
{
    QString text;
    QUrl page;
    bool operator==(const TextPiece &) const = default;
};

// The whole text in pieces, cut where web addresses begin and end: "http://", "https://" and "www.".
[[nodiscard]] QList<TextPiece> findLinks(const QString &text);

// Opens it in the browser. The addresses come from servers, and any that is no web page could start a program.
void openWebPage(const QUrl &address);

} // namespace ao::app
