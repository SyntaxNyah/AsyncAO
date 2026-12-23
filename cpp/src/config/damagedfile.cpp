#include "config/damagedfile.h"

#include <QFile>

namespace ao::config {

using namespace Qt::StringLiterals;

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

} // namespace ao::config
