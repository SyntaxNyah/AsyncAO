// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtroompage.h"

#include "ui/flag.h"

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

CourtroomPage::CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom,
                             std::shared_ptr<PanelPlaces> places, Pictures &pictures, Hotkeys &hotkeys)
    : QObject(&screen), m_screen(screen), m_courtroom(std::move(courtroom)), m_places(std::move(places)),
      m_parts(screen, *m_courtroom, *m_places, &m_courtroom->viewports(), pictures, hotkeys, this)
{
    m_places->setPanels(screen.theme().info.panels);
    m_courtroom->sprites().setMissingPicture(screen.theme().missingPicture);
    connect(&m_parts, &CourtroomParts::changed, this, &CourtroomPage::show);
    show();
    m_screen.focus(u"say"_s);
}

CourtroomPage::~CourtroomPage() = default;

ui::Model CourtroomPage::model() const
{
    const QString panel = m_places->open();
    ui::Model model;
    model.texts = {{u"panel"_s, panel}, {u"panel.%1"_s.arg(panel), ui::flag(true)}};
    m_parts.addTo(model);
    return model;
}

void CourtroomPage::show()
{
    m_screen.setModel(model());
}

} // namespace ao::app

#include "moc_courtroompage.cpp"
