#pragma once

#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Connects the controls of an open screen with the settings, in both directions. A setting has its key as its name,
// with dots instead of slashes, as in bind="network.proxy.mode".
class SettingsPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    SettingsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords);

private:
    void edit(const QString &name, const QString &value);
    void editProxyAddress(const QString &address);
    void show();

    ui::Screen &m_screen;
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    // As typed. Only an address that can be used becomes the setting.
    QString m_proxyAddress;
};

} // namespace ao::app
