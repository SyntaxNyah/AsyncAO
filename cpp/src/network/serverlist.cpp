#include "network/serverlist.h"

#include <QCoreApplication>
#include <QHostAddress>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLoggingCategory>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QSet>
#include <QtConcurrentRun>

#include <algorithm>
#include <cmath>
#include <limits>
#include <utility>

namespace ao::network {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcServerList, "ao.network.serverlist", QtInfoMsg)

constexpr int maximumRedirects = 5;
// The longest name there can be in DNS.
constexpr qsizetype longestHost = 253;
constexpr int smallestPort = 1;
constexpr int largestPort = 65535;
constexpr QLatin1StringView webSocketScheme{"ws"};
constexpr QLatin1StringView secureWebSocketScheme{"wss"};

QString listText(const char *text)
{
    return QCoreApplication::translate("ServerList", text);
}

// Numbers in JSON are all doubles; only a whole number inside the range counts.
std::optional<int> wholeNumber(const QJsonValue &value, int smallest, int largest)
{
    if (!value.isDouble()) {
        return std::nullopt;
    }
    const double number = value.toDouble();
    if (!std::isfinite(number) || number != std::floor(number) || number < smallest || number > largest) {
        return std::nullopt;
    }
    return static_cast<int>(number);
}

std::optional<quint16> portOf(const QJsonValue &value)
{
    const auto port = wholeNumber(value, smallestPort, largestPort);
    if (!port) {
        return std::nullopt;
    }
    return static_cast<quint16>(*port);
}

QString cleanedText(const QJsonValue &value, bool keepLineBreaks)
{
    QString text = value.toString();
    text.removeIf(
        [keepLineBreaks](QChar c) { return c.category() == QChar::Other_Control && !(keepLineBreaks && c == u'\n'); });
    return text.trimmed();
}

bool isUsableHost(const QString &host)
{
    if (host.isEmpty() || host.size() > longestHost) {
        return false;
    }
    if (host.contains(u':')) {
        return QHostAddress(host).protocol() == QAbstractSocket::IPv6Protocol;
    }
    return std::ranges::none_of(host, [](QChar c) { return c.isSpace() || QStringView(u"/\\@?#[]%").contains(c); });
}

std::optional<ServerListEntry> entryFrom(const QJsonValue &row)
{
    if (!row.isObject()) {
        return std::nullopt;
    }
    const QJsonObject object = row.toObject();
    ServerListEntry entry{
        .host = cleanedText(object[u"ip"], false),
        .tcpPort = portOf(object[u"port"]),
        .webSocketPort = portOf(object[u"ws_port"]),
        .secureWebSocketPort = portOf(object[u"wss_port"]),
        .players = wholeNumber(object[u"players"], 0, std::numeric_limits<int>::max()).value_or(0),
        .name = cleanedText(object[u"name"], false),
        .description = cleanedText(object[u"description"], true),
    };
    if (!isUsableHost(entry.host)) {
        return std::nullopt;
    }
    return entry;
}

// Servers are the same when they are reached the same way.
QString identityOf(const ServerListEntry &entry)
{
    const QUrl url = webSocketUrl(entry);
    if (!url.isEmpty()) {
        return url.toString();
    }
    return entry.host.toLower() + u':' + QString::number(entry.tcpPort.value_or(0));
}

QUrl addressOf(QLatin1StringView scheme, const QString &host, quint16 port)
{
    QUrl url;
    url.setScheme(scheme);
    url.setHost(host);
    url.setPort(port);
    return url;
}

QNetworkRequest listRequest(const QUrl &address, std::chrono::milliseconds transferTimeout)
{
    const QString userAgent = QStringLiteral("%1/%2 (Desktop)")
                                  .arg(QCoreApplication::applicationName(), QCoreApplication::applicationVersion());
    QNetworkRequest request(address);
    request.setHeader(QNetworkRequest::UserAgentHeader, userAgent);
    request.setTransferTimeout(transferTimeout);
    request.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::NoLessSafeRedirectPolicy);
    request.setMaximumRedirectsAllowed(maximumRedirects);
    return request;
}

} // namespace

ServerSecurity securityOf(const ServerListEntry &entry)
{
    if (entry.secureWebSocketPort) {
        return ServerSecurity::SecureWebSocket;
    }
    if (entry.webSocketPort) {
        return ServerSecurity::WebSocket;
    }
    return ServerSecurity::LegacyTcp;
}

bool isJoinable(const ServerListEntry &entry)
{
    return securityOf(entry) != ServerSecurity::LegacyTcp;
}

QUrl webSocketUrl(const ServerListEntry &entry)
{
    if (entry.secureWebSocketPort) {
        return addressOf(secureWebSocketScheme, entry.host, *entry.secureWebSocketPort);
    }
    if (entry.webSocketPort) {
        return addressOf(webSocketScheme, entry.host, *entry.webSocketPort);
    }
    return {};
}

std::expected<QList<ServerListEntry>, QString> parseServerList(const QByteArray &json)
{
    QJsonParseError parseError;
    const QJsonDocument document = QJsonDocument::fromJson(json, &parseError);
    if (parseError.error != QJsonParseError::NoError) {
        return std::unexpected(listText(QT_TRANSLATE_NOOP("ServerList", "The server list is not valid JSON: %1"))
                                   .arg(parseError.errorString()));
    }
    if (!document.isArray()) {
        return std::unexpected(listText(QT_TRANSLATE_NOOP("ServerList", "The server list is not a list.")));
    }
    QList<ServerListEntry> entries;
    const QJsonArray rows = document.array();
    for (const auto row : rows) {
        if (auto entry = entryFrom(row)) {
            entries.append(std::move(*entry));
        }
    }
    return entries;
}

QList<ServerListEntry> mergeServerLists(const QList<QList<ServerListEntry>> &lists)
{
    QList<ServerListEntry> merged;
    QSet<QString> seen;
    for (const QList<ServerListEntry> &list : lists) {
        for (const ServerListEntry &entry : list) {
            if (!entry.host.isEmpty() && !seen.contains(identityOf(entry))) {
                seen.insert(identityOf(entry));
                merged.append(entry);
            }
        }
    }
    return merged;
}

void sortServers(QList<ServerListEntry> &servers)
{
    std::ranges::stable_sort(servers, [](const ServerListEntry &a, const ServerListEntry &b) {
        if (isJoinable(a) != isJoinable(b)) {
            return isJoinable(a);
        }
        if (a.players != b.players) {
            return a.players > b.players;
        }
        return a.name < b.name;
    });
}

std::expected<QUrl, QString> parseDirectAddress(const QString &text, bool secure)
{
    QString address = text.trimmed();
    if (address.isEmpty()) {
        return std::unexpected(listText(QT_TRANSLATE_NOOP("ServerList", "The server address is empty.")));
    }
    if (!address.contains(u"://")) {
        address.prepend((secure ? secureWebSocketScheme : webSocketScheme) + QLatin1StringView("://"));
    }
    QUrl url(address, QUrl::StrictMode);
    if (url.scheme() != webSocketScheme && url.scheme() != secureWebSocketScheme) {
        return std::unexpected(
            listText(QT_TRANSLATE_NOOP("ServerList", "The server address must start with ws:// or wss://.")));
    }
    const bool plainPath = url.path().isEmpty() || url.path() == u"/";
    if (!url.isValid() || url.host().isEmpty() || !plainPath || url.hasQuery() || url.hasFragment()
        || !url.userInfo().isEmpty() || url.port() < smallestPort || url.port() > largestPort) {
        return std::unexpected(
            listText(QT_TRANSLATE_NOOP("ServerList", "The server address needs a host and a port.")));
    }
    return url;
}

QList<QUrl> defaultServerListAddresses()
{
    return {QUrl(QStringLiteral("https://servers.aceattorneyonline.com/servers")),
            QUrl(QStringLiteral("https://servers.umineko.online/servers"))};
}

ServerListFetcher::ServerListFetcher(QList<QUrl> addresses, ProxySettings proxySettings,
                                     std::chrono::milliseconds transferTimeout, QObject *parent)
    : QObject(parent), m_addresses(std::move(addresses)), m_proxySettings(std::move(proxySettings)),
      m_transferTimeout(transferTimeout)
{
}

void ServerListFetcher::fetch()
{
    if (m_remaining > 0) {
        qCWarning(lcServerList) << "the lists are already being fetched";
        return;
    }
    if (m_addresses.isEmpty()) {
        Q_EMIT failed(listText(QT_TRANSLATE_NOOP("ServerList", "There is no server list to fetch.")));
        return;
    }
    m_remaining = m_addresses.size();
    m_results.assign(m_addresses.size(), std::unexpected(QString()));
    for (qsizetype index = 0; index < m_addresses.size(); ++index) {
        auto *watcher = new ProxyWatcher(this);
        connect(watcher, &QFutureWatcherBase::finished, this, [this, watcher, index] {
            const auto proxy = watcher->result();
            watcher->deleteLater();
            if (proxy) {
                download(index, *proxy);
            } else {
                finishList(index, std::unexpected(proxy.error()));
            }
        });
        watcher->setFuture(QtConcurrent::run(proxyFor, m_addresses.at(index), m_proxySettings));
    }
}

void ServerListFetcher::download(qsizetype index, const QNetworkProxy &proxy)
{
    const QUrl address = m_addresses.at(index);
    // A manager has one proxy, and each address has its own.
    auto *manager = new QNetworkAccessManager(this);
    manager->setProxy(proxy);
    QNetworkReply *reply = manager->get(listRequest(address, m_transferTimeout));

    connect(reply, &QNetworkReply::finished, this, [this, index, address, manager, reply] {
        const QString where = address.host();
        if (reply->error() != QNetworkReply::NoError) {
            finishList(index, std::unexpected(QStringLiteral("%1: %2").arg(where, reply->errorString())));
        } else if (auto list = parseServerList(reply->readAll())) {
            finishList(index, std::move(*list));
        } else {
            finishList(index, std::unexpected(QStringLiteral("%1: %2").arg(where, list.error())));
        }
        manager->deleteLater();
    });
}

void ServerListFetcher::finishList(qsizetype index, std::expected<QList<ServerListEntry>, QString> list)
{
    m_results[index] = std::move(list);
    if (--m_remaining > 0) {
        return;
    }
    QList<QList<ServerListEntry>> lists;
    QStringList errors;
    for (const auto &result : std::as_const(m_results)) {
        if (result) {
            lists.append(*result);
        } else {
            errors.append(result.error());
        }
    }
    const QList<ServerListEntry> merged = mergeServerLists(lists);
    if (merged.isEmpty() && !errors.isEmpty()) {
        Q_EMIT failed(errors.join(u'\n'));
    } else {
        Q_EMIT fetched(merged);
    }
}

} // namespace ao::network

#include "moc_serverlist.cpp"
