#include "app/pairpanel.h"

namespace ao::app {

PairPanel::PairPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
}

PairPanel::~PairPanel() = default;

void PairPanel::addTo(ui::Model & /*model*/) const { }

} // namespace ao::app

#include "moc_pairpanel.cpp"
