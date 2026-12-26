#pragma once

#include "app/clockpanel.h"
#include "app/courtroom.h"
#include "app/effectpanel.h"
#include "app/emotepreview.h"
#include "app/handlers.h"
#include "app/messagesoundpanel.h"
#include "app/panelplaces.h"
#include "app/panels.h"
#include "app/pictures.h"
#include "app/positionpanel.h"
#include "app/shoutpanel.h"
#include "app/stageview.h"
#include "app/writingpanel.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

#include <memory>

namespace ao::app {

// The screen of a courtroom: the stage with its chatbox, the emotes and the line to write in.
class CourtroomPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom, std::shared_ptr<PanelPlaces> places,
                  Pictures &pictures);
    Q_DISABLE_COPY_MOVE(CourtroomPage)
    ~CourtroomPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void handleInput();
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    Panels m_panels;
    ShoutPanel m_shouts;
    EffectPanel m_effects;
    MessageSoundPanel m_sounds;
    PositionPanel m_position;
    WritingPanel m_writing;
    ClockPanel m_clocks;
    EmotePreview m_emotePreview;
    StageView m_stageView;
};

} // namespace ao::app
