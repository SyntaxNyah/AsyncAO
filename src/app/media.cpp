// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/media.h"

#include "app/packages.h"
#include "app/proxysettings.h"

#include <QtConcurrentRun>

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

Media::Media(config::Settings &settings, passwords::PasswordStore &passwords, const media::MediaOptions &options,
             const QString &packagesFolder)
    : m_settings(settings), m_passwords(passwords), m_manager(new media::MediaManager(options))
{
    m_manager->moveToThread(&m_thread);
    connect(&m_thread, &QThread::finished, m_manager, &QObject::deleteLater);
    connect(this, &Media::serverChanged, m_manager, &media::MediaManager::useServer);
    connect(this, &Media::foldersChanged, m_manager, &media::MediaManager::setFolders);
    connect(this, &Media::sourcesChanged, m_manager, &media::MediaManager::setSources);
    connect(this, &Media::proxyChanged, m_manager, &media::MediaManager::setProxy);
    connect(&m_settings, &config::Settings::valueChanged, this, &Media::onSettingChanged);
    connect(&m_passwords, &passwords::PasswordStore::changed, this, &Media::sendProxy);
    m_thread.setObjectName(u"media"_s);
    m_thread.start();

    sendSources();
    sendFolders();
    sendProxy();
    QtConcurrent::run(packagesIn, packagesFolder).then(this, [this](const QStringList &packages) {
        m_packages = packages;
        if (!packages.isEmpty()) {
            sendFolders();
        }
    });
}

Media::~Media()
{
    m_thread.quit();
    m_thread.wait();
}

void Media::useServer(const QUrl &assets, const QString &name)
{
    if (!assets.isEmpty() && !std::ranges::contains(m_servers, assets, &AssetServer::assets)) {
        m_servers.append({.assets = assets, .name = name});
        sendServer(assets);
    }
}

void Media::sendServer(const QUrl &assets)
{
    const QStringList hosts = m_settings.extraHosts().value(assets.toString()).toStringList();
    QList<QUrl> mirrors;
    std::ranges::transform(hosts, std::back_inserter(mirrors), [](const QString &host) { return QUrl(host); });
    Q_EMIT serverChanged(assets, mirrors);
}

void Media::onSettingChanged(const QString &key)
{
    if (key.startsWith(u"network/proxy/")) {
        sendProxy();
    } else if (key == m_settings.mediaFolders.key()) {
        sendFolders();
    } else if (key == m_settings.extraHosts.key()) {
        for (const AssetServer &server : std::as_const(m_servers)) {
            sendServer(server.assets);
        }
    } else if (key.startsWith(u"media/")) {
        sendSources();
    }
}

void Media::sendFolders()
{
    Q_EMIT foldersChanged(m_settings.mediaFolders(), m_packages);
}

void Media::sendSources()
{
    media::Sources sources;
    sources.setFlag(media::Source::Folders, m_settings.mediaUsesFolders());
    sources.setFlag(media::Source::Packages, m_settings.mediaUsesPackages());
    sources.setFlag(media::Source::Web, m_settings.mediaUsesWeb());
    Q_EMIT sourcesChanged(sources);
}

void Media::sendProxy()
{
    withProxySettings(m_settings, m_passwords, this,
                      [this](const network::ProxySettings &proxy) { Q_EMIT proxyChanged(proxy); });
}

} // namespace ao::app

#include "moc_media.cpp"
