// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/fonts.h"

#include "app/packages.h"

#include <QDir>
#include <QDirListing>
#include <QFile>
#include <QFontDatabase>
#include <QLoggingCategory>
#include <QtConcurrentRun>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcFonts, "ao.app.fonts", QtInfoMsg)

constexpr QLatin1StringView folderName{"fonts"};
constexpr qsizetype mostFiles = 200;
constexpr qint64 largestFile = 64LL * 1024 * 1024;

// With those in folders inside.
QStringList fontFilesIn(const QStringList &folders)
{
    QStringList files;
    for (const QString &folder : folders) {
        using enum QDirListing::IteratorFlag;
        const QDirListing entries(folder, QStringList{u"*.ttf"_s, u"*.otf"_s, u"*.ttc"_s},
                                  FilesOnly | Recursive | ResolveSymlinks);
        for (const auto &file : entries) {
            if (files.size() == mostFiles) {
                break;
            }
            if (file.size() <= largestFile) {
                files.append(file.filePath());
            }
        }
    }
    return files;
}

} // namespace

Fonts::Fonts(config::Settings &settings, QString folder, QString packagesFolder)
    : m_settings(settings), m_folder(std::move(folder)), m_packagesFolder(std::move(packagesFolder))
{
    connect(&m_settings, &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key == m_settings.mediaFolders.key()) {
            look();
        }
    });
    look();
}

Fonts::~Fonts() = default;

void Fonts::look()
{
    const auto read
        = [known = m_files, folder = m_folder, packages = m_packagesFolder, mediaFolders = m_settings.mediaFolders()] {
              QStringList folders;
              if (!folder.isEmpty()) {
                  folders.append(folder);
              }
              const QStringList places = mediaFolders + (packages.isEmpty() ? QStringList() : packagesIn(packages));
              for (const QString &place : places) {
                  folders.append(QDir(place).filePath(folderName));
              }
              QList<File> files;
              const QStringList paths = fontFilesIn(folders);
              for (const QString &path : paths) {
                  QFile file(path);
                  if (!known.contains(path) && file.open(QIODevice::ReadOnly)) {
                      files.append({.path = path, .content = file.readAll()});
                  }
              }
              return files;
          };
    QtConcurrent::run(read).then(this, [this](const QList<File> &files) { add(files); });
}

void Fonts::add(const QList<File> &files)
{
    for (const File &file : files) {
        if (m_files.contains(file.path) || m_files.size() >= mostFiles) {
            continue;
        }
        m_files.insert(file.path);
        if (QFontDatabase::addApplicationFontFromData(file.content) < 0) {
            qCWarning(lcFonts).noquote() << file.path << "is not a font that can be used";
        }
    }
}

} // namespace ao::app

#include "moc_fonts.cpp"
