// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/login.h"

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::LoginMethod;

Login::Login(Room &room, config::Settings &settings, passwords::PasswordStore &passwords)
    : m_room(room), m_accounts(settings, passwords)
{
    connect(&m_room, &Room::changed, this, &Login::changed);
    connect(&m_room, &Room::playersChanged, this, &Login::changed);
    connect(&m_room, &Room::loginRefused, this, &Login::onRefused);
    // Another connection knows nothing of the login.
    connect(&m_room, &Room::awayChanged, this, [this] {
        m_isSent = false;
        close();
        logInByItself();
    });
    connect(&passwords, &passwords::PasswordStore::changed, this, &Login::onRead);
    logInByItself();
}

Login::~Login() = default;

bool Login::isPossible() const
{
    const LoginMethod asked = method();
    return (asked == LoginMethod::Password || asked == LoginMethod::Basic) && !m_room.isModerator();
}

bool Login::isEncrypted() const
{
    return m_room.server().url.scheme() == u"wss"_s;
}

void Login::open()
{
    if (m_isOpen || !isPossible()) {
        return;
    }
    m_isOpen = true;
    m_wasRefused = false;
    m_reading = Reading::ForTheWindow;
    m_accounts.read(m_room.server().url);
    onRead();
    Q_EMIT changed();
}

void Login::close()
{
    m_isOpen = false;
    m_reading = Reading::Nothing;
    m_password.clear();
    Q_EMIT changed();
}

void Login::setUsername(const QString &username)
{
    m_username = username;
    Q_EMIT changed();
}

void Login::setPassword(const QString &password)
{
    m_password = password;
    Q_EMIT changed();
}

void Login::setRemembers(bool remembers)
{
    m_remembers = remembers;
    Q_EMIT changed();
}

void Login::setAutomatic(bool isAutomatic)
{
    m_isAutomatic = isAutomatic;
    Q_EMIT changed();
}

bool Login::isForgottenAtTheEnd() const
{
    return m_accounts.isForgottenAtTheEnd(m_room.server().url);
}

bool Login::isReady() const
{
    return isPossible() && !m_room.isAway() && !m_password.isEmpty() && (!needsUsername() || !m_username.isEmpty());
}

void Login::send()
{
    if (!m_isOpen || !isReady()) {
        return;
    }
    remember();
    m_hasGivenUp = false;
    logIn(m_username, m_password);
    close();
}

void Login::logIn(const QString &username, const QString &password)
{
    m_isSent = true;
    m_room.logIn(needsUsername() ? QStringList{username, password} : QStringList{password});
}

void Login::logInByItself()
{
    const auto account = m_accounts.find(m_room.server().url);
    if (!account || !account->isAutomatic || m_hasGivenUp || m_room.isAway() || !isPossible()) {
        return;
    }
    m_reading = Reading::ToLogIn;
    m_accounts.read(account->url);
    onRead();
}

void Login::onRead()
{
    if (m_reading == Reading::Nothing) {
        return;
    }
    const auto login = m_accounts.login(m_room.server().url);
    if (!login) {
        return;
    }
    if (std::exchange(m_reading, Reading::Nothing) == Reading::ToLogIn) {
        sendRemembered(*login);
        return;
    }
    const auto account = m_accounts.find(m_room.server().url);
    m_remembers = account.has_value();
    m_isAutomatic = account && account->isAutomatic;
    // The player may have begun to type.
    if (m_password.isEmpty() && (m_username.isEmpty() || m_username == login->username)) {
        m_username = login->username;
        m_password = login->password;
    }
    Q_EMIT changed();
}

void Login::sendRemembered(const Accounts::Login &login)
{
    // Another player on the connection can have logged in meanwhile.
    if (!isPossible()) {
        return;
    }
    if (login.password.isEmpty() || (needsUsername() && login.username.isEmpty())) {
        // The system has lost it, or the server asks for something else now.
        open();
        return;
    }
    m_username = login.username;
    m_remembers = true;
    m_isAutomatic = true;
    logIn(login.username, login.password);
}

void Login::remember()
{
    const ServerInfo &server = m_room.server();
    if (m_remembers) {
        m_accounts.remember({.name = server.name, .url = server.url, .isAutomatic = m_isAutomatic},
                            {.username = needsUsername() ? m_username : QString(), .password = m_password});
    } else if (m_accounts.find(server.url)) {
        m_accounts.forget(server.url);
    }
}

void Login::onRefused()
{
    // It can also be the answer to another player of the connection, or to a command.
    if (!std::exchange(m_isSent, false)) {
        return;
    }
    m_wasRefused = true;
    m_hasGivenUp = true;
    m_isOpen = true;
    Q_EMIT changed();
    Q_EMIT refused();
}

} // namespace ao::app

#include "moc_login.cpp"
