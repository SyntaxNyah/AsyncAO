// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/login.h"

#include <QUrl>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::LoginMethod;

Login::Login(Room &room, passwords::PasswordStore &passwords) : m_room(room), m_passwords(passwords)
{
    connect(&m_room, &Room::changed, this, &Login::changed);
    connect(&m_room, &Room::playersChanged, this, &Login::changed);
    connect(&m_room, &Room::loginRefused, this, &Login::onRefused);
    // Another connection knows nothing of the login.
    connect(&m_room, &Room::awayChanged, this, [this] {
        m_isSent = false;
        close();
    });
    connect(&m_passwords, &passwords::PasswordStore::changed, this, &Login::fillIn);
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
    m_isReading = true;
    m_passwords.read(usernameKey());
    m_passwords.read(passwordKey());
    fillIn();
    Q_EMIT changed();
}

void Login::close()
{
    m_isOpen = false;
    m_isReading = false;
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

bool Login::isForgottenAtTheEnd() const
{
    return m_passwords.storage(passwordKey()) == passwords::PasswordStore::Storage::SessionOnly;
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
    m_isSent = true;
    m_room.logIn(needsUsername() ? QStringList{m_username, m_password} : QStringList{m_password});
    close();
}

// Of each server on its own, so that no other one gets it.
QString Login::key(const QString &field) const
{
    const QString address = m_room.server().url.toString(QUrl::RemoveUserInfo | QUrl::RemoveQuery | QUrl::RemoveFragment
                                                         | QUrl::StripTrailingSlash);
    return u"login/%1/%2"_s.arg(field, address);
}

QString Login::usernameKey() const
{
    return key(u"username"_s);
}

QString Login::passwordKey() const
{
    return key(u"password"_s);
}

void Login::fillIn()
{
    if (!m_isReading || !m_passwords.isKnown(usernameKey()) || !m_passwords.isKnown(passwordKey())) {
        return;
    }
    m_isReading = false;
    const QString password = m_passwords.password(passwordKey());
    m_remembers = !password.isEmpty();
    // The player may have begun to type.
    if (m_password.isEmpty() && (m_username.isEmpty() || m_username == m_passwords.password(usernameKey()))) {
        m_username = m_passwords.password(usernameKey());
        m_password = password;
    }
    Q_EMIT changed();
}

void Login::remember()
{
    if (m_remembers) {
        m_passwords.set(usernameKey(), needsUsername() ? m_username : QString());
        m_passwords.set(passwordKey(), m_password);
    } else if (!m_passwords.password(passwordKey()).isEmpty()) {
        m_passwords.set(usernameKey(), {});
        m_passwords.set(passwordKey(), {});
    }
}

void Login::onRefused()
{
    // It can also be the answer to another player of the connection, or to a command.
    if (!std::exchange(m_isSent, false)) {
        return;
    }
    m_wasRefused = true;
    m_isOpen = true;
    Q_EMIT changed();
    Q_EMIT refused();
}

} // namespace ao::app

#include "moc_login.cpp"
