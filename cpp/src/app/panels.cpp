#include "app/panels.h"

#include "app/action.h"
#include "app/areapanel.h"
#include "app/commandpanel.h"
#include "app/effectpanel.h"
#include "app/emotepanel.h"
#include "app/emotepreview.h"
#include "app/evidencepanel.h"
#include "app/grouppanel.h"
#include "app/judgepanel.h"
#include "app/logpanel.h"
#include "app/messagesoundpanel.h"
#include "app/musicpanel.h"
#include "app/oocpanel.h"
#include "app/pairpanel.h"
#include "app/playerpanel.h"
#include "app/positionpanel.h"
#include "app/scenepanel.h"
#include "app/serversettingspanel.h"
#include "app/shoutpanel.h"
#include "app/soundpanel.h"
#include "app/stylepanel.h"
#include "app/writingpanel.h"

#include <utility>

namespace ao::app {

Panels::Panels(ui::Screen &screen, Courtroom &courtroom, PanelPlaces &places, stage::Viewports *viewports,
               Pictures &pictures, QObject *page)
    : QObject(page), m_places(places), m_handlers(screen, this)
{
    auto *pairing = new PairPanel(screen, courtroom, this);
    auto *group = new GroupPanel(screen, courtroom, this);
    connect(pairing, &PairPanel::playerChosen, group, &GroupPanel::invite);
    m_panels = {
        new LogPanel(screen, courtroom, this),
        new OocPanel(screen, courtroom, this),
        new AreaPanel(screen, courtroom, this),
        new PlayerPanel(screen, courtroom, this),
        new EvidencePanel(screen, courtroom, this),
        new MusicPanel(screen, courtroom, this),
        pairing,
        group,
        new StylePanel(screen, courtroom, this),
        new SoundPanel(screen, courtroom, this),
        new JudgePanel(screen, courtroom, this),
        new CommandPanel(screen, courtroom, this),
        new ServerSettingsPanel(screen, courtroom, this),
        new ShoutPanel(screen, courtroom, this),
        new EffectPanel(screen, courtroom, this),
        new MessageSoundPanel(screen, courtroom, this),
        new PositionPanel(screen, courtroom, this),
        new WritingPanel(screen, courtroom, this),
        new EmotePanel(screen, courtroom, this),
        new EmotePreview(screen, courtroom, this),
        new ScenePanel(screen, courtroom, viewports, this),
    };
    for (const Panel *panel : std::as_const(m_panels)) {
        connect(panel, &Panel::changed, this, &Panels::changed);
    }
    m_places.handleActions(m_handlers);
    connect(&screen, &ui::Screen::actionRequested, this,
            [this](const QString &action) { m_places.showFor(parseAction(action).name); });
    connect(&m_places, &PanelPlaces::changed, this, &Panels::changed);
    // After the panels, so that they have followed it.
    connect(&courtroom, &Courtroom::changed, this, &Panels::changed);
    connect(&screen, &ui::Screen::assetWanted, this,
            [&screen, &pictures](const QString &name) { pictures.showOfCourtroom(screen, name); });
    connect(&screen, &ui::Screen::soundWanted, &courtroom, &Courtroom::playSound);
}

Panels::~Panels() = default;

void Panels::addTo(ui::Model &model) const
{
    m_places.addTo(model);
    for (const Panel *panel : m_panels) {
        panel->addTo(model);
    }
}

} // namespace ao::app

#include "moc_panels.cpp"
