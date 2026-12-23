#include "app/updatepage.h"

#include "app/action.h"

namespace ao::app {

UpdatePage::UpdatePage(ui::Screen &screen, Updates &updates) : QObject(&screen), m_screen(screen), m_updates(updates)
{
    // An action can take away the screen that it comes from, so it is handled after that screen is done.
    connect(&m_screen, &ui::Screen::actionRequested, this, &UpdatePage::run, Qt::QueuedConnection);
    connect(&m_updates, &Updates::changed, this, &UpdatePage::show);
    show();
}

void UpdatePage::run(const QString &action)
{
    const Action parsed = parseAction(action);
    if (parsed.name == u"update.check") {
        m_updates.check();
    } else if (parsed.name == u"update.open") {
        m_updates.openWhatsNew();
    } else if (parsed.name == u"update.install") {
        m_updates.install();
    } else if (parsed.name == u"update.page") {
        m_updates.openPage();
    } else if (parsed.name == u"update.later") {
        m_updates.later();
    }
}

void UpdatePage::show()
{
    // Value by value, because the settings screen has values of its own.
    const ui::Model model = m_updates.model();
    for (const auto &[name, value] : model.texts.asKeyValueRange()) {
        m_screen.setValue(name, value);
    }
}

} // namespace ao::app

#include "moc_updatepage.cpp"
