#pragma once

#include <QByteArray>
#include <QStringList>
#include <QUrl>

namespace ao::media {

// The files that a web server's page of a folder links to: those right in the folder, each name once.
[[nodiscard]] QStringList filesInPage(const QByteArray &html, const QUrl &folder);

} // namespace ao::media
