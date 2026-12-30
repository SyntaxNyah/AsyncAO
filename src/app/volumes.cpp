// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/volumes.h"

#include "audio/mixer.h"
#include "courtroom/serverstate.h"

#include <QGuiApplication>

#include <algorithm>

namespace ao::app {

Volumes::Volumes(const config::Settings &settings, audio::AudioPlayer &player) : m_settings(settings), m_player(player)
{
    connect(&settings, &config::Settings::valueChanged, this, &Volumes::apply);
    apply();
}

Volumes::~Volumes() = default;

void Volumes::setSilent(bool isSilent)
{
    m_isSilent = isSilent;
    apply();
}

void Volumes::setInBackground(bool isInBackground)
{
    m_isInBackground = isInBackground;
    apply();
}

void Volumes::connectApplicationState()
{
    const auto onStateChanged = [this](Qt::ApplicationState state) { setInBackground(state != Qt::ApplicationActive); };
    connect(qGuiApp, &QGuiApplication::applicationStateChanged, this, onStateChanged);
    onStateChanged(QGuiApplication::applicationState());
}

void Volumes::setRecorded()
{
    m_isRecorded = true;
    apply();
}

void Volumes::apply()
{
    if (const QString device = m_settings.audioDevice(); device != m_device) {
        m_device = device;
        m_player.setDevice(device.toUtf8());
    }
    constexpr double full = 100;
    double master = m_isSilent ? 0 : m_settings.masterVolume() / full;
    double heard = m_isInBackground ? master * m_settings.backgroundVolume() / full : master;
    if (m_isRecorded) {
        const int loudest = std::max({m_settings.musicVolume(), m_settings.soundVolume(), m_settings.blipVolume(), 1});
        master = heard = full / loudest;
    }
    const auto part = [heard](int percent) { return heard * percent / full; };
    const double sounds = part(m_settings.soundVolume());
    m_player.setVolume(audio::Group::Blips, part(m_settings.blipVolume()));
    // Under those of whoever has the stage.
    constexpr double quieter = 0.5;
    m_player.setVolume(audio::Group::CommentBlips, part(m_settings.blipVolume()) * quieter);
    m_player.setVolume(audio::Group::Shouts, sounds);
    m_player.setVolume(audio::Group::Effects, sounds);
    m_player.setVolume(audio::Group::Alerts, master * m_settings.soundVolume() / full);
    m_player.setMusicVolume(static_cast<std::size_t>(ao2::MusicChannel::music), part(m_settings.musicVolume()));
    // As in AO2-Client, where ambience belongs to the sounds.
    m_player.setMusicVolume(static_cast<std::size_t>(ao2::MusicChannel::ambience), sounds);
}

} // namespace ao::app

#include "moc_volumes.cpp"
