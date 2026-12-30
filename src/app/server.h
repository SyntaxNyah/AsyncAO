// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/connections.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/serverfeatures.h"
#include "courtroom/serverstate.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QTimer>
#include <QUrl>

#include <chrono>
#include <functional>
#include <memory>

namespace ao::app {

struct ServerInfo
{
    QUrl url;
    QString name;
    // As the public lists name it; empty for any other server.
    QString listedName;
};

// A server with one connection to it, and what is the same for all players on that connection. It outlives its
// connections: when one is lost, it can make another.
class Server : public QObject
{
    Q_OBJECT

public:
    // Makes a connection to the server, a new one each time.
    using Dial = std::function<std::unique_ptr<Connection>()>;

    // The first connection is there at once. It opens with open().
    Server(Dial dial, ServerInfo info);
    Q_DISABLE_COPY_MOVE(Server)
    ~Server() override;

    [[nodiscard]] const ServerInfo &info() const { return m_info; }

    void open();
    // Closes the connection and makes no other one, because the first player leaves.
    void close();
    // Null once it is closed.
    [[nodiscard]] const Connection *connection() const { return m_connection.get(); }
    void addPlayer(const std::shared_ptr<courtroom::PlayerSession> &player);
    void removePlayer(const std::shared_ptr<courtroom::PlayerSession> &player);

    // Whether it tries again when the connection is lost. Never after a kick or a ban.
    void setReconnects(bool reconnects);
    // Tries at once instead of waiting for the next time.
    void reconnect();
    // The connection is lost, and it tries to get another one.
    [[nodiscard]] bool isAway() const { return m_isAway; }
    // Why the connection was lost.
    [[nodiscard]] const QString &problem() const { return m_problem; }

    [[nodiscard]] const courtroom::AssetAddresses &assets() const { return m_assets; }
    [[nodiscard]] const courtroom::ServerFeatures &features() const { return m_features; }
    [[nodiscard]] const QStringList &characters() const { return m_characters; }
    [[nodiscard]] const QList<courtroom::PlayerInfo> &players() const { return m_players; }
    [[nodiscard]] bool isModerator() const { return m_isModerator; }

Q_SIGNALS:
    // A new one after one that was lost. Connect to its players before it opens.
    void connectionMade();
    // The server has let the first player in, so it can take others.
    void joined();
    // The connection is lost, and the server is dialed again.
    void lost(const QString &reason);
    // The connection is lost, and there will be no other one.
    void ended(const QString &reason);
    // The files, the features or the characters.
    void changed();
    // It can come many times in a row, while people join.
    void playersChanged();
    void moderatorChanged();
    void loginRefused();
    void packetReceived(const ao::protocol::ReceivedPacket &packet);

private:
    void connectServerSession();
    void onClosed(const QString &reason);
    void onJoined();
    void end(const QString &reason);

    ServerInfo m_info;
    Dial m_dial;
    std::unique_ptr<Connection> m_connection;
    QTimer m_retryTimer;
    std::chrono::milliseconds m_pause;
    bool m_reconnects = false;
    bool m_hasJoined = false;
    bool m_isAway = false;
    bool m_isDialing = false;
    bool m_hasEnded = false;
    QString m_problem;
    courtroom::AssetAddresses m_assets;
    courtroom::ServerFeatures m_features;
    QStringList m_characters;
    QList<courtroom::PlayerInfo> m_players;
    bool m_isModerator = false;
};

} // namespace ao::app
