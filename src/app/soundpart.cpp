// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/soundpart.h"

#include <array>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

struct Volume
{
    QLatin1StringView name;
    config::Settings::Setting<int> config::Settings::*setting = nullptr;
};

constexpr std::array volumes{
    Volume{.name = "audio.master"_L1, .setting = &config::Settings::masterVolume},
    Volume{.name = "audio.music"_L1, .setting = &config::Settings::musicVolume},
    Volume{.name = "audio.sounds"_L1, .setting = &config::Settings::soundVolume},
    Volume{.name = "audio.blips"_L1, .setting = &config::Settings::blipVolume},
    Volume{.name = "audio.background"_L1, .setting = &config::Settings::backgroundVolume},
};

} // namespace

SoundPart::SoundPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    for (const Volume &volume : volumes) {
        m_handlers.onValue(volume.name, [this, setting = volume.setting](const QString &percent) {
            (m_courtroom.settings().*setting).set(percent.toInt());
        });
        connect(&m_courtroom.settings(), &config::Settings::valueChanged, this,
                [this, setting = volume.setting](const QString &key) {
                    if (key == (m_courtroom.settings().*setting).key()) {
                        Q_EMIT changed();
                    }
                });
    }
}

void SoundPart::addTo(ui::Model &model) const
{
    for (const Volume &volume : volumes) {
        model.texts.insert(volume.name, QString::number((m_courtroom.settings().*volume.setting)()));
    }
}

} // namespace ao::app

#include "moc_soundpart.cpp"
