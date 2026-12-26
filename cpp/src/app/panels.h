#pragma once

#include "app/areapanel.h"
#include "app/commandpanel.h"
#include "app/courtroom.h"
#include "app/evidencepanel.h"
#include "app/grouppanel.h"
#include "app/judgepanel.h"
#include "app/logpanel.h"
#include "app/musicpanel.h"
#include "app/oocpanel.h"
#include "app/pairpanel.h"
#include "app/playerpanel.h"
#include "app/serversettingspanel.h"
#include "app/soundpanel.h"
#include "app/stylepanel.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// Every panel a theme can put on a screen of the courtroom, be it beside the stage or in a window of its own.
class Panels : public QObject
{
    Q_OBJECT

public:
    Panels(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(Panels)
    ~Panels() override;

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    LogPanel m_log;
    OocPanel m_ooc;
    AreaPanel m_areas;
    PlayerPanel m_players;
    EvidencePanel m_evidence;
    MusicPanel m_music;
    PairPanel m_pairing;
    GroupPanel m_group;
    StylePanel m_style;
    SoundPanel m_sound;
    JudgePanel m_judge;
    CommandPanel m_commands;
    ServerSettingsPanel m_serverSettings;
};

} // namespace ao::app
