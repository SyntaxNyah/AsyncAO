// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QNetworkRequest>
#include <QUrl>

#include <chrono>

namespace ao::network {

// A request that says which program asks, in the words of AO2-Client.
[[nodiscard]] QNetworkRequest requestFor(const QUrl &address);

// For a file: follows redirects, but not to an unsafe address, and gives up when nothing comes for this long.
[[nodiscard]] QNetworkRequest fileRequest(const QUrl &address, std::chrono::milliseconds quiet);

} // namespace ao::network
