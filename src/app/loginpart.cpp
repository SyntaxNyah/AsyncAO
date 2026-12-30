// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/loginpart.h"

#include "app/login.h"
#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

LoginPart::LoginPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    Login *login = &m_courtroom.login();
    connect(login, &Login::changed, this, &LoginPart::changed);
    // A password that is typed again must not end up in the chat.
    connect(login, &Login::refused, this, [this] { m_screen.focus(u"login-password"_s); });
    m_handlers.onAction(u"login"_s, [this, login](const QString &) {
        login->open();
        m_screen.focus(login->needsUsername() && login->username().isEmpty() ? u"login-username"_s
                                                                             : u"login-password"_s);
    });
    m_handlers.onAction(u"login.cancel"_s, [this, login](const QString &) {
        login->close();
        goOnWriting();
    });
    m_handlers.onAction(u"login.send"_s, [this, login](const QString &) {
        login->send();
        if (!login->isOpen()) {
            goOnWriting();
        }
    });
    m_handlers.onValue(u"login.username"_s, [login](const QString &username) { login->setUsername(username); });
    m_handlers.onValue(u"login.password"_s, [login](const QString &password) { login->setPassword(password); });
    m_handlers.onValue(u"login.remember"_s, [login](const QString &value) { login->setRemembers(ui::isTrue(value)); });
    m_handlers.onValue(u"login.automatic"_s, [login](const QString &value) { login->setAutomatic(ui::isTrue(value)); });
}

void LoginPart::addTo(ui::Model &model) const
{
    const Login &login = m_courtroom.login();
    model.texts.insert({{u"login.can"_s, flag(login.isPossible())},
                        {u"login.unsupported"_s, flag(login.method() == courtroom::LoginMethod::Unsupported)},
                        {u"login.open"_s, flag(login.isOpen())},
                        {u"login.named"_s, flag(login.needsUsername())},
                        {u"login.remember"_s, flag(login.remembers())},
                        {u"login.automatic"_s, flag(login.isAutomatic())},
                        {u"login.forgotten"_s, flag(login.isForgottenAtTheEnd())},
                        {u"login.unencrypted"_s, flag(!login.isEncrypted())},
                        {u"login.refused"_s, flag(login.wasRefused())},
                        {u"login.unready"_s, flag(!login.isReady())}});
    model.fields.insert(u"login.username"_s, login.username());
    model.fields.insert(u"login.password"_s, login.password());
}

} // namespace ao::app

#include "moc_loginpart.cpp"
