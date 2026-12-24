#include "app/shoutpanel.h"

namespace ao::app {

ShoutPanel::ShoutPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
}

ShoutPanel::~ShoutPanel() = default;

void ShoutPanel::addTo(ui::Model & /*model*/) const { }

} // namespace ao::app

#include "moc_shoutpanel.cpp"
