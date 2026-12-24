#include "app/hotkeypage.h"

#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;

HotkeyPage::HotkeyPage(ui::Screen &screen, Hotkeys &hotkeys) : QObject(&screen), m_screen(screen), m_hotkeys(hotkeys)
{
    m_handlers.onAction(u"hotkey.change"_s, [this](const QString &name) { m_hotkeys.change(name); });
    m_handlers.onAction(u"hotkey.clear"_s, [this](const QString &name) { m_hotkeys.clear(name); });
    m_handlers.onAction(u"hotkey.reset"_s, [this](const QString &) { m_hotkeys.reset(); });
    connect(&m_hotkeys, &Hotkeys::changed, this, &HotkeyPage::show);
    show();
}

HotkeyPage::~HotkeyPage()
{
    // Nobody sees any more that a key is asked for.
    if (!m_hotkeys.changing().isEmpty()) {
        m_hotkeys.change({});
    }
}

void HotkeyPage::show()
{
    ui::Model model = m_screen.model();
    for (const Hotkeys::Hotkey &hotkey : Hotkeys::all) {
        const QString name = u"hotkey."_s + hotkey.name;
        model.texts.insert(name, m_hotkeys.keyOf(hotkey.name));
        model.texts.insert(name + u".waiting"_s, ui::flag(m_hotkeys.changing() == hotkey.name));
    }
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_hotkeypage.cpp"
