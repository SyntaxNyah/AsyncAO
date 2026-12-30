// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "timing/timesource.h"

#include <algorithm>

namespace ao::timing {

class ComputerTime final : public TimeSource
{
public:
    [[nodiscard]] Clock::time_point now() const override { return Clock::now(); }

private:
    void set(Alarm &alarm, std::chrono::milliseconds wait) override { alarm.m_timer.start(wait); }
    void unset(Alarm &alarm) override { alarm.m_timer.stop(); }
};

TimeSource &TimeSource::ofComputer()
{
    static ComputerTime time;
    return time;
}

Alarm::Alarm(TimeSource &time, QObject *parent) : QObject(parent), m_time(time)
{
    m_timer.setSingleShot(true);
    m_timer.setTimerType(Qt::PreciseTimer);
    connect(&m_timer, &QTimer::timeout, this, &Alarm::ring);
}

Alarm::~Alarm()
{
    stop();
}

void Alarm::start(std::chrono::milliseconds wait)
{
    stop();
    m_isActive = true;
    m_time.set(*this, wait);
}

void Alarm::stop()
{
    if (m_isActive) {
        m_isActive = false;
        m_time.unset(*this);
    }
}

void Alarm::ring()
{
    m_isActive = false;
    Q_EMIT rang();
}

void NextMoment::set(Alarm &alarm) const
{
    if (m_next) {
        alarm.start(std::chrono::ceil<std::chrono::milliseconds>(*m_next - m_now));
    } else {
        alarm.stop();
    }
}

void SteppedTime::set(Alarm &alarm, std::chrono::milliseconds wait)
{
    m_waiting.append({.alarm = &alarm, .due = m_now + wait});
}

void SteppedTime::unset(Alarm &alarm)
{
    m_waiting.removeIf([&alarm](const Waiting &waiting) { return waiting.alarm == &alarm; });
}

void SteppedTime::moveTo(Clock::time_point time)
{
    while (true) {
        const auto next = std::ranges::min_element(m_waiting, {}, &Waiting::due);
        if (next == m_waiting.end() || next->due > time) {
            break;
        }
        const Waiting waiting = *next;
        m_waiting.erase(next);
        m_now = std::max(m_now, waiting.due);
        waiting.alarm->ring();
    }
    m_now = std::max(m_now, time);
}

} // namespace ao::timing

#include "moc_timesource.cpp"
