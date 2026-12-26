#include "app/panels.h"

namespace ao::app {

Panels::Panels(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_log(screen, courtroom, this), m_ooc(screen, courtroom, this), m_areas(screen, courtroom, this),
      m_players(screen, courtroom, this), m_evidence(screen, courtroom, this), m_music(screen, courtroom, this),
      m_pairing(screen, courtroom, this), m_group(screen, courtroom, this), m_style(screen, courtroom, this),
      m_sound(screen, courtroom.settings(), this), m_judge(screen, courtroom, this),
      m_commands(screen, courtroom, this), m_serverSettings(screen, courtroom, this)
{
    connect(&m_log, &LogPanel::changed, this, &Panels::changed);
    connect(&m_ooc, &OocPanel::changed, this, &Panels::changed);
    connect(&m_areas, &AreaPanel::changed, this, &Panels::changed);
    connect(&m_players, &PlayerPanel::changed, this, &Panels::changed);
    connect(&m_evidence, &EvidencePanel::changed, this, &Panels::changed);
    connect(&m_music, &MusicPanel::changed, this, &Panels::changed);
    connect(&m_pairing, &PairPanel::changed, this, &Panels::changed);
    connect(&m_pairing, &PairPanel::playerChosen, &m_group, &GroupPanel::invite);
    connect(&m_group, &GroupPanel::changed, this, &Panels::changed);
    connect(&m_sound, &SoundPanel::changed, this, &Panels::changed);
    connect(&m_commands, &CommandPanel::changed, this, &Panels::changed);
    connect(&m_serverSettings, &ServerSettingsPanel::changed, this, &Panels::changed);
}

Panels::~Panels() = default;

void Panels::addTo(ui::Model &model) const
{
    m_log.addTo(model);
    m_ooc.addTo(model);
    m_areas.addTo(model);
    m_players.addTo(model);
    m_evidence.addTo(model);
    m_music.addTo(model);
    m_pairing.addTo(model);
    m_group.addTo(model);
    m_style.addTo(model);
    m_sound.addTo(model);
    m_judge.addTo(model);
    m_commands.addTo(model);
    m_serverSettings.addTo(model);
}

} // namespace ao::app

#include "moc_panels.cpp"
