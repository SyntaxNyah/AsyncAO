// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/savefile.h"

#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QSaveFile>

namespace ao::values {

using namespace Qt::StringLiterals;

std::expected<void, QString> saveFile(const QString &path, const QByteArray &bytes)
{
    if (!QDir().mkpath(QFileInfo(path).path())) {
        return std::unexpected(QCoreApplication::translate("SaveFile", "Its folder cannot be made."));
    }
    QSaveFile file(path);
    if (!file.open(QIODevice::WriteOnly) || file.write(bytes) != bytes.size() || !file.commit()) {
        return std::unexpected(file.errorString());
    }
    return {};
}

QString unusedFile(const QString &name, const QString &ending)
{
    QString file = name + ending;
    constexpr int second = 2;
    for (int number = second; QFileInfo::exists(file); ++number) {
        file = QStringLiteral("%1 (%2)%3").arg(name).arg(number).arg(ending);
    }
    return file;
}

QString keepDamagedFile(const QString &file)
{
    // The first free name, so that no earlier one is lost.
    int number = 1;
    while (QFile::exists(u"%1.broken%2"_s.arg(file).arg(number))) {
        ++number;
    }
    const QString name = u"%1.broken%2"_s.arg(file).arg(number);
    return QFile::rename(file, name) ? name : QString();
}

} // namespace ao::values
