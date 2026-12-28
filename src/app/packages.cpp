// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/packages.h"

#include <QDir>
#include <QFile>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

QStringList packagesIn(const QString &folder)
{
    const QDir dir(folder);
    // They come by name.
    QStringList names = dir.entryList(QDir::Dirs | QDir::NoDotAndDotDot, QDir::Name);
    QStringList packages;
    constexpr qint64 longestOrder = qint64{1024} * 1024;
    if (QFile order(dir.filePath(u"sorting.txt"_s)); order.open(QIODevice::ReadOnly)) {
        const QStringList lines = QString::fromUtf8(order.read(longestOrder)).split(u'\n');
        for (const QString &line : lines) {
            if (const QString name = line.trimmed(); names.removeOne(name)) {
                packages.append(dir.filePath(name));
            }
        }
    }
    for (const QString &name : std::as_const(names)) {
        packages.append(dir.filePath(name));
    }
    return packages;
}

} // namespace ao::app
