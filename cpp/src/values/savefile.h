#pragma once

#include <QByteArray>
#include <QString>

#include <expected>

namespace ao::values {

// Writes a whole file and makes its folder when there is none. When it fails, what stood there before is still there,
// and the text says why.
std::expected<void, QString> saveFile(const QString &path, const QByteArray &bytes);

} // namespace ao::values
