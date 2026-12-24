#pragma once

#include "audio/player.h"
#include "config/settings.h"

namespace ao::app {

// Gives the player the volumes of the settings, now and whenever they change. The settings outlive the player.
void followVolumes(config::Settings &settings, audio::Player &player);

} // namespace ao::app
