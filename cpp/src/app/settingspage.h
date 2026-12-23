#pragma once

#include "config/settings.h"
#include "ui/screen.h"

namespace ao::app {

// Every setting under its key, with dots instead of slashes, as in bind="network.proxy.mode".
[[nodiscard]] ui::Model settingsModel(const config::Settings &settings);

// Keeps an open page and the settings the same, in both directions.
void connectToSettings(ui::Screen &screen, config::Settings &settings);

} // namespace ao::app
