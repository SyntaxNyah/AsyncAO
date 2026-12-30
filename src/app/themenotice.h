// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/themes.h"
#include "ui/screen.h"

#include <QObject>
#include <QQuickWindow>

#include <memory>

namespace ao::app {

// Says over the screens what is wrong with the theme in use. It has a look of its own, because the theme may have none.
class ThemeNotice : public QObject
{
    Q_OBJECT

public:
    ThemeNotice(Themes &themes, QQuickWindow &window);

    // A screen that the player has asked for and the theme does not have; empty for none.
    void setMissingScreen(const QString &name);
    // Whether there is a screen behind it.
    void setAlone(bool isAlone);
    void fitWindow();

private:
    void onThemeChanged();
    void show();
    [[nodiscard]] ui::Model model() const;

    Themes &m_themes;
    QQuickWindow &m_window;
    std::shared_ptr<const ui::Theme> m_look;
    // Null while there is nothing to say.
    ui::Screen *m_screen = nullptr;
    QString m_missingScreen;
    bool m_isAlone = true;
    // The player has seen it.
    bool m_isClosed = false;
};

} // namespace ao::app
