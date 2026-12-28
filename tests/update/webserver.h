// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QHash>
#include <QList>
#include <QTcpServer>
#include <QTcpSocket>
#include <QUrl>

namespace ao::update::stubs {

// A web server on this computer with an answer for each path.
class WebServer
{
public:
    struct Answer
    {
        QByteArray status = "200 OK";
        QByteArray body;
        QByteArray header;
        // Without it the body ends when the connection does.
        bool announcesLength = true;
        // What it says the length is; negative for that of the body.
        qint64 announced = -1;
        // Sends this much and then keeps quiet, with the connection open; negative for all of it.
        qsizetype stallAfter = -1;
        // Ends the connection after this much, once; negative for never.
        qsizetype breakAfter = -1;
        // So many requests fail before this.
        int failures = 0;
        // Can go on in the middle of the file.
        bool hasRanges = false;
    };

    WebServer()
    {
        m_server.listen(QHostAddress::LocalHost);
        QObject::connect(&m_server, &QTcpServer::newConnection, &m_server, [this] {
            QTcpSocket *socket = m_server.nextPendingConnection();
            QObject::connect(socket, &QTcpSocket::readyRead, socket, [this, socket] { answer(socket); });
            QObject::connect(socket, &QTcpSocket::disconnected, socket, &QObject::deleteLater);
        });
    }

    [[nodiscard]] QUrl url(const QString &path) const
    {
        return QUrl(QStringLiteral("http://127.0.0.1:%1%2").arg(m_server.serverPort()).arg(path));
    }
    void on(const QByteArray &path, const Answer &answer) { m_answers.insert(path, answer); }
    [[nodiscard]] const QList<QByteArray> &requests() const { return m_requests; }

private:
    void answer(QTcpSocket *socket)
    {
        const QByteArray request = socket->peek(socket->bytesAvailable());
        if (!request.contains("\r\n\r\n")) {
            return;
        }
        socket->readAll();
        const QByteArray path = request.split(' ').value(1);
        m_requests.append(path);
        Answer reply = m_answers.value(path, {.status = "404 Not Found", .body = "no", .header = {}});
        if (const auto known = m_answers.find(path); known != m_answers.end()) {
            if (reply.failures > 0) {
                --known->failures;
                reply = {.status = "502 Bad Gateway", .body = {}, .header = {}};
            } else {
                known->breakAfter = -1;
            }
        }
        constexpr QByteArrayView rangeStart = "Range: bytes=";
        if (const qsizetype range = request.indexOf(rangeStart, 0); range >= 0 && reply.hasRanges) {
            const qsizetype number = range + rangeStart.size();
            reply.status = "206 Partial Content";
            reply.body.remove(0, request.sliced(number, request.indexOf('-', number) - number).toLongLong());
        }
        QByteArray head = "HTTP/1.1 " + reply.status + "\r\nConnection: close\r\n" + reply.header;
        if (reply.announcesLength) {
            const qint64 length = reply.announced < 0 ? reply.body.size() : reply.announced;
            head += "Content-Length: " + QByteArray::number(length) + "\r\n";
        }
        socket->write(head + "\r\n");
        if (reply.stallAfter >= 0) {
            socket->write(reply.body.first(reply.stallAfter));
            return;
        }
        socket->write(reply.breakAfter >= 0 ? reply.body.first(reply.breakAfter) : reply.body);
        socket->disconnectFromHost();
    }

    QTcpServer m_server;
    QHash<QByteArray, Answer> m_answers;
    QList<QByteArray> m_requests;
};

} // namespace ao::update::stubs
