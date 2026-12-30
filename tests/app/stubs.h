// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "passwords/passwordbackend.h"
#include "ui/theme.h"

#include <QFile>
#include <QHash>
#include <QList>
#include <QPointer>
#include <QTcpServer>
#include <QTcpSocket>
#include <QTemporaryDir>
#include <QUrl>

#include <functional>
#include <memory>

namespace ao::app::stubs {

// A password store that keeps every read until the test answers it.
class PasswordStub : public passwords::PasswordBackend
{
public:
    void read(const QString &key, Answer answer) override { m_reads.insert(key, std::move(answer)); }
    void write(const QString & /*key*/, const QString & /*password*/, Answer answer) override
    {
        answer(passwords::BackendStatus::Done, {});
    }
    void remove(const QString & /*key*/, Answer answer) override { answer(passwords::BackendStatus::Done, {}); }

    [[nodiscard]] bool isWaiting(const QString &key) const { return m_reads.contains(key); }
    // The password is what the read finds; no password is the key holding nothing.
    void answer(const QString &key, const QString &password)
    {
        const Answer answer = m_reads.take(key);
        answer(password.isEmpty() ? passwords::BackendStatus::NotFound : passwords::BackendStatus::Done, password);
    }

private:
    QHash<QString, Answer> m_reads;
};

// A theme whose screens have nothing on them, as a theme may.
inline ui::LoadedTheme emptyTheme(const QTemporaryDir &folder, const QString &screen)
{
    QFile file(folder.filePath(QStringLiteral("layout.html")));
    const QString page
        = QStringLiteral("<html><head></head><body><screen name=\"%1\"></screen></body></html>").arg(screen);
    if (!file.open(QIODevice::WriteOnly) || file.write(page.toUtf8()) < 0) {
        return std::unexpected(ui::LoadError{.file = file.fileName(), .line = 0, .message = file.errorString()});
    }
    file.close();
    return ui::loadTheme(folder.path());
}

// A web server on this computer. It also takes the place of a proxy, because it answers every request the same way.
class WebStub
{
public:
    struct Answer
    {
        QByteArray status = "200 OK";
        QByteArray body;
    };

    WebStub()
    {
        m_server.listen(QHostAddress::LocalHost);
        QObject::connect(&m_server, &QTcpServer::newConnection, &m_server, [this] {
            QTcpSocket *socket = m_server.nextPendingConnection();
            QObject::connect(socket, &QTcpSocket::readyRead, socket, [this, socket] { answer(socket); });
            QObject::connect(socket, &QTcpSocket::disconnected, socket, &QObject::deleteLater);
        });
    }

    [[nodiscard]] bool isListening() const { return m_server.isListening(); }
    [[nodiscard]] quint16 port() const { return m_server.serverPort(); }
    [[nodiscard]] QUrl url() const { return QUrl(QStringLiteral("http://127.0.0.1:%1/list").arg(port())); }
    [[nodiscard]] qsizetype requests() const { return m_asked.size(); }
    // The paths that were asked for, in this order.
    [[nodiscard]] QStringList asked() const { return m_asked; }
    // The next requests get these answers; the last one is repeated.
    void answerWith(const QList<Answer> &answers) { m_answers = answers; }
    // Always the same for this path.
    void serve(const QString &path, const QByteArray &file) { m_files.insert(path, {.body = file}); }

private:
    void answer(QTcpSocket *socket)
    {
        if (!socket->peek(socket->bytesAvailable()).contains("\r\n\r\n")) {
            return;
        }
        const QString path = QUrl::fromPercentEncoding(socket->readAll().split(' ').value(1));
        m_asked.append(path);
        const auto file = m_files.constFind(path);
        const Answer reply = file != m_files.cend() ? *file
            : m_answers.size() > 1                  ? m_answers.takeFirst()
                                                    : m_answers.value(0);
        socket->write("HTTP/1.1 " + reply.status + "\r\nContent-Type: application/json\r\nContent-Length: "
                      + QByteArray::number(reply.body.size()) + "\r\nConnection: close\r\n\r\n" + reply.body);
        socket->disconnectFromHost();
    }

    QTcpServer m_server;
    QList<Answer> m_answers;
    QHash<QString, Answer> m_files;
    QStringList m_asked;
};

} // namespace ao::app::stubs
