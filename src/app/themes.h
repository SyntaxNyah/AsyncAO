// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/userstyle.h"
#include "config/settings.h"
#include "ui/theme.h"

#include <QDateTime>
#include <QFileSystemWatcher>
#include <QList>
#include <QMap>
#include <QObject>
#include <QTimer>

#include <memory>
#include <optional>

namespace ao::app {

// The theme in use, and those the player can choose from. A theme is always whole: nothing that it leaves out comes
// from another one. One that lies in a folder is followed, so that what its maker saves shows at once; while there is a
// mistake in it, the last version without one stays.
class Themes : public QObject
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView defaultName{"default"};

    // A theme that the player can choose.
    struct Choice
    {
        // What the setting has for it.
        QString id;
        ui::ThemeInfo info;
        // Why it cannot be used; empty when nothing is wrong at first sight.
        QString problem;
    };

    // The folder is that of the player's own themes and styles; empty to have none. `started` is the theme that the
    // command line asks for, by its name or its folder, and counts until the player chooses another one.
    Themes(config::Settings &settings, QString folder, const QString &started = {});

    // Null until the first one is loaded.
    [[nodiscard]] const std::shared_ptr<const ui::Theme> &theme() const { return m_theme; }
    // Why the theme, as it is now, cannot be used.
    [[nodiscard]] const std::optional<ui::LoadError> &problem() const { return m_problem; }
    // The folder of the theme, for messages in the log.
    [[nodiscard]] const QString &folder() const { return m_folder; }
    [[nodiscard]] bool isDefault() const;
    // The sizes that the player has chosen in this theme; null when there is no place to keep them.
    [[nodiscard]] UserStyle *userStyle() const { return m_userStyle.get(); }

    // Whether the player has locked the sizes and places in the theme they chose.
    [[nodiscard]] bool isLayoutLocked() const;
    void setLayoutLocked(bool isLocked);

    void useDefault();
    // What the server of the player asks for; empty for nothing. The player's own choice wins.
    void setServerSubtheme(const QString &name);

    // Empty until look() has found them.
    [[nodiscard]] const QList<Choice> &choices() const { return m_choices; }
    void look();
    // Copies the theme in use into a folder of its own, chooses that one and shows the folder.
    void copy();
    // Shows the folder with the player's own themes.
    void showFolder();

Q_SIGNALS:
    // There is another theme, or a new version of it.
    void changed();
    void problemChanged();
    void choicesChanged();
    // The system's file manager should show this folder.
    void folderWanted(const QString &folder);

private:
    // When each file was changed, and how large it is.
    using Files = QMap<QString, std::pair<QDateTime, qint64>>;
    struct Reading;

    [[nodiscard]] static Files filesIn(const QString &folder);
    [[nodiscard]] QString folderOf(const QString &id) const;
    [[nodiscard]] QString wantedSubtheme() const;
    void choose();
    void load();
    void applyLoaded(const Reading &reading);
    void watchFiles(const Files &files);
    void checkFiles();

    config::Settings &m_settings;
    QString m_ownFolder;
    QString m_folder;
    QString m_serverSubtheme;

    std::shared_ptr<const ui::Theme> m_theme;
    std::optional<ui::LoadError> m_problem;
    std::unique_ptr<UserStyle> m_userStyle;
    bool m_isLoading = false;
    // Something has changed while it was loading.
    bool m_isOutdated = false;

    // The theme's files as they were when it was read.
    Files m_files;
    QFileSystemWatcher m_watcher;
    // Editors and file managers change a file in several steps.
    QTimer m_changeTimer;
    QList<Choice> m_choices;
};

} // namespace ao::app
