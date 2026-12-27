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

// Whether the text has a link to this address, written as the theme gets it.
[[nodiscard]] bool hasLink(const QString &text, const QString &address);

// Opens it in the browser. A theme can put any address together, also one with what the player writes, so its links are
// first looked up among those it was given. The addresses come from servers, and any that is no web page could start a
// program.
void openWebPage(const QUrl &address);

} // namespace ao::app
