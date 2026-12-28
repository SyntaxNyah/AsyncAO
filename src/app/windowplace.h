// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"

#include <QObject>
#include <QTimer>
#include <QWindow>

namespace ao::app {

// Opens a window where it was last time, and remembers where it goes.
class WindowPlace : public QObject
{
    Q_OBJECT

public:
    // Before the window shows. It keeps its size when it has no place yet, or when no screen has that place any more.
    WindowPlace(QWindow &window, config::Settings &settings);
    Q_DISABLE_COPY_MOVE(WindowPlace)
    ~WindowPlace() override;

protected:
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    void restore();
    void save();

    QWindow &m_window;
    config::Settings &m_settings;
    // While it is dragged, it moves all the time. Being maximised also moves it before it says so.
    QTimer m_later{this};
};

} // namespace ao::app
