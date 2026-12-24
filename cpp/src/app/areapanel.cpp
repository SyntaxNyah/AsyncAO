#include "app/areapanel.h"

namespace ao::app {

AreaPanel::AreaPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
}

AreaPanel::~AreaPanel() = default;

void AreaPanel::addTo(ui::Model & /*model*/) const { }

} // namespace ao::app

#include "moc_areapanel.cpp"
