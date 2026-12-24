#include "app/soundpanel.h"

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

SoundPanel::SoundPanel(ui::Screen &screen, config::Settings &settings, QObject *page)
    : QObject(page), m_settings(settings), m_handlers(screen, this)
{
    for (const Volume &volume : volumes) {
        m_handlers.onValue(volume.name, [this, setting = volume.setting](const QString &percent) {
            (m_settings.*setting).set(percent.toInt());
        });
        connect(&m_settings, &config::Settings::valueChanged, this,
                [this, setting = volume.setting](const QString &key) {
                    if (key == (m_settings.*setting).key()) {
                        Q_EMIT changed();
                    }
                });
    }
}

SoundPanel::~SoundPanel() = default;

void SoundPanel::addTo(ui::Model &model) const
{
    for (const Volume &volume : volumes) {
        model.texts.insert(volume.name, QString::number((m_settings.*volume.setting)()));
    }
}

} // namespace ao::app

#include "moc_soundpanel.cpp"
