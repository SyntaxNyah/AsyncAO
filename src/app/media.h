// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"
#include "media/mediamanager.h"
#include "passwords/passwordstore.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QThread>

namespace ao::app {

// The media manager on a thread of its own, following the settings.
class Media : public QObject
{
    Q_OBJECT

public:
    Media(config::Settings &settings, passwords::PasswordStore &passwords, const media::MediaOptions &options,
          const QString &packagesFolder);
    Q_DISABLE_COPY_MOVE(Media)
    ~Media() override;

    struct AssetServer
    {
        // The address of its files.
        QUrl assets;
        QString name;
    };

    [[nodiscard]] media::MediaManager &manager() { return *m_manager; }
    // Besides those it has. Does nothing without an address.
    void useServer(const QUrl &assets, const QString &name);
    // In the order in which they were joined.
    [[nodiscard]] const QList<AssetServer> &servers() const { return m_servers; }

Q_SIGNALS:
    void serverChanged(const QUrl &assets, const QList<QUrl> &mirrors);
    void foldersChanged(const QStringList &folders, const QStringList &packages);
    void sourcesChanged(ao::media::Sources sources);
    void proxyChanged(const ao::network::ProxySettings &proxy);

private:
    void onSettingChanged(const QString &key);
    void sendFolders();
    // With the extra hosts that the player has given it.
    void sendServer(const QUrl &assets);
    void sendSources();
    void sendProxy();

    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    QStringList m_packages;
    QList<AssetServer> m_servers;
    QThread m_thread;
    // Deleted on its thread.
    media::MediaManager *m_manager;
};

} // namespace ao::app
