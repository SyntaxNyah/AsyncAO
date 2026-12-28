// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/notifications.h"

#include <QGuiApplication>

#include <chrono>
#include <utility>

namespace ao::app {

Notifications::Notifications(const config::Settings &settings, Show show)
    : m_settings(settings), m_show(std::move(show))
{
}

Notifications::~Notifications() = default;

void Notifications::notify(const QString &title, const QString &text)
{
    constexpr std::chrono::seconds pause{4};
    constexpr qsizetype longestText = 200;
    if (!m_settings.showsNotifications() || !m_pause.hasExpired()
        || QGuiApplication::applicationState() == Qt::ApplicationActive) {
        return;
    }
    m_pause.setRemainingTime(pause);
    m_show(title, text.simplified().left(longestText));
}

} // namespace ao::app

#include "moc_notifications.cpp"
