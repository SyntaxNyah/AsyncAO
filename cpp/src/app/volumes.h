#pragma once

#include "audio/player.h"
#include "config/settings.h"

#include <QObject>

namespace ao::app {

// Gives the player the volumes of the settings, now and whenever they change. Both outlive it.
class Volumes : public QObject
{
    Q_OBJECT

public:
    Volumes(const config::Settings &settings, audio::Player &player);
    Q_DISABLE_COPY_MOVE(Volumes)
    ~Volumes() override;

    // Everything goes on, but is not heard.
    void setSilent(bool isSilent);
    // The player does something else. Alerts stay as loud as they are, as in AO2-Client.
    void setInBackground(bool isInBackground);

private:
    void apply();

    const config::Settings &m_settings;
    audio::Player &m_player;
    bool m_isSilent = false;
    bool m_isInBackground = false;
    QString m_device;
};

} // namespace ao::app
