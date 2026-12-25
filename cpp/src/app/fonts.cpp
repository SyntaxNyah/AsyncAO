#include "app/fonts.h"

#include "app/media.h"

#include <QDir>
#include <QDirIterator>
#include <QFile>
#include <QFontDatabase>
#include <QLoggingCategory>
#include <QtConcurrentRun>

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcFonts, "ao.app.fonts", QtInfoMsg)

constexpr QLatin1StringView folderName{"fonts"};
constexpr qsizetype mostFiles = 200;
constexpr qint64 largestFile = 64LL * 1024 * 1024;
constexpr double wholePercent = 100;

// With those in folders inside.
QStringList fontFilesIn(const QStringList &folders)
{
    QStringList files;
    for (const QString &folder : folders) {
        QDirIterator entries(folder, {u"*.ttf"_s, u"*.otf"_s, u"*.ttc"_s}, QDir::Files, QDirIterator::Subdirectories);
        while (entries.hasNext() && files.size() < mostFiles) {
            if (const QFileInfo file = entries.nextFileInfo(); file.size() <= largestFile) {
                files.append(file.filePath());
            }
        }
    }
    return files;
}

// Fits between the quotes of a style sheet.
bool isNameable(const QString &family)
{
    return std::ranges::none_of(family, [](QChar letter) { return u"\"';\\()"_s.contains(letter); });
}

} // namespace

Fonts::Fonts(config::Settings &settings, QString folder, QString packagesFolder)
    : m_settings(settings), m_folder(std::move(folder)), m_packagesFolder(std::move(packagesFolder))
{
    connect(&m_settings, &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key == m_settings.mediaFolders.key()) {
            look();
        } else if (key.startsWith(u"text/")) {
            Q_EMIT changed();
        }
    });
    look();
}

Fonts::~Fonts() = default;

void Fonts::look()
{
    const auto read
        = [known = m_files, folder = m_folder, packages = m_packagesFolder, own = m_settings.mediaFolders()] {
              QStringList folders;
              if (!folder.isEmpty()) {
                  folders.append(folder);
              }
              const QStringList places = own + (packages.isEmpty() ? QStringList() : packagesIn(packages));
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
    const qsizetype before = m_files.size();
    for (const File &file : files) {
        if (m_files.contains(file.path) || m_files.size() >= mostFiles) {
            continue;
        }
        m_files.insert(file.path);
        const int id = QFontDatabase::addApplicationFontFromData(file.content);
        if (id < 0) {
            qCWarning(lcFonts).noquote() << file.path << "is not a font that can be used";
            continue;
        }
        const QStringList families = QFontDatabase::applicationFontFamilies(id);
        for (const QString &family : families) {
            if (isNameable(family) && !m_own.contains(family)) {
                m_own.append(family);
            }
        }
    }
    if (m_files.size() != before) {
        m_own.sort(Qt::CaseInsensitive);
        Q_EMIT changed();
    }
}

QStringList Fonts::own() const
{
    return m_own;
}

QStringList Fonts::ofSystem() const
{
    QStringList families = QFontDatabase::families();
    families.removeIf([this](const QString &family) {
        // Those of themes have names that mean nothing to anyone, and "@" is for writing downwards.
        return m_own.contains(family) || family.startsWith(u"theme font ") || family.startsWith(u'@')
            || !isNameable(family) || QFontDatabase::isPrivateFamily(family)
            || !QFontDatabase::isSmoothlyScalable(family);
    });
    return families;
}

QHash<QString, QString> Fonts::variables() const
{
    const auto quoted = [](const QString &family) {
        return family.isEmpty() || !isNameable(family) ? QString() : u"\"%1\""_s.arg(family);
    };
    const auto share = [](int percent) {
        return percent == config::Settings::usualTextSize ? QString() : QString::number(percent / wholePercent);
    };
    return {{u"--own-font"_s, quoted(m_settings.interfaceFont())},
            {u"--own-message-font"_s, quoted(m_settings.messageFont())},
            {u"--own-name-font"_s, quoted(m_settings.nameFont())},
            {u"--own-log-font"_s, quoted(m_settings.logFont())},
            {u"--own-message-size"_s, share(m_settings.messageSize())},
            {u"--own-name-size"_s, share(m_settings.nameSize())},
            {u"--own-log-size"_s, share(m_settings.logSize())}};
}

} // namespace ao::app

#include "moc_fonts.cpp"
