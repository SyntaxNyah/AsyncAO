// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/themespage.h"

#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

ThemesPage::ThemesPage(ui::Screen &screen, config::Settings &settings, Themes &themes)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_themes(themes)
{
    m_handlers.onAction(u"theme.copy"_s, [this](const QString &) { m_themes.copy(); });
    m_handlers.onAction(u"theme.folder"_s, [this](const QString &) { m_themes.showFolder(); });
    m_handlers.onValue(u"theme.locked"_s,
                       [this](const QString &isLocked) { m_themes.setLayoutLocked(ui::isTrue(isLocked)); });
    connect(&m_themes, &Themes::choicesChanged, this, &ThemesPage::show);
    connect(&m_settings, &config::Settings::valueChanged, this, &ThemesPage::show);
    show();
    m_themes.look();
}

void ThemesPage::show()
{
    const QString chosen = m_settings.themeName();
    const QString subtheme = m_settings.themeSubtheme();
    // The settings have values of their own there.
    ui::Model model = m_screen.model();
    QList<ui::Model::Entry> themes;
    QList<ui::Model::Entry> subthemes;
    ui::ThemeInfo info;
    for (const Themes::Choice &choice : m_themes.choices()) {
        themes.append({{u"id"_s, choice.id}, {u"title"_s, choice.info.title}, {u"problem"_s, choice.problem}});
        if (choice.id == chosen) {
            info = choice.info;
        }
    }
    for (const ui::Subtheme &each : std::as_const(info.subthemes)) {
        subthemes.append({{u"id"_s, each.name}, {u"title"_s, each.title}});
    }
    if (!subtheme.isEmpty() && info.subtheme(subtheme) == nullptr) {
        subthemes.append({{u"id"_s, subtheme}, {u"title"_s, u"%1 (not in this theme)"_s.arg(subtheme)}});
    }
    model.texts.insert(u"theme.author"_s, info.author);
    model.texts.insert(u"theme.version"_s, info.version);
    model.texts.insert(u"theme.license"_s, info.license);
    model.texts.insert(u"theme.description"_s, info.description);
    model.texts.insert(u"theme.locked"_s, ui::flag(m_themes.isLayoutLocked()));
    model.texts.insert(u"theme.font"_s, m_screen.fontFamily());
    model.texts.insert(u"theme.subthemes.any"_s, ui::flag(!subthemes.isEmpty()));
    model.lists.insert(u"themes"_s, themes);
    model.lists.insert(u"theme.subthemes"_s, subthemes);
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_themespage.cpp"
