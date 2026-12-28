// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/note.h"

#include <chrono>

namespace ao::app {

Note::Note(QObject *parent) : QObject(parent)
{
    constexpr std::chrono::seconds shownFor{5};
    m_timer.setSingleShot(true);
    m_timer.setInterval(shownFor);
    connect(&m_timer, &QTimer::timeout, this, [this] {
        m_text.clear();
        Q_EMIT ended();
    });
}

void Note::say(const QString &text)
{
    m_text = text;
    m_timer.start();
}

void Note::clear()
{
    m_text.clear();
    m_timer.stop();
}

} // namespace ao::app

#include "moc_note.cpp"
