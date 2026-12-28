// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/scenepart.h"

#include "app/stagevalues.h"
#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;

ScenePart::ScenePart(ui::Screen &screen, Courtroom &courtroom, stage::Viewports *viewports, QObject *page)
    : CourtroomPart(screen, courtroom, page), m_clocks(screen, this), m_view(screen, courtroom.stage(), viewports, this)
{
    m_handlers.onAction(u"notice.close"_s, [this](const QString &) { m_courtroom.closeNotice(); });
    m_clocks.setClocks(m_courtroom.room().clocks());
    connect(&m_clocks, &ClockTexts::changed, this, &ScenePart::changed);
    connect(&m_courtroom.room(), &Room::clocksChanged, this,
            [this] { m_clocks.setClocks(m_courtroom.room().clocks()); });
    connect(&m_courtroom, &Courtroom::noticesChanged, this, &ScenePart::changed);
    connect(&m_courtroom.stage(), &stage::Stage::began, this, &ScenePart::changed);
    connect(&m_courtroom.stage(), &stage::Stage::effectsChanged, this, &ScenePart::changed);
    connect(&m_courtroom.stage().comments(), &stage::Comments::changed, this, &ScenePart::changed);
}

void ScenePart::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    model.texts.insert({{u"server"_s, room.server().name},
                        {u"character"_s, m_courtroom.character()},
                        {u"playing"_s, ui::flag(room.character().has_value())}});
    model.texts.insert(stageValues(m_courtroom.stage()));
    model.texts.insert(evidenceValues(m_courtroom.shownEvidence(), room.assets()));
    if (!m_courtroom.notices().isEmpty()) {
        model.texts.insert(u"notice"_s, m_courtroom.notices().constFirst());
    }
    m_clocks.addTo(model);
}

} // namespace ao::app

#include "moc_scenepart.cpp"
