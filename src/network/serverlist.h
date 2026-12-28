// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "network/proxy.h"

#include <QFutureWatcher>
#include <QList>
#include <QObject>
#include <QString>
#include <QUrl>

#include <chrono>
#include <expected>
#include <optional>

class QNetworkProxy;

namespace ao::network {

// One row of a server list. Every text is cleaned and every port is within 1 to 65535 when it comes from the parser.
struct ServerListEntry
{
    QString host;
    // The plain TCP port of the original protocol. AsyncAO never connects to it.
    std::optional<quint16> tcpPort;
    std::optional<quint16> webSocketPort;
    std::optional<quint16> secureWebSocketPort;
    int players = 0;
    QString name;
    QString description;
    bool operator==(const ServerListEntry &) const = default;
};

enum class ServerSecurity {
    SecureWebSocket,
    WebSocket,
    // Only a plain TCP port: the server stays in the list but cannot be joined.
    LegacyTcp,
};

[[nodiscard]] ServerSecurity securityOf(const ServerListEntry &entry);
[[nodiscard]] bool isJoinable(const ServerListEntry &entry);
// The address to connect to, wss before ws. Empty for a server that cannot be joined.
[[nodiscard]] QUrl webSocketUrl(const ServerListEntry &entry);

// Reads the JSON of a server list. Rows that cannot be used are left out; the list is an error only when the
// document is not a JSON array.
[[nodiscard]] std::expected<QList<ServerListEntry>, QString> parseServerList(const QByteArray &json);

// Puts the lists after each other and drops later copies of a server.
[[nodiscard]] QList<ServerListEntry> mergeServerLists(const QList<QList<ServerListEntry>> &lists);

// Joinable servers first, then by player count and name.
void sortServers(QList<ServerListEntry> &servers);

// The address from a player's "host:port" or ws:// or wss:// text. The port is required, as AO servers have no
// usual one. Text without a scheme gets wss:// when secure is set.
[[nodiscard]] std::expected<QUrl, QString> parseDirectAddress(const QString &text, bool secure);

// The public lists, most important first.
[[nodiscard]] QList<QUrl> defaultServerListAddresses();
// Of the list that this master server has: the address of the server, as in AO2-Client, or of the list itself. Not
// valid when it is no web address.
[[nodiscard]] QUrl serverListAddress(const QString &text);

// Downloads several lists at once and gives the servers of all that could be read.
// It lives on the thread that created it and needs an event loop there.
class ServerListFetcher : public QObject
{
    Q_OBJECT

public:
    static constexpr std::chrono::seconds defaultTransferTimeout{10};

    // The timeout ends a list that goes quiet for that long, for every list on its own.
    ServerListFetcher(QList<QUrl> addresses, ProxySettings proxySettings,
                      std::chrono::milliseconds transferTimeout = defaultTransferTimeout, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(ServerListFetcher)
    ~ServerListFetcher() override = default;

public Q_SLOTS:
    // A call while the lists are still coming is ignored.
    void fetch();

Q_SIGNALS:
    // Merged, in the order of the addresses, not sorted. Emitted when at least one list could be read.
    void fetched(const QList<ao::network::ServerListEntry> &servers);
    // Emitted when no list could be read, with the reason of each.
    void failed(const QString &error);

private:
    using ProxyWatcher = QFutureWatcher<std::expected<QNetworkProxy, QString>>;

    void download(qsizetype index, const QNetworkProxy &proxy);
    void finishList(qsizetype index, std::expected<QList<ServerListEntry>, QString> list);

    QList<QUrl> m_addresses;
    ProxySettings m_proxySettings;
    std::chrono::milliseconds m_transferTimeout;
    // One result per address while fetching: the list, or the reason it failed.
    QList<std::expected<QList<ServerListEntry>, QString>> m_results;
    qsizetype m_remaining = 0;
};

} // namespace ao::network
