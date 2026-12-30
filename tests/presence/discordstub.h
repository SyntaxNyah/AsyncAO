// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QJsonDocument>
#include <QJsonObject>
#include <QList>
#include <QLocalServer>
#include <QLocalSocket>
#include <QUuid>
#include <QtEndian>

#include <array>

namespace ao::presence::stubs {

struct Frame
{
    quint32 opcode = 0;
    QJsonObject content;
};

// Takes the place of a Discord app on this computer, at an address no real one uses.
class DiscordStub
{
public:
    DiscordStub()
    {
        QObject::connect(&m_server, &QLocalServer::newConnection, &m_server, [this] {
            m_client = m_server.nextPendingConnection();
            m_received.clear();
            ++m_connections;
            QObject::connect(m_client, &QLocalSocket::readyRead, m_client, [this] { read(); });
        });
    }

    [[nodiscard]] QString address() const { return m_address; }
    bool start() { return m_server.listen(m_address); }
    // Answers every frame, as Discord does.
    void answerAll(bool answers) { m_answers = answers; }

    [[nodiscard]] int connections() const { return m_connections; }
    [[nodiscard]] bool isConnected() const
    {
        return m_client != nullptr && m_client->state() == QLocalSocket::ConnectedState;
    }
    [[nodiscard]] const QList<Frame> &frames() const { return m_frames; }
    // The activity that was sent last; empty when that takes it away. Other frames, such as answers to pings, can
    // follow.
    [[nodiscard]] QJsonObject activity() const
    {
        QJsonObject last;
        for (const Frame &frame : m_frames) {
            if (frame.content.value(QStringLiteral("cmd")) == QStringLiteral("SET_ACTIVITY")) {
                last = frame.content;
            }
        }
        return last.value(QStringLiteral("args")).toObject().value(QStringLiteral("activity")).toObject();
    }

    void send(quint32 opcode, const QByteArray &payload)
    {
        std::array<char, sizeof(quint32)> number{};
        qToLittleEndian(opcode, number.data());
        QByteArray frame(number.data(), number.size());
        qToLittleEndian(static_cast<quint32>(payload.size()), number.data());
        frame.append(number.data(), number.size());
        sendRaw(frame + payload);
    }
    void sendRaw(const QByteArray &bytes)
    {
        m_client->write(bytes);
        m_client->flush();
    }
    void disconnect() { m_client->disconnectFromServer(); }

private:
    void read()
    {
        constexpr qsizetype headerSize = 2 * sizeof(quint32);
        m_received += m_client->readAll();
        while (m_received.size() >= headerSize) {
            const QByteArray header = m_received.first(headerSize);
            const auto opcode = qFromLittleEndian<quint32>(header.constData());
            const auto length = qFromLittleEndian<quint32>(header.sliced(sizeof(quint32)).constData());
            if (m_received.size() < headerSize + static_cast<qsizetype>(length)) {
                return;
            }
            const QByteArray payload = m_received.sliced(headerSize, length);
            m_received.remove(0, headerSize + static_cast<qsizetype>(length));
            m_frames.append({.opcode = opcode, .content = QJsonDocument::fromJson(payload).object()});
            if (m_answers) {
                send(1, opcode == 0 ? R"({"cmd":"DISPATCH","evt":"READY"})" : R"({"cmd":"SET_ACTIVITY","evt":null})");
            }
        }
    }

    QString m_address = QStringLiteral("asyncao-test-") + QUuid::createUuid().toString(QUuid::WithoutBraces);
    QLocalServer m_server;
    // Belongs to the server.
    QLocalSocket *m_client = nullptr;
    QByteArray m_received;
    QList<Frame> m_frames;
    int m_connections = 0;
    bool m_answers = true;
};

} // namespace ao::presence::stubs
