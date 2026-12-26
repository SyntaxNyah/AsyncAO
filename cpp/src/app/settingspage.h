#pragma once

#include "app/handlers.h"
#include "app/pathdialog.h"
#include "app/searchfield.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QMediaDevices>
#include <QObject>

#include <functional>
#include <memory>

namespace ao::app {

// Hands `use` the proxy for new connections: the settings with the proxy's password, which the password store may still
// be reading. A manual proxy with a user name waits for it; every other one is used at once. Nothing is called when
// `context` is gone before the password arrives.
void withProxySettings(config::Settings &settings, passwords::PasswordStore &passwords, QObject *context,
                       const std::function<void(const network::ProxySettings &)> &use);

// Connects the controls of an open screen with the settings, in both directions. A setting has its key as its name,
// with dots instead of slashes, as in bind="network.proxy.mode".
class SettingsPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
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
    SearchField m_search{m_handlers, m_screen, QStringLiteral("settings"), this};
};

} // namespace ao::app
