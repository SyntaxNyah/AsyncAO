// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/updatepage.h"

namespace ao::app {

using namespace Qt::StringLiterals;

UpdatePage::UpdatePage(ui::Screen &screen, Updates &updates) : QObject(&screen), m_screen(screen), m_updates(updates)
{
    m_handlers.onAction(u"update.check"_s, [this](const QString &) { m_updates.check(); });
    m_handlers.onAction(u"update.open"_s, [this](const QString &) { m_updates.openWhatsNew(); });
    m_handlers.onAction(u"update.install"_s, [this](const QString &) { m_updates.install(); });
    m_handlers.onAction(u"update.page"_s, [this](const QString &) { m_updates.openPage(); });
    m_handlers.onAction(u"update.later"_s, [this](const QString &) { m_updates.later(); });
    connect(&m_updates, &Updates::changed, this, &UpdatePage::show);
    show();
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
