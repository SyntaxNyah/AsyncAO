// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/audioplayer.h"
#include "config/settings.h"

#include <QObject>

namespace ao::app {

// Gives the player the volumes of the settings, now and whenever they change. Both outlive it.
class Volumes : public QObject
{
    Q_OBJECT

public:
    Volumes(const config::Settings &settings, audio::AudioPlayer &player);
    Q_DISABLE_COPY_MOVE(Volumes)
    ~Volumes() override;

    // Everything goes on, but is not heard.
    void setSilent(bool isSilent);
    // The player does something else. Alerts stay as loud as they are, as in AO2-Client.
    void setInBackground(bool isInBackground);
    // From now on it is in the background whenever the program is.
    void connectApplicationState();
    // It goes into a file. How loud the computer is does not matter for that: music, sounds and blips stay as they are
    // to each other, and the loudest of them is as loud as it can be.
    void setRecorded();

private:
    void apply();

    const config::Settings &m_settings;
    audio::AudioPlayer &m_player;
    bool m_isSilent = false;
    bool m_isInBackground = false;
    bool m_isRecorded = false;
    QString m_device;
};

} // namespace ao::app
