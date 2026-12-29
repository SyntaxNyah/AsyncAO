// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/accounts.h"
#include "app/handlers.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>
#include <QUrl>

#include <optional>

namespace ao::app {

// The part of the settings with the logins and passwords that AsyncAO remembers.
class AccountsPage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    AccountsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords);

private:
    [[nodiscard]] std::optional<Accounts::Account> at(int number) const;
    void change(const QUrl &url);
    void fillIn();
    void save();
    void close();
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    passwords::PasswordStore &m_passwords;
    Accounts m_accounts;
    // The server whose login is being changed; empty for none.
    QUrl m_changed;
    // Its login has not been read yet.
    bool m_isReading = false;
    // As typed.
    Accounts::Login m_login;
};

} // namespace ao::app
