// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/themenotice.h"

#include "app/handlers.h"
#include "ui/flag.h"

#include <QDir>
#include <QtConcurrentRun>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// Over the screens and what lies over those.
constexpr int noticeLevel = 2;

QString locationOf(const ui::LoadError &error)
{
    const QString file = QDir::toNativeSeparators(error.file);
    return error.line > 0 ? u"%1, line %2"_s.arg(file).arg(error.line) : file;
}

} // namespace

ThemeNotice::ThemeNotice(Themes &themes, QQuickWindow &window) : m_themes(themes), m_window(window)
{
    connect(&m_themes, &Themes::problemChanged, this, &ThemeNotice::onThemeChanged);
}

void ThemeNotice::setMissingScreen(const QString &name)
{
    m_missingScreen = name;
    onThemeChanged();
}

void ThemeNotice::setAlone(bool isAlone)
{
    if (m_isAlone != isAlone) {
        m_isAlone = isAlone;
        show();
    }
}

void ThemeNotice::fitWindow()
{
    if (m_screen != nullptr) {
        m_screen->setSize(m_window.size());
    }
}

void ThemeNotice::onThemeChanged()
{
    m_isClosed = false;
    show();
}

ui::Model ThemeNotice::model() const
{
    ui::Model model;
    const auto add = [&model](const QString &name, const QString &value) { model.texts.insert(name, value); };
    const auto &theme = m_themes.theme();
    if (const auto &problem = m_themes.problem()) {
        add(u"notice.title"_s, u"There is a mistake in the theme"_s);
        add(u"notice.text"_s, problem->message);
        add(u"notice.file"_s, locationOf(*problem));
        add(u"notice.hint"_s,
            theme != nullptr
                ? u"Until it is fixed, you see the last theme that worked."_s
                : u"The theme shows as soon as it is fixed. With --theme default, AsyncAO starts without it."_s);
    } else if (!m_missingScreen.isEmpty()) {
        add(u"notice.title"_s, u"The theme has no such screen"_s);
        add(u"notice.text"_s, u"There is no <screen name=\"%1\"> in it."_s.arg(m_missingScreen));
    } else if (theme != nullptr && theme->userStyleError) {
        add(u"notice.title"_s, u"There is a mistake in your user.css"_s);
        add(u"notice.text"_s, theme->userStyleError->message);
        add(u"notice.file"_s, locationOf(*theme->userStyleError));
        add(u"notice.hint"_s, u"The theme is shown without it."_s);
    } else {
        return model;
    }
    add(u"notice.default"_s, ui::flag(!m_themes.isDefault()));
    add(u"notice.closes"_s, ui::flag(!m_isAlone));
    add(u"notice.place"_s, m_isAlone ? u"alone"_s : QString());
    return model;
}

void ThemeNotice::show()
{
    const ui::Model wanted = model();
    if (wanted.texts.isEmpty() || m_isClosed) {
        if (m_screen != nullptr) {
            m_screen->setVisible(false);
            m_screen->deleteLater();
            m_screen = nullptr;
        }
        return;
    }
    if (m_look == nullptr) {
        QtConcurrent::run([] {
            return ui::readTheme(u":/themes/notice"_s);
        }).then(this, [this](const ui::ReadTheme &read) {
            m_look = ui::finishTheme(read).value_or(nullptr);
            if (m_look != nullptr) {
                show();
            }
        });
        return;
    }
    if (m_screen == nullptr) {
        m_screen = new ui::Screen(m_look, u"notice"_s, wanted, m_window.contentItem());
        m_screen->setZ(noticeLevel);
        // Queued, because the notice goes with the click on it.
        auto *actions = new Handlers(*m_screen, m_screen, Qt::QueuedConnection);
        actions->onAction(u"theme.default"_s, [this](const QString &) { m_themes.useDefault(); });
        actions->onAction(u"notice.close"_s, [this](const QString &) {
            m_isClosed = true;
            show();
        });
    } else {
        m_screen->setModel(wanted);
    }
    fitWindow();
    m_window.show();
}

} // namespace ao::app

#include "moc_themenotice.cpp"
