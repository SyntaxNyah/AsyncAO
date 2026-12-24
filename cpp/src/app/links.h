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

// Whether the browser may be asked to open it. Other addresses could start programs.
[[nodiscard]] bool isWebPage(const QUrl &address);

} // namespace ao::app
