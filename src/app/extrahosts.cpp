// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/extrahosts.h"

#include "ui/flag.h"
#include "values/webaddress.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr qsizetype mostHosts = 8;

} // namespace

ExtraHosts::ExtraHosts(ui::Screen &screen, config::Settings &settings, Media &media)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_media(media)
{
    m_handlers.onValue(u"media.hosts.server"_s, {{u"media.hosts.servers"_s}}, [this](const QString &server) {
        m_chosen = server;
        show();
    });
    m_handlers.onValue(u"media.host"_s, [this](const QString &address) {
        m_typed = address;
        show();
    });
    m_handlers.onAction(u"media.host.add"_s, [this](const QString &) { add(); });
    m_handlers.onNumber(u"media.host.remove"_s, {{u"media.hosts"_s}}, [this](int number) {
        QStringList changedHosts = hosts();
        if (number >= 0 && number < changedHosts.size()) {
            changedHosts.remove(number);
            set(changedHosts);
        }
    });
    m_handlers.onNumber(u"media.host.up"_s, {{u"media.hosts"_s}}, [this](int number) {
        QStringList changedHosts = hosts();
        if (number > 0 && number < changedHosts.size()) {
            changedHosts.swapItemsAt(number, number - 1);
            set(changedHosts);
        }
    });
    connect(&m_settings, &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key == m_settings.extraHosts.key()) {
            show();
        }
    });
    connect(&m_media, &Media::serverChanged, this, &ExtraHosts::show);
    show();
}

QUrl ExtraHosts::cleaned(const QString &address)
{
    QUrl url(address.trimmed(), QUrl::StrictMode);
    if (!values::isWebPage(url)) {
        return {};
    }
    url = url.adjusted(QUrl::RemoveQuery | QUrl::RemoveFragment | QUrl::RemoveUserInfo);
    if (!url.path().endsWith(u'/')) {
        url.setPath(url.path() + u'/');
    }
    return url;
}

QString ExtraHosts::server() const
{
    if (!m_chosen.isEmpty()) {
        return m_chosen;
    }
    const QList<Media::AssetServer> &joined = m_media.servers();
    return joined.isEmpty() ? m_settings.extraHosts().keys().value(0) : joined.constLast().assets.toString();
}

QStringList ExtraHosts::hosts() const
{
    return m_settings.extraHosts().value(server()).toStringList();
}

QString ExtraHosts::problem() const
{
    const QString address = cleaned(m_typed).toString();
    if (address.isEmpty()) {
        return u"address"_s;
    }
    if (address == server() || hosts().contains(address)) {
        return u"known"_s;
    }
    return hosts().size() < mostHosts ? QString() : u"full"_s;
}

void ExtraHosts::add()
{
    if (server().isEmpty() || !problem().isEmpty()) {
        return;
    }
    const QString address = cleaned(m_typed).toString();
    m_typed.clear();
    set(hosts() + QStringList{address});
}

void ExtraHosts::set(const QStringList &hosts)
{
    QVariantMap hostsByServer = m_settings.extraHosts();
    if (hosts.isEmpty()) {
        hostsByServer.remove(server());
    } else {
        hostsByServer.insert(server(), hosts);
    }
    m_settings.extraHosts.set(hostsByServer);
}

void ExtraHosts::show()
{
    QList<ui::Model::Entry> servers;
    for (const Media::AssetServer &joined : m_media.servers()) {
        servers.prepend({{u"id"_s, joined.assets.toString()}, {u"title"_s, joined.name}});
    }
    // Those of earlier times have no name any more.
    const QStringList saved = m_settings.extraHosts().keys();
    for (const QString &address : saved) {
        if (!std::ranges::contains(m_media.servers(), QUrl(address), &Media::AssetServer::assets)) {
            servers.append({{u"id"_s, address}, {u"title"_s, address}});
        }
    }
    QList<ui::Model::Entry> entries;
    const QStringList shown = hosts();
    for (const QString &address : shown) {
        entries.append({{u"id"_s, QString::number(entries.size())},
                        {u"address"_s, address},
                        {u"first"_s, ui::flag(entries.isEmpty())}});
    }
    const QString reason = problem();
    // The screen has other pages with values of their own.
    ui::Model model = m_screen.model();
    model.lists.insert(u"media.hosts.servers"_s, servers);
    model.lists.insert(u"media.hosts"_s, entries);
    model.texts.insert(u"media.hosts.server"_s, server());
    model.fields.insert(u"media.host"_s, m_typed);
    model.texts.insert(u"media.host.unusable"_s, ui::flag(!reason.isEmpty()));
    model.texts.insert(u"media.host.problem"_s, m_typed.trimmed().isEmpty() ? QString() : reason);
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_extrahosts.cpp"
