#pragma once

#include <QLatin1StringView>
#include <QString>

#include <expected>

namespace ao::platform {

// Separate from the Go client's "config" and "AsyncAO" folders until the port replaces it.
inline constexpr QLatin1StringView portableFolderName {"config-qt"};
inline constexpr QLatin1StringView systemFolderName {"AsyncAO-Qt"};

struct DataFolder
{
    QString path;
    bool portable = false;
};

// The folder for preferences, cache and logs, created if needed. An existing portable folder next to the
// program wins, then an existing one in the system data folder; a fresh start is portable when the
// program's folder is writable.
[[nodiscard]] std::expected<DataFolder, QString> resolveDataFolder(const QString &programFolder,
                                                                   const QString &systemDataFolder);

} // namespace ao::platform
