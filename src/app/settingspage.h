// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/pathdialog.h"
#include "app/searchtext.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QMediaDevices>
#include <QObject>

#include <memory>

namespace ao::app {

// Connects the controls of an open screen with the settings, in both directions. A setting has its key as its name,
// with dots instead of slashes, as in bind="network.proxy.mode".
class SettingsPage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    SettingsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords);

private:
    void handleValues();
    void editProxyAddress(const QString &address);
    // The folder that is typed in; empty while it cannot be added.
    [[nodiscard]] QString newFolder() const;
    void addFolder();
    void showFolders();
    void showDevices();
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    // As typed. Only an address that can be used becomes the setting.
    QString m_proxyAddress;
    QString m_shownTab;
    QString m_folder;
    PathDialog m_folderDialog{this};
    // Only once they are to be seen, because asking the system for them takes a moment.
    std::unique_ptr<QMediaDevices> m_devices;
    SearchText m_search{m_handlers, m_screen, QStringLiteral("settings"), this};
};

} // namespace ao::app
