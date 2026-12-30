// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/server.h"

#include <algorithm>
#include <utility>

namespace ao::app {

namespace {

// Before the first new connection. It doubles each time, up to the longest.
constexpr std::chrono::milliseconds firstPause{2000};
constexpr std::chrono::milliseconds longestPause{30000};

} // namespace

Server::Server(Dial dial, ServerInfo info)
    : m_info(std::move(info)), m_dial(std::move(dial)), m_connection(m_dial()), m_pause(firstPause)
{
    m_retryTimer.setSingleShot(true);
    connect(&m_retryTimer, &QTimer::timeout, this, &Server::reconnect);
    connectServerSession();
}

Server::~Server() = default;

void Server::connectServerSession()
{
    const courtroom::ServerSession *session = m_connection->server();
    connect(session, &courtroom::ServerSession::received, this, &Server::packetReceived);
    connect(session, &courtroom::ServerSession::assetAddressChanged, this, [this](const QString &address) {
        m_assets = courtroom::AssetAddresses(address);
        Q_EMIT changed();
    });
    connect(session, &courtroom::ServerSession::featuresChanged, this,
            [this](const courtroom::ServerFeatures &features) {
                m_features = features;
                Q_EMIT changed();
            });
    connect(session, &courtroom::ServerSession::charactersChanged, this,
            [this](const QList<courtroom::Character> &characters) {
                m_characters.clear();
                for (const courtroom::Character &character : characters) {
                    m_characters.append(character.name);
                }
                Q_EMIT changed();
            });
    connect(session, &courtroom::ServerSession::playersChanged, this,
            [this](const QList<courtroom::PlayerInfo> &players) {
                m_players = players;
                Q_EMIT playersChanged();
            });
    connect(session, &courtroom::ServerSession::moderatorStateChanged, this, [this](ao2::AuthState state) {
        // A login that fails does not end an earlier one.
        if (state == ao2::AuthState::failed) {
            Q_EMIT loginRefused();
            return;
        }
        m_isModerator = state == ao2::AuthState::success;
        Q_EMIT moderatorChanged();
    });
    connect(session, &courtroom::ServerSession::removed, this,
            [this](courtroom::RemovalKind kind, const QString &reason) {
                end((kind == courtroom::RemovalKind::Banned ? tr("%1 has banned you: %2") : tr("%1 has kicked you: %2"))
                        .arg(m_info.name, reason));
            });
    connect(m_connection->firstPlayer().get(), &courtroom::PlayerSession::ready, this, &Server::onJoined);
    const Connection *closing = m_connection.get();
    connect(closing, &Connection::closed, this, [this](const QString &error) {
        onClosed(error.isEmpty() ? tr("%1 closed the connection.").arg(m_info.name)
                                 : tr("%1: %2").arg(m_info.name, error));
    });
}

void Server::open()
{
    m_connection->open();
}

void Server::close()
{
    m_retryTimer.stop();
    m_connection.reset();
    end(tr("You have left %1 with your first character there.").arg(m_info.name));
}

void Server::addPlayer(const std::shared_ptr<courtroom::PlayerSession> &player)
{
    if (m_connection != nullptr) {
        m_connection->addPlayer(player);
    }
}

void Server::removePlayer(const std::shared_ptr<courtroom::PlayerSession> &player)
{
    if (m_connection != nullptr) {
        m_connection->removePlayer(player);
    }
}

void Server::end(const QString &reason)
{
    // The first reason is the real one; the end of the connection comes after it.
    if (!std::exchange(m_hasEnded, true)) {
        Q_EMIT ended(reason);
    }
}

void Server::setReconnects(bool reconnects)
{
    m_reconnects = reconnects;
    if (!reconnects && m_isAway) {
        m_retryTimer.stop();
        end(m_problem);
    }
}

void Server::onClosed(const QString &reason)
{
    if (m_hasEnded) {
        return;
    }
    if (!m_reconnects || !m_hasJoined) {
        end(reason);
        return;
    }
    m_problem = reason;
    m_isDialing = false;
    m_isAway = true;
    m_retryTimer.start(m_pause);
    m_pause = std::min(2 * m_pause, longestPause);
    Q_EMIT lost(reason);
}

void Server::reconnect()
{
    if (!m_isAway || std::exchange(m_isDialing, true)) {
        return;
    }
    m_retryTimer.stop();
    // The new server state comes with the new connection; this is what it only tells when there is something to tell.
    m_isModerator = false;
    m_players.clear();
    m_connection = m_dial();
    connectServerSession();
    Q_EMIT moderatorChanged();
    Q_EMIT connectionMade();
    m_connection->open();
}

void Server::onJoined()
{
    m_hasJoined = true;
    m_isAway = false;
    m_isDialing = false;
    m_problem.clear();
    m_pause = firstPause;
    Q_EMIT joined();
}

} // namespace ao::app

#include "moc_server.cpp"
