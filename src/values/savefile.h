// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QString>

#include <expected>

namespace ao::values {

// Writes a whole file and makes its folder when there is none. When it fails, what stood there before is still there,
// and the text says why.
std::expected<void, QString> saveFile(const QString &path, const QByteArray &bytes);

// The name with the ending, or with a number between them while there is such a file: "court (2).mp4".
[[nodiscard]] QString unusedFile(const QString &name, const QString &ending);

// Renames a file that cannot be used, so that saving does not write over it. Returns the new name; empty when it could
// not be renamed.
[[nodiscard]] QString keepDamagedFile(const QString &file);

} // namespace ao::values
