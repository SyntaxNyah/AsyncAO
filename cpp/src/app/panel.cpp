#include "app/panel.h"

namespace ao::app {

Panel::Panel(ui::Screen &screen, Courtroom &courtroom, QObject *parent)
    : QObject(parent), m_screen(screen), m_courtroom(courtroom)
{
}

Panel::~Panel() = default;

} // namespace ao::app

#include "moc_panel.cpp"
