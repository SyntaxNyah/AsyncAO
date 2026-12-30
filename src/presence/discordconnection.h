// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "presence/activity.h"

#include <QByteArray>
#include <QDataStream>
#include <QJsonObject>
#include <QLocalSocket>
#include <QObject>
#include <QStringList>
#include <QTimer>

#include <chrono>
#include <optional>

namespace ao::presence {

// Where a Discord app on this computer listens.
[[nodiscard]] QStringList discordAddresses();

// Tells the Discord app on this computer what the player is doing, over its local socket and without a login. While
// Discord is not running it looks for it again from time to time, but only when there is something to show.
// It is moved to a thread of its own, because connecting can block.
class DiscordConnection : public QObject
{
    Q_OBJECT

public:
    static constexpr std::chrono::seconds defaultRetryInterval{30};

    DiscordConnection(QString applicationId, QStringList addresses,
                      std::chrono::milliseconds retryInterval = defaultRetryInterval);
    Q_DISABLE_COPY_MOVE(DiscordConnection)
    ~DiscordConnection() override;

public Q_SLOTS:
    // Nothing takes the player's activity off the profile and ends the connection.
    void show(const std::optional<ao::presence::Activity> &activity);

private Q_SLOTS:
    void connectToDiscord();
    void readFrames();
    void onDisconnected();

private:
    enum class State {
        Disconnected,
        // The greeting is sent.
        Greeting,
        Ready,
        // An activity is sent. Discord answers each one, and the next has to wait for that.
        Sending,
    };

    [[nodiscard]] bool openSocket();
    // False when it has not come as a whole yet.
    [[nodiscard]] bool readFrame();
    void handle(quint32 opcode, const QByteArray &payload);
    void handleAnswer(const QJsonObject &answer);
    void sendActivity();
    void send(quint32 opcode, const QByteArray &payload);
    void retryLater();

    QString m_applicationId;
    QStringList m_addresses;
    QLocalSocket m_socket{this};
    QDataStream m_stream{&m_socket};
    QTimer m_retryTimer{this};
    State m_state = State::Disconnected;
    std::optional<Activity> m_wanted;
    std::optional<Activity> m_sent;
    qint64 m_requests = 0;
};

} // namespace ao::presence
