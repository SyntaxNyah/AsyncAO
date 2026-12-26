#include "app/menu.h"

#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;

Menu::Menu(Handlers &handlers, const QString &of, QObject *parent) : QObject(parent), m_of(of)
{
    handlers.onAction(of + u".list"_s, [this](const QString &) { setOpen(!m_isOpen); });
}

Menu::~Menu() = default;

void Menu::setOpen(bool isOpen)
{
    if (isOpen != m_isOpen) {
        m_isOpen = isOpen;
        Q_EMIT changed();
    }
}

void Menu::addTo(ui::Model &model) const
{
    model.texts.insert(m_of + u".open"_s, ui::flag(m_isOpen));
}

} // namespace ao::app

#include "moc_menu.cpp"
