// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>

#include <expected>
#include <functional>
#include <optional>

namespace ao::update {

// What the updater creates next to the program. It deletes nothing that is not named here or in the list of what it
// replaced.
inline constexpr QLatin1StringView stagingFolderName{".asyncao-update"};
inline constexpr QLatin1StringView lockFileName{".asyncao-update.lock"};
inline constexpr QLatin1StringView replacedListName{"asyncao-replaced.txt"};
inline constexpr QLatin1StringView oldSuffix{".old"};

// What an update replaces.
struct Installation
{
    QString folder;
    // The program's file, relative to the folder. An update has to bring it.
    QString program;
    // The program is one file, the download itself.
    bool isSingleFile = false;
    // The player's data next to the program; an update that names it is refused.
    QString dataFolderName;
};

// Where this program is installed, or nothing when it cannot replace itself. The system is that of
// QSysInfo::kernelType() and appImage the environment variable APPIMAGE.
[[nodiscard]] std::optional<Installation> installationFor(QStringView system, const QString &programPath,
                                                          const QString &appImage, const QString &dataFolderName);

[[nodiscard]] bool canWrite(const QString &folder);

// Whether a path out of an archive or the list of replaced files stays in its folder and names nothing of ours.
[[nodiscard]] bool isSafePath(QStringView path, const QString &dataFolderName);

// Unpacks a zip file and gives the paths of its files.
[[nodiscard]] std::expected<QStringList, QString> unpack(const QString &zipFile, const QString &folder,
                                                         const QString &dataFolderName,
                                                         const std::function<bool()> &isCancelled);

// Moves the files from the staged folder into the installation, renaming what they replace to *.old. A failure undoes
// every step.
[[nodiscard]] std::expected<void, QString> swapIn(const QString &staged, const QStringList &files,
                                                  const Installation &installation);

// The zip file for Windows has no folders, because the updater of AsyncAO 2 refuses them. What belongs in folders is in
// this archive, and goes into place at the first start.
inline constexpr QLatin1StringView foldersArchiveName{"asyncao.files"};

// Unpacks that archive over the installation and removes it. Without one there is nothing to do.
[[nodiscard]] std::expected<void, QString> unpackFolders(const Installation &installation);

// Removes what earlier updates left. What is still in use stays for the next time.
void removeLeftovers(const Installation &installation);

} // namespace ao::update
