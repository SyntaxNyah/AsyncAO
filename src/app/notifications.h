// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"

#include <QDeadlineTimer>
#include <QObject>
#include <QString>

#include <functional>

namespace ao::app {

// Tells the player on the desktop that they are wanted, while they do something else and as far as the settings allow.
class Notifications : public QObject
{
    Q_OBJECT

public:
    using Show = std::function<void(const QString &title, const QString &text)>;

    Notifications(const config::Settings &settings, Show show);
    Q_DISABLE_COPY_MOVE(Notifications)
    ~Notifications() override;

    void notify(const QString &title, const QString &text);

private:
    const config::Settings &m_settings;
    Show m_show;
    // Nobody can fill the desktop: until then nothing more shows.
    QDeadlineTimer m_pause;
};

} // namespace ao::app
