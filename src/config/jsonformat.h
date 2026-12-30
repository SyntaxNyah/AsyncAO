// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QSettings>

namespace ao::config {

// Lets QSettings keep its values in a JSON file. The setting "network/proxy/mode" is the value "mode" in the object
// "proxy" in the object "network".
[[nodiscard]] QSettings::Format jsonFormat();

} // namespace ao::config
