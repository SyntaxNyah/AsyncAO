// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/accountspage.h"

#include "app/proxysettings.h"
#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// The names that the FL packet has for them, after "auth_".
constexpr QLatin1StringView passwordMethod{"password"};
constexpr QLatin1StringView basicMethod{"basic"};

} // namespace

AccountsPage::AccountsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords)
    : QObject(&screen), m_screen(screen), m_passwords(passwords), m_accounts(settings, passwords)
{
    m_handlers.onValues(u"accounts.automatic."_s, [this](const QString &number, const QString &value) {
        if (const auto account = at(number.toInt())) {
            m_accounts.setAutomatic(account->url, ui::isTrue(value));
        }
    });
    m_handlers.onNumber(u"accounts.change"_s, {{u"accounts"_s}}, [this](int number) {
        if (const auto account = at(number)) {
            change(account->url);
        }
    });
    m_handlers.onNumber(u"accounts.forget"_s, {{u"accounts"_s}}, [this](int number) {
        if (const auto account = at(number)) {
            if (account->url == m_changed) {
                close();
            }
            m_accounts.forget(account->url);
        }
    });
    m_handlers.onValue(u"accounts.method"_s, [this](const QString &method) {
        m_hasUsername = method == basicMethod;
        show();
    });
    m_handlers.onValue(u"accounts.username"_s, [this](const QString &username) {
        m_login.username = username;
        show();
    });
    m_handlers.onValue(u"accounts.password"_s, [this](const QString &password) {
        m_login.password = password;
        show();
    });
    m_handlers.onAction(u"accounts.save"_s, [this](const QString &) { save(); });
    m_handlers.onAction(u"accounts.cancel"_s, [this](const QString &) { close(); });
    m_handlers.onAction(u"accounts.proxy.forget"_s,
                        [this](const QString &) { m_passwords.set(proxyPasswordKey(), {}); });
    connect(&settings, &config::Settings::valueChanged, this,
            [this, key = settings.accounts.key()](const QString &changed) {
                if (changed == key) {
                    show();
                }
            });
    connect(&m_passwords, &passwords::PasswordStore::changed, this, [this] {
        fillIn();
        show();
    });
    m_passwords.read(proxyPasswordKey());
    show();
}

std::optional<Accounts::Account> AccountsPage::at(int number) const
{
    const QList<Accounts::Account> accounts = m_accounts.all();
    return number >= 0 && number < accounts.size() ? std::optional(accounts.at(number)) : std::nullopt;
}

void AccountsPage::change(const QUrl &url)
{
    m_changed = url;
    m_login = {};
    m_hasUsername = false;
    m_isReading = true;
    m_accounts.read(url);
    fillIn();
    show();
}

void AccountsPage::fillIn()
{
    if (!m_isReading) {
        return;
    }
    if (const auto login = m_accounts.login(m_changed)) {
        m_isReading = false;
        m_login = *login;
        m_hasUsername = !login->username.isEmpty();
    }
}

bool AccountsPage::isReady() const
{
    return !m_isReading && !m_login.password.isEmpty() && (!m_hasUsername || !m_login.username.isEmpty());
}

void AccountsPage::save()
{
    const auto account = m_accounts.find(m_changed);
    if (!account || !isReady()) {
        return;
    }
    const Accounts::Login login{.username = m_hasUsername ? m_login.username : QString(), .password = m_login.password};
    close();
    m_accounts.remember(*account, login);
}

void AccountsPage::close()
{
    m_changed.clear();
    m_login = {};
    m_isReading = false;
    show();
}

void AccountsPage::show()
{
    // The screen has other pages with values of their own.
    ui::Model model = m_screen.model();
    QList<ui::Model::Entry> entries;
    const QList<Accounts::Account> accounts = m_accounts.all();
    for (const Accounts::Account &account : accounts) {
        const QString id = QString::number(entries.size());
        entries.append({{u"id"_s, id},
                        {u"name"_s, account.name},
                        {u"address"_s, account.url.toString()},
                        {u"automatic"_s, flag(account.isAutomatic)},
                        {u"unencrypted"_s, flag(account.url.scheme() != u"wss"_s)},
                        {u"forgotten"_s, flag(m_accounts.isForgottenAtTheEnd(account.url))},
                        {u"changing"_s, flag(account.url == m_changed)}});
        model.texts.insert(u"accounts.automatic."_s + id, flag(account.isAutomatic));
    }
    model.lists.insert(u"accounts"_s, entries);
    model.texts.insert(u"accounts.none"_s, flag(entries.isEmpty()));
    model.texts.insert(u"accounts.unready"_s, flag(!isReady()));
    model.texts.insert(u"accounts.method"_s, m_hasUsername ? basicMethod : passwordMethod);
    model.texts.insert(u"accounts.proxy"_s, flag(!m_passwords.password(proxyPasswordKey()).isEmpty()));
    model.fields.insert(u"accounts.username"_s, m_login.username);
    model.fields.insert(u"accounts.password"_s, m_login.password);
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_accountspage.cpp"
