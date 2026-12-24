#include "app/volumes.h"

#include "audio/mixer.h"
#include "courtroom/serverstate.h"

namespace ao::app {
namespace {

void applyVolumes(const config::Settings &settings, audio::Player &player)
{
    constexpr double percent = 100;
    const double sounds = settings.soundVolume() / percent;
    player.setVolume(audio::Group::Blips, settings.blipVolume() / percent);
    player.setVolume(audio::Group::Shouts, sounds);
    player.setVolume(audio::Group::Effects, sounds);
    player.setVolume(audio::Group::Alerts, sounds);
    player.setMusicVolume(static_cast<std::size_t>(ao2::MusicChannel::music), settings.musicVolume() / percent);
    // As in AO2-Client, where ambience belongs to the sounds.
    player.setMusicVolume(static_cast<std::size_t>(ao2::MusicChannel::ambience), sounds);
}

} // namespace

void followVolumes(config::Settings &settings, audio::Player &player)
{
    applyVolumes(settings, player);
    QObject::connect(&settings, &config::Settings::valueChanged, &player,
                     [&settings, &player] { applyVolumes(settings, player); });
}

} // namespace ao::app
