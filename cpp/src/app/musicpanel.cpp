#include "app/musicpanel.h"

namespace ao::app {

MusicPanel::MusicPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
}

MusicPanel::~MusicPanel() = default;

void MusicPanel::addTo(ui::Model & /*model*/) const { }

} // namespace ao::app

#include "moc_musicpanel.cpp"
