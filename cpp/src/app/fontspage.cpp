#include "app/fontspage.h"

namespace ao::app {

using namespace Qt::StringLiterals;

FontsPage::FontsPage(ui::Screen &screen, Fonts &fonts, config::Settings &settings)
    : QObject(&screen), m_screen(screen), m_fonts(fonts), m_settings(settings)
{
    connect(&m_fonts, &Fonts::changed, this, &FontsPage::show);
    show();
}

void FontsPage::show()
{
    const QStringList own = m_fonts.own();
    const QStringList ofSystem = m_fonts.ofSystem();
    QList<ui::Model::Entry> entries;
    for (const QString &family : own) {
        entries.append({{u"id"_s, family}, {u"title"_s, family}, {u"own"_s, u"true"_s}});
    }
    for (const QString &family : ofSystem) {
        entries.append({{u"id"_s, family}, {u"title"_s, family}});
    }
    // Otherwise the control would show nothing.
    QStringList missing{m_settings.interfaceFont(), m_settings.messageFont(), m_settings.nameFont(),
                        m_settings.logFont()};
    missing.removeDuplicates();
    missing.removeIf(
        [&](const QString &family) { return family.isEmpty() || own.contains(family) || ofSystem.contains(family); });
    for (const QString &family : std::as_const(missing)) {
        entries.append({{u"id"_s, family}, {u"title"_s, u"%1 (not found)"_s.arg(family)}});
    }
    // The settings have values of their own there.
    ui::Model model = m_screen.model();
    model.lists.insert(u"fonts"_s, entries);
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_fontspage.cpp"
