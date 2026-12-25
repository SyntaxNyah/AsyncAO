#include "values/savefile.h"

#include <QCoreApplication>
#include <QDir>
#include <QFileInfo>
#include <QSaveFile>

namespace ao::values {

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

} // namespace ao::values
