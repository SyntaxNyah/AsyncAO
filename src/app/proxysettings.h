// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"
#include "network/proxy.h"
#include "passwords/passwordstore.h"

#include <QObject>
#include <QString>

#include <functional>

namespace ao::app {

// The name of the proxy's password in the password store.
[[nodiscard]] QString proxyPasswordKey();

// Hands `use` the proxy for new connections: the settings with the proxy's password, which the password store may still
// be reading. A manual proxy with a user name waits for it; every other one is used at once. Nothing is called when
// `context` is gone before the password arrives.
void withProxySettings(config::Settings &settings, passwords::PasswordStore &passwords, QObject *context,
                       const std::function<void(const network::ProxySettings &)> &use);

} // namespace ao::app
