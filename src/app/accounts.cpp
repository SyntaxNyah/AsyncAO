// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/accounts.h"

#include <QVariantMap>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QLatin1StringView nameKey{"name"};
constexpr QLatin1StringView urlKey{"url"};
constexpr QLatin1StringView automaticKey{"automatic"};

QUrl cleaned(const QUrl &url)
{
    return url.adjusted(QUrl::RemoveUserInfo | QUrl::RemoveQuery | QUrl::RemoveFragment | QUrl::StripTrailingSlash);
}

// Of each server on its own, so that no other one gets it.
QString usernameKey(const QUrl &url)
{
    return u"login/username/"_s + cleaned(url).toString();
}

QString passwordKey(const QUrl &url)
{
    return u"login/password/"_s + cleaned(url).toString();
}

} // namespace

QList<Accounts::Account> Accounts::all() const
{
    QList<Account> accounts;
    const QVariantList list = m_settings.accounts();
    for (const QVariant &item : list) {
        const QVariantMap map = item.toMap();
        const QUrl url = cleaned(QUrl(map.value(urlKey).toString()));
        if (!url.isEmpty() && !std::ranges::contains(accounts, url, &Account::url)) {
            accounts.append(
                {.name = map.value(nameKey).toString(), .url = url, .isAutomatic = map.value(automaticKey).toBool()});
        }
    }
    return accounts;
}

std::optional<Accounts::Account> Accounts::find(const QUrl &url) const
{
    const QList<Account> accounts = all();
    const auto found = std::ranges::find(accounts, cleaned(url), &Account::url);
    return found == accounts.end() ? std::nullopt : std::optional(*found);
}

void Accounts::remember(const Account &account, const Login &login)
{
    m_passwords.set(usernameKey(account.url), login.username);
    m_passwords.set(passwordKey(account.url), login.password);

    Account cleanedAccount = account;
    cleanedAccount.url = cleaned(account.url);
    QList<Account> accounts = all();
    const auto found = std::ranges::find(accounts, cleanedAccount.url, &Account::url);
    if (found == accounts.end()) {
        accounts.append(cleanedAccount);
    } else {
        *found = cleanedAccount;
    }
    write(accounts);
}

void Accounts::forget(const QUrl &url)
{
    m_passwords.set(usernameKey(url), {});
    m_passwords.set(passwordKey(url), {});
    QList<Account> accounts = all();
    accounts.removeIf([url = cleaned(url)](const Account &account) { return account.url == url; });
    write(accounts);
}

void Accounts::setAutomatic(const QUrl &url, bool isAutomatic)
{
    QList<Account> accounts = all();
    const auto found = std::ranges::find(accounts, cleaned(url), &Account::url);
    if (found != accounts.end()) {
        found->isAutomatic = isAutomatic;
        write(accounts);
    }
}

void Accounts::read(const QUrl &url)
{
    m_passwords.read(usernameKey(url));
    m_passwords.read(passwordKey(url));
}

std::optional<Accounts::Login> Accounts::login(const QUrl &url) const
{
    if (!m_passwords.isKnown(usernameKey(url)) || !m_passwords.isKnown(passwordKey(url))) {
        return std::nullopt;
    }
    return Login{.username = m_passwords.password(usernameKey(url)),
                 .password = m_passwords.password(passwordKey(url))};
}

bool Accounts::isForgottenAtTheEnd(const QUrl &url) const
{
    return m_passwords.storage(passwordKey(url)) == passwords::PasswordStore::Storage::SessionOnly;
}

void Accounts::write(const QList<Account> &accounts)
{
    QVariantList list;
    for (const Account &account : accounts) {
        list.append(QVariantMap{
            {nameKey, account.name}, {urlKey, account.url.toString()}, {automaticKey, account.isAutomatic}});
    }
    m_settings.accounts.set(list);
}

} // namespace ao::app
