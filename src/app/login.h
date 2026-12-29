// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"
#include "courtroom/serverfeatures.h"
#include "passwords/passwordstore.h"

#include <QObject>
#include <QString>

namespace ao::app {

// What the player types to log in on a server. Servers answer a moderator, and a login that fails. Those that also have
// accounts for players say in the out-of-character chat how it went.
class Login : public QObject
{
    Q_OBJECT

public:
    Login(Room &room, passwords::PasswordStore &passwords);
    Q_DISABLE_COPY_MOVE(Login)
    ~Login() override;

    [[nodiscard]] courtroom::LoginMethod method() const { return m_room.features().loginMethod(); }
    [[nodiscard]] bool needsUsername() const { return method() == courtroom::LoginMethod::Basic; }
    // The server says how to log in, AsyncAO knows how, and the player is no moderator yet.
    [[nodiscard]] bool isPossible() const;
    [[nodiscard]] bool isEncrypted() const;

    [[nodiscard]] bool isOpen() const { return m_isOpen; }
    void open();
    void close();

    [[nodiscard]] const QString &username() const { return m_username; }
    [[nodiscard]] const QString &password() const { return m_password; }
    [[nodiscard]] bool remembers() const { return m_remembers; }
    void setUsername(const QString &username);
    void setPassword(const QString &password);
    void setRemembers(bool remembers);
    // The system does not take passwords, so this one is only remembered until AsyncAO quits.
    [[nodiscard]] bool isForgottenAtTheEnd() const;

    [[nodiscard]] bool isReady() const;
    void send();
    // The server has refused what the player sent last.
    [[nodiscard]] bool wasRefused() const { return m_wasRefused; }

Q_SIGNALS:
    void changed();
    // The window is open again after it.
    void refused();

private:
    [[nodiscard]] QString key(const QString &field) const;
    [[nodiscard]] QString usernameKey() const;
    [[nodiscard]] QString passwordKey() const;
    void fillIn();
    void remember();
    void onRefused();

    Room &m_room;
    passwords::PasswordStore &m_passwords;
    QString m_username;
    QString m_password;
    bool m_remembers = false;
    bool m_isOpen = false;
    // The remembered login has not been read yet.
    bool m_isReading = false;
    bool m_isSent = false;
    bool m_wasRefused = false;
};

} // namespace ao::app
