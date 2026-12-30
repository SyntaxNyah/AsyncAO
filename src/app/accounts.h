// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"
#include "passwords/passwordstore.h"

#include <QList>
#include <QString>
#include <QUrl>

#include <optional>

namespace ao::app {

// The logins that the player lets AsyncAO remember, one for each server. The settings hold the servers; usernames and
// passwords are only in the password store.
class Accounts
{
public:
    struct Account
    {
        // As the server was called at the last login.
        QString name;
        QUrl url;
        // Whether AsyncAO logs in by itself when the player joins.
        bool isAutomatic = false;
    };
    struct Login
    {
        // Empty where the server only wants a password.
        QString username;
        QString password;
    };

    Accounts(config::Settings &settings, passwords::PasswordStore &passwords)
        : m_settings(settings), m_passwords(passwords)
    {
    }
    ~Accounts() = default;
    Q_DISABLE_COPY_MOVE(Accounts)

    // In the order in which they were added.
    [[nodiscard]] QList<Account> all() const;
    [[nodiscard]] std::optional<Account> find(const QUrl &url) const;

    // Replaces the login of the same server.
    void remember(const Account &account, const Login &login);
    void forget(const QUrl &url);
    void setAutomatic(const QUrl &url, bool isAutomatic);

    // Asks the password store, whose changed() says when login() has the answer.
    void read(const QUrl &url);
    // Nothing until then. The password is empty when none is stored.
    [[nodiscard]] std::optional<Login> login(const QUrl &url) const;
    // The system does not take passwords, so this one is only remembered until AsyncAO quits.
    [[nodiscard]] bool isForgottenAtTheEnd(const QUrl &url) const;

private:
    void write(const QList<Account> &accounts);

    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
};

} // namespace ao::app
