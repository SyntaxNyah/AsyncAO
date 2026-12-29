// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtroomparts.h"

#include "app/areapart.h"
#include "app/commandpart.h"
#include "app/effectpart.h"
#include "app/emotepart.h"
#include "app/emotepreview.h"
#include "app/evidencepart.h"
#include "app/grouppart.h"
#include "app/judgepart.h"
#include "app/loginpart.h"
#include "app/logpart.h"
#include "app/markpart.h"
#include "app/messagesoundpart.h"
#include "app/musicpart.h"
#include "app/oocpart.h"
#include "app/pairpart.h"
#include "app/playerpart.h"
#include "app/positionpart.h"
#include "app/scenepart.h"
#include "app/serversettingspart.h"
#include "app/shoutpart.h"
#include "app/soundpart.h"
#include "app/stylepart.h"
#include "app/writingpart.h"

#include <utility>

namespace ao::app {

CourtroomParts::CourtroomParts(ui::Screen &screen, Courtroom &courtroom, PanelPlaces &places,
                               stage::Viewports *viewports, Pictures &pictures, Hotkeys &hotkeys, QObject *page)
    : QObject(page), m_places(places), m_handlers(screen, this), m_buttons(screen, hotkeys, this)
{
    auto *pairing = new PairPart(screen, courtroom, this);
    auto *group = new GroupPart(screen, courtroom, this);
    connect(pairing, &PairPart::playerChosen, group, &GroupPart::invite);
    const auto *evidence = new EvidencePart(screen, courtroom, this);
    m_parts = {
        new LogPart(screen, courtroom, this),
        new OocPart(screen, courtroom, this),
        new AreaPart(screen, courtroom, this),
        new PlayerPart(screen, courtroom, this),
        new LoginPart(screen, courtroom, this),
        evidence,
        new MusicPart(screen, courtroom, this),
        pairing,
        group,
        new StylePart(screen, courtroom, this),
        new SoundPart(screen, courtroom, this),
        new JudgePart(screen, courtroom, this),
        new CommandPart(screen, courtroom, this),
        new ServerSettingsPart(screen, courtroom, this),
        new ShoutPart(screen, courtroom, this),
        new EffectPart(screen, courtroom, this),
        new MessageSoundPart(screen, courtroom, this),
        new PositionPart(screen, courtroom, this),
        new WritingPart(screen, courtroom, this),
        new MarkPart(screen, courtroom, this),
        new EmotePart(screen, courtroom, this),
        new EmotePreview(screen, courtroom, this),
        new ScenePart(screen, courtroom, viewports, this),
    };
    for (const CourtroomPart *part : std::as_const(m_parts)) {
        connect(part, &CourtroomPart::changed, this, &CourtroomParts::changed);
    }
    connect(&m_buttons, &HotkeyButtons::changed, this, &CourtroomParts::changed);
    m_places.handleActions(m_handlers);
    connect(&screen, &ui::Screen::actionRequested, this,
            [this](const ui::Request &request) { m_places.showFor(request.name()); });
    connect(&m_places, &PanelPlaces::changed, this, &CourtroomParts::changed);
    // After the parts, so that they have followed it.
    connect(&courtroom, &Courtroom::changed, this, &CourtroomParts::changed);
    connect(&screen, &ui::Screen::assetWanted, this, [&screen, &pictures, evidence](const QString &name) {
        pictures.showOfCourtroom(screen, name, evidence->addressOf(name));
    });
    connect(&screen, &ui::Screen::soundWanted, &courtroom, &Courtroom::playSound);
}

CourtroomParts::~CourtroomParts() = default;

void CourtroomParts::addTo(ui::Model &model) const
{
    m_places.addTo(model);
    m_buttons.addTo(model);
    for (const CourtroomPart *part : m_parts) {
        part->addTo(model);
    }
}

} // namespace ao::app

#include "moc_courtroomparts.cpp"
