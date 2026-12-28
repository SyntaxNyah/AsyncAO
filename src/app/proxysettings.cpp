// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/proxysettings.h"

#include <memory>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

network::ProxySettings proxySettingsNow(const config::Settings &settings, const passwords::PasswordStore &passwords)
{
    return {.mode = settings.proxyMode(),
            .address = settings.proxyAddress(),
            .bypass = settings.proxyBypass(),
            .login = {.user = settings.proxyUser(), .password = passwords.password(proxyPasswordKey())}};
}

} // namespace

QString proxyPasswordKey()
{
    return u"network/proxy/password"_s;
}

void withProxySettings(config::Settings &settings, passwords::PasswordStore &passwords, QObject *context,
                       const std::function<void(const network::ProxySettings &)> &use)
{
    passwords.read(proxyPasswordKey());
    const bool needsPassword = settings.proxyMode() == network::ProxyMode::Manual && !settings.proxyUser().isEmpty();
    if (!needsPassword || passwords.isKnown(proxyPasswordKey())) {
        use(proxySettingsNow(settings, passwords));
        return;
    }
    const auto connection = std::make_shared<QMetaObject::Connection>();
    *connection = QObject::connect(&passwords, &passwords::PasswordStore::changed, context,
                                   [&settings, &passwords, use, connection] {
                                       if (passwords.isKnown(proxyPasswordKey())) {
                                           QObject::disconnect(*connection);
                                           use(proxySettingsNow(settings, passwords));
                                       }
                                   });
}

} // namespace ao::app
