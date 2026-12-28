#include "app/savedservers.h"

#include "network/serverlist.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QVariantMap>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QLatin1StringView nameKey{"name"};
constexpr QLatin1StringView urlKey{"url"};
constexpr QLatin1StringView descriptionKey{"description"};
constexpr QLatin1StringView timeKey{"at"};

QVariantMap written(const SavedServer &server)
{
    return {{nameKey, server.name}, {urlKey, server.url.toString()}, {descriptionKey, server.description}};
}

// Leaves out what is no server, and later copies.
QList<SavedServer> readServers(const QVariantList &list)
{
    QList<SavedServer> servers;
    for (const QVariant &item : list) {
        const QVariantMap map = item.toMap();
        const auto url = network::parseDirectAddress(map.value(urlKey).toString(), false);
        const bool isNew
            = url && std::ranges::none_of(servers, [&url](const auto &other) { return other.url == *url; });
        if (isNew && servers.size() < SavedServers::mostSaved) {
            const QString name = map.value(nameKey).toString().simplified();
            servers.append({.name = name.isEmpty() ? url->authority() : name,
                            .url = *url,
                            .description = map.value(descriptionKey).toString()});
        }
    }
    return servers;
}

qsizetype indexOf(const QList<SavedServer> &servers, const QUrl &url)
{
    const auto found = std::ranges::find(servers, url, &SavedServer::url);
    return found == servers.end() ? -1 : found - servers.begin();
}

} // namespace

QList<SavedServer> SavedServers::saved() const
{
    return readServers(m_settings.savedServers());
}

void SavedServers::write(const QList<SavedServer> &servers)
{
    QVariantList list;
    const QList<SavedServer> kept = servers.first(std::min(servers.size(), mostSaved));
    for (const SavedServer &server : kept) {
        list.append(written(server));
    }
    m_settings.savedServers.set(list);
}

void SavedServers::save(const SavedServer &server)
{
    QList<SavedServer> servers = saved();
    const qsizetype place = indexOf(servers, server.url);
    if (place < 0) {
        servers.append(server);
    } else {
        servers[place] = server;
    }
    write(servers);
}

void SavedServers::remove(const QUrl &url)
{
    QList<SavedServer> servers = saved();
    servers.removeIf([&url](const SavedServer &server) { return server.url == url; });
    write(servers);
}

bool SavedServers::change(const QUrl &url, const SavedServer &server)
{
    QList<SavedServer> servers = saved();
    const qsizetype place = indexOf(servers, url);
    const qsizetype other = indexOf(servers, server.url);
    if (place < 0 || (other >= 0 && other != place)) {
        return false;
    }
    servers[place] = server;
    write(servers);
    return true;
}

void SavedServers::move(const QUrl &url, qsizetype places)
{
    QList<SavedServer> servers = saved();
    const qsizetype from = indexOf(servers, url);
    if (from < 0) {
        return;
    }
    servers.move(from, std::clamp<qsizetype>(from + places, 0, servers.size() - 1));
    write(servers);
}

QByteArray SavedServers::asText() const
{
    QVariantList list;
    const QList<SavedServer> known = saved();
    for (const SavedServer &server : known) {
        list.append(written(server));
    }
    return QJsonDocument(QJsonArray::fromVariantList(list)).toJson();
}

std::optional<qsizetype> SavedServers::addFromText(const QByteArray &text)
{
    const QJsonDocument document = QJsonDocument::fromJson(text);
    if (!document.isArray()) {
        return std::nullopt;
    }
    QList<SavedServer> servers = saved();
    const qsizetype before = servers.size();
    const QList<SavedServer> read = readServers(document.array().toVariantList());
    for (const SavedServer &server : read) {
        if (indexOf(servers, server.url) < 0 && servers.size() < mostSaved) {
            servers.append(server);
        }
    }
    write(servers);
    return servers.size() - before;
}

QList<ServerVisit> SavedServers::visits() const
{
    QList<ServerVisit> visits;
    const QVariantList saved = m_settings.serverVisits();
    for (const QVariant &item : saved) {
        const QVariantMap map = item.toMap();
        if (const auto url = network::parseDirectAddress(map.value(urlKey).toString(), false)) {
            visits.append({.name = map.value(nameKey).toString(),
                           .url = *url,
                           .at = QDateTime::fromSecsSinceEpoch(map.value(timeKey).toLongLong())});
        }
    }
    return visits;
}

void SavedServers::visited(const ServerVisit &visit)
{
    QList<ServerVisit> all = visits();
    all.removeIf([&visit](const ServerVisit &other) { return other.url == visit.url; });
    all.prepend(visit);
    QVariantList list;
    const QList<ServerVisit> recent = all.first(std::min(all.size(), mostVisits));
    for (const ServerVisit &kept : recent) {
        list.append(
            QVariantMap{{nameKey, kept.name}, {urlKey, kept.url.toString()}, {timeKey, kept.at.toSecsSinceEpoch()}});
    }
    m_settings.serverVisits.set(list);
}

} // namespace ao::app
