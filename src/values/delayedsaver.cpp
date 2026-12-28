// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/delayedsaver.h"

#include <chrono>
#include <utility>

namespace ao::values {

using namespace std::chrono_literals;

namespace {

constexpr auto delay = 500ms;

} // namespace

DelayedSaver::DelayedSaver(std::function<Write()> prepare, QObject *parent)
    : QObject(parent), m_prepare(std::move(prepare))
{
    m_thread.setMaxThreadCount(1);
    m_timer.setSingleShot(true);
    m_timer.setInterval(delay);
    connect(&m_timer, &QTimer::timeout, this, &DelayedSaver::save);
}

// Only an empty function would throw, and there is always one.
// NOLINTNEXTLINE(bugprone-exception-escape)
DelayedSaver::~DelayedSaver()
{
    if (m_timer.isActive()) {
        save();
    }
    m_thread.waitForDone();
}

void DelayedSaver::save()
{
    m_timer.stop();
    if (const Write write = m_prepare()) {
        m_thread.start(write);
    }
}

} // namespace ao::values

#include "moc_delayedsaver.cpp"
