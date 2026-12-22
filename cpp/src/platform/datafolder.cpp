#include "platform/datafolder.h"

#include <QDir>
#include <QFileInfo>

using namespace Qt::StringLiterals;

namespace ao::platform {

namespace {

QString childPath(const QString &parent, QLatin1StringView name)
{
    return parent.isEmpty() ? QString() : QDir(parent).filePath(name);
}

bool isFolder(const QString &path)
{
    return !path.isEmpty() && QFileInfo(path).isDir();
}

bool createFolder(const QString &path)
{
    return !path.isEmpty() && QDir().mkpath(path);
}

} // namespace

std::expected<DataFolder, QString> resolveDataFolder(const QString &programFolder, const QString &systemDataFolder)
{
    const QString portable = childPath(programFolder, portableFolderName);
    const QString system = childPath(systemDataFolder, systemFolderName);

    if (isFolder(portable)) {
        return DataFolder {.path = portable, .portable = true};
    }
    if (isFolder(system)) {
        return DataFolder {.path = system, .portable = false};
    }
    if (createFolder(portable)) {
        return DataFolder {.path = portable, .portable = true};
    }
    if (createFolder(system)) {
        return DataFolder {.path = system, .portable = false};
    }
    return std::unexpected(u"no data folder could be created; tried \"%1\" and \"%2\""_s.arg(portable, system));
}

} // namespace ao::platform
