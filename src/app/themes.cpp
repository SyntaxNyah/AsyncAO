// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/themes.h"

#include <QDir>
#include <QDirListing>
#include <QFile>
#include <QFileInfo>
#include <QLoggingCategory>
#include <QRegularExpression>
#include <QSet>
#include <QTimeZone>
#include <QtConcurrentRun>

#include <algorithm>
#include <array>
#include <chrono>
#include <expected>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcThemes, "ao.app.themes", QtInfoMsg)

constexpr auto changePause = 150ms;
// So that a folder with something else in it does not keep the program busy.
constexpr qsizetype mostFiles = 5000;

constexpr QLatin1StringView shippedFolder{":/themes/"};
constexpr std::array shippedThemes{Themes::defaultName, QLatin1StringView("square"), QLatin1StringView("starter")};
// Before the name of a player's own theme, which can be that of a shipped one.
constexpr QLatin1StringView ownPrefix{"folder/"};
constexpr QLatin1StringView ownName{"my-"};
constexpr QLatin1StringView ownTitle{"My "};

constexpr QLatin1StringView userStyleName{"user.css"};

bool isShipped(const QString &name)
{
    return std::ranges::find(shippedThemes, name) != shippedThemes.end();
}

Themes::Choice choiceOf(const QString &id, const QString &folder)
{
    const auto info = ui::readThemeInfo(folder);
    Themes::Choice choice{.id = id, .info = info.value_or(ui::ThemeInfo()), .problem = {}};
    if (!info) {
        choice.problem = info.error().message;
    }
    if (choice.info.title.isEmpty()) {
        choice.info.title = QFileInfo(folder).fileName();
    }
    return choice;
}

QList<Themes::Choice> choicesIn(const QString &ownFolder)
{
    QList<Themes::Choice> choices;
    for (const QLatin1StringView name : shippedThemes) {
        choices.append(choiceOf(name, shippedFolder + name));
    }
    if (ownFolder.isEmpty()) {
        return choices;
    }
    const QDir own(ownFolder);
    const QStringList names = own.entryList(QDir::Dirs | QDir::NoDotAndDotDot, QDir::Name | QDir::IgnoreCase);
    for (const QString &name : names) {
        // There are also folders that only have the player's sizes for a shipped theme.
        if (const QString folder = own.filePath(name); QFile::exists(QDir(folder).filePath(ui::layoutName))) {
            choices.append(choiceOf(ownPrefix + name, folder));
        }
    }
    return choices;
}

// The name without what copy() adds to one.
QString nameOfOriginal(const QString &folder)
{
    static const QRegularExpression number(u"-\\d+$"_s);
    QString name = QFileInfo(folder).fileName();
    if (name.startsWith(ownName)) {
        name = name.sliced(ownName.size()).remove(number);
    }
    return name;
}

QString titleOfOriginal(const QString &title)
{
    static const QRegularExpression number(u" \\d+$"_s);
    return title.startsWith(ownTitle) ? title.sliced(ownTitle.size()).remove(number) : title;
}

std::expected<void, QString> writeTitle(const QString &path, const QString &title)
{
    static const QRegularExpression element(u"<title>[^<]*</title>"_s);
    QFile file(path);
    if (!file.open(QIODevice::ReadWrite)) {
        return std::unexpected(file.errorString());
    }
    QString layout = QString::fromUtf8(file.readAll());
    layout.replace(element, u"<title>%1</title>"_s.arg(title.toHtmlEscaped()));
    file.seek(0);
    file.resize(0);
    file.write(layout.toUtf8());
    return file.flush() ? std::expected<void, QString>() : std::unexpected(file.errorString());
}

// The name of the new folder. Without the player's sizes, which belong to the old one.
std::expected<QString, QString> copyTheme(const QString &from, const QString &title, const QString &ownFolder)
{
    const QDir own(ownFolder);
    const QString original = nameOfOriginal(from);
    int number = 1;
    const auto nameWithNumber = [&original, &number]() -> QString {
        return ownName + original + (number > 1 ? u"-%1"_s.arg(number) : QString());
    };
    while (own.exists(nameWithNumber())) {
        ++number;
    }
    QString name = nameWithNumber();
    const QDir to(own.filePath(name));
    qsizetype count = 0;
    using enum QDirListing::IteratorFlag;
    const QDirListing files(from, FilesOnly | Recursive | ResolveSymlinks);
    for (const auto &entry : files) {
        const QString file = entry.filePath();
        const QString inside = QDir(from).relativeFilePath(file);
        if (inside == userStyleName) {
            continue;
        }
        if (++count > mostFiles) {
            return std::unexpected(u"it has more than %1 files"_s.arg(mostFiles));
        }
        const QString copy = to.filePath(inside);
        if (!QDir().mkpath(QFileInfo(copy).path()) || !QFile::copy(file, copy)) {
            return std::unexpected(u"%1 cannot be written"_s.arg(copy));
        }
        // Those of the program cannot be changed, and neither could the copy.
        QFile::setPermissions(copy, QFile::permissions(copy) | QFile::WriteOwner | QFile::WriteUser);
    }
    const QString newTitle = ownTitle + titleOfOriginal(title) + (number > 1 ? u" %1"_s.arg(number) : QString());
    return writeTitle(to.filePath(ui::layoutName), newTitle).transform([&name] { return name; });
}

} // namespace

struct Themes::Reading
{
    QString folder;
    QString userStyle;
    Files files;
    ui::ReadTheme theme;
};

Themes::Themes(config::Settings &settings, QString folder, const QString &started)
    : m_settings(settings), m_ownFolder(std::move(folder))
{
    m_changeTimer.setSingleShot(true);
    m_changeTimer.setInterval(changePause);
    connect(&m_changeTimer, &QTimer::timeout, this, &Themes::checkFiles);
    connect(&m_watcher, &QFileSystemWatcher::fileChanged, this, [this] { m_changeTimer.start(); });
    connect(&m_watcher, &QFileSystemWatcher::directoryChanged, this, [this](const QString &changed) {
        m_changeTimer.start();
        if (changed == m_ownFolder) {
            look();
        }
    });
    connect(&m_settings, &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key == m_settings.themeName.key()) {
            choose();
        } else if (key == m_settings.themeSubtheme.key()) {
            load();
        }
    });
    m_folder = started.isEmpty() ? folderOf(m_settings.themeName())
        : isShipped(started)     ? folderOf(started)
                                 : QDir::cleanPath(started);
    load();
}

bool Themes::isDefault() const
{
    return m_folder == shippedFolder + defaultName;
}

QString Themes::folderOf(const QString &id) const
{
    if (!id.startsWith(ownPrefix)) {
        return shippedFolder + id;
    }
    return QDir(m_ownFolder).filePath(QFileInfo(id.sliced(ownPrefix.size())).fileName());
}

QString Themes::wantedSubtheme() const
{
    const QString chosen = m_settings.themeSubtheme();
    return chosen.isEmpty() ? m_serverSubtheme : chosen;
}

bool Themes::isLayoutLocked() const
{
    return m_settings.lockedLayouts().contains(m_settings.themeName());
}

void Themes::setLayoutLocked(bool isLocked)
{
    QStringList locked = m_settings.lockedLayouts();
    locked.removeAll(m_settings.themeName());
    if (isLocked) {
        locked.append(m_settings.themeName());
    }
    m_settings.lockedLayouts.set(locked);
}

void Themes::useDefault()
{
    m_settings.themeName.set(QString(defaultName));
    // It can be the setting already, and the command line have asked for another one.
    choose();
}

void Themes::choose()
{
    if (const QString folder = folderOf(m_settings.themeName()); folder != m_folder) {
        m_folder = folder;
        load();
    }
}

void Themes::setServerSubtheme(const QString &name)
{
    if (m_serverSubtheme != name) {
        m_serverSubtheme = name;
        load();
    }
}

Themes::Files Themes::filesIn(const QString &folder)
{
    Files files;
    // Those of the program never change.
    if (folder.startsWith(u':')) {
        return files;
    }
    using enum QDirListing::IteratorFlag;
    const QDirListing entries(folder, ExcludeOther | Recursive | ResolveSymlinks);
    for (const auto &file : entries) {
        if (files.size() == mostFiles) {
            break;
        }
        const QString path = file.filePath();
        // The program writes the sizes there itself. Editors and Git keep hidden files.
        const bool isIgnored
            = QDir(folder).relativeFilePath(path) == userStyleName || path.sliced(folder.size()).contains(u"/."_s);
        if (!isIgnored) {
            files.insert(path,
                         file.isDir() ? Files::mapped_type()
                                      : Files::mapped_type(file.lastModified(QTimeZone::LocalTime), file.size()));
        }
    }
    return files;
}

void Themes::load()
{
    if (m_isLoading) {
        m_isOutdated = true;
        return;
    }
    m_isLoading = true;
    m_isOutdated = false;
    const QString userStyle = m_ownFolder.isEmpty()
        ? QString()
        : QDir(m_ownFolder).filePath(QFileInfo(m_folder).fileName() + u'/' + userStyleName);
    QtConcurrent::run([folder = m_folder, userStyle, subtheme = wantedSubtheme()] {
        // The files first, so that a change while they are read is not missed.
        Files files = filesIn(folder);
        return Reading{.folder = folder,
                       .userStyle = userStyle,
                       .files = std::move(files),
                       .theme = ui::readTheme(folder, {.userStyle = userStyle, .subtheme = subtheme})};
    }).then(this, [this](const Reading &reading) {
        m_isLoading = false;
        if (m_isOutdated) {
            load();
        } else {
            applyLoaded(reading);
        }
    });
}

void Themes::applyLoaded(const Reading &reading)
{
    m_files = reading.files;
    watchFiles(m_files);
    const auto warn = [](const ui::LoadError &error) {
        qCWarning(lcThemes).noquote() << u"%1:%2: %3"_s.arg(error.file).arg(error.line).arg(error.message);
    };
    const ui::LoadedTheme theme = ui::finishTheme(reading.theme);
    if (!theme) {
        m_problem = theme.error();
        warn(*m_problem);
        Q_EMIT problemChanged();
        return;
    }
    m_problem.reset();
    m_theme = *theme;
    if (m_theme->userStyleError) {
        warn(*m_theme->userStyleError);
    }
    if (!reading.userStyle.isEmpty() && (m_userStyle == nullptr || m_userStyle->file() != reading.userStyle)) {
        m_userStyle = std::make_unique<UserStyle>(reading.userStyle);
    }
    Q_EMIT changed();
    Q_EMIT problemChanged();
}

void Themes::watchFiles(const Files &files)
{
    QStringList wanted = files.keys();
    if (!m_folder.startsWith(u':') && QFileInfo::exists(m_folder)) {
        wanted.append(m_folder);
    }
    if (!m_choices.isEmpty() && QFileInfo::exists(m_ownFolder)) {
        wanted.append(m_ownFolder);
    }
    const QStringList followed = m_watcher.files() + m_watcher.directories();
    const auto without = [](QStringList paths, const QStringList &others) {
        const QSet<QString> gone(others.cbegin(), others.cend());
        paths.removeIf([&gone](const QString &path) { return gone.contains(path); });
        return paths;
    };
    if (const QStringList old = without(followed, wanted); !old.isEmpty()) {
        m_watcher.removePaths(old);
    }
    if (const QStringList added = without(wanted, followed); !added.isEmpty()) {
        m_watcher.addPaths(added);
        // What has changed since they were read was not followed yet.
        m_changeTimer.start();
    }
}

void Themes::checkFiles()
{
    if (m_isLoading) {
        m_changeTimer.start();
        return;
    }
    QtConcurrent::run(filesIn, m_folder).then(this, [this, folder = m_folder](const Files &files) {
        if (folder != m_folder || m_isLoading) {
            return;
        }
        if (files != m_files) {
            load();
        } else {
            // An editor that puts a new file in the place of the old one ends the following of it.
            watchFiles(files);
        }
    });
}

void Themes::look()
{
    QtConcurrent::run(choicesIn, m_ownFolder).then(this, [this](const QList<Choice> &choices) {
        m_choices = choices;
        watchFiles(m_files);
        Q_EMIT choicesChanged();
    });
}

void Themes::copy()
{
    if (m_theme == nullptr || m_ownFolder.isEmpty()) {
        return;
    }
    QtConcurrent::run(copyTheme, m_folder, m_theme->info.title, m_ownFolder)
        .then(this, [this](const std::expected<QString, QString> &name) {
            if (!name) {
                qCWarning(lcThemes).noquote() << "the theme cannot be copied:" << name.error();
                m_problem = ui::LoadError{
                    .file = m_ownFolder, .line = 0, .message = u"The theme cannot be copied: %1"_s.arg(name.error())};
                Q_EMIT problemChanged();
                return;
            }
            m_settings.themeName.set(QString(ownPrefix + *name));
            look();
            Q_EMIT folderWanted(QDir(m_ownFolder).filePath(*name));
        });
}

void Themes::showFolder()
{
    if (!m_ownFolder.isEmpty() && QDir().mkpath(m_ownFolder)) {
        Q_EMIT folderWanted(m_ownFolder);
    }
}

} // namespace ao::app

#include "moc_themes.cpp"
