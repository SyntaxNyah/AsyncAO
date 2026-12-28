// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QStringList>
#include <QUrl>

namespace ao::media {

// The files that a web server's page of a folder links to: those right in the folder, each name once.
[[nodiscard]] QStringList filesInPage(const QByteArray &html, const QUrl &folder);

} // namespace ao::media
