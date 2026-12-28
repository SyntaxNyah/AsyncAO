// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/theme.h"

#include <QObject>
#include <QPointer>
#include <QString>
#include <QUrl>

#include <memory>

class QQuickWindow;

namespace ao::ui {
class Screen;
}

namespace ao::app {

// Asks the player before a page opens in the browser that somebody else has linked, and shows where it leads. It has a
// look of its own, because the theme could show another address.
class LinkQuestion : public QObject
{
    Q_OBJECT

public:
    // The window is the parent of the question and deletes it.
    static void ask(QQuickWindow &window, const QUrl &page);
    ~LinkQuestion() override;
    Q_DISABLE_COPY_MOVE(LinkQuestion)

protected:
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    LinkQuestion(QQuickWindow &window, QUrl page);

    void show(const std::shared_ptr<const ui::Theme> &look);
    void close();

    QQuickWindow &m_window;
    QUrl m_page;
    QPointer<ui::Screen> m_screen;
};

} // namespace ao::app
