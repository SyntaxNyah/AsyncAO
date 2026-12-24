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

private:
    void apply();

    const config::Settings &m_settings;
    audio::Player &m_player;
    bool m_isSilent = false;
    QString m_device;
};

} // namespace ao::app
