// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QObject>
#include <QTimer>

#include <algorithm>
#include <chrono>
#include <optional>

namespace ao::timing {

using Clock = std::chrono::steady_clock;

class Alarm;

// The time that something moves by. Whoever uses it lives on its thread, and not longer than it.
class TimeSource
{
public:
    TimeSource() = default;
    virtual ~TimeSource() = default;
    Q_DISABLE_COPY_MOVE(TimeSource)

    // The one that everything uses unless it is told otherwise.
    [[nodiscard]] static TimeSource &ofComputer();

    [[nodiscard]] virtual Clock::time_point now() const = 0;

private:
    friend class Alarm;
    virtual void set(Alarm &alarm, std::chrono::milliseconds wait) = 0;
    virtual void unset(Alarm &alarm) = 0;
};

// Rings once, after a time.
class Alarm : public QObject
{
    Q_OBJECT

public:
    explicit Alarm(TimeSource &time, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Alarm)
    ~Alarm() override;

    // From now on; what was set before does not count any more.
    void start(std::chrono::milliseconds wait);
    void stop();
    [[nodiscard]] bool isActive() const { return m_isActive; }

Q_SIGNALS:
    void rang();

private:
    friend class ComputerTime;
    friend class SteppedTime;
    void ring();

    TimeSource &m_time;
    bool m_isActive = false;
    // Runs on the time of the computer.
    QTimer m_timer{this};
};

// Finds the first of several moments that are still to come.
class NextMoment
{
public:
    using Time = std::chrono::duration<double, std::milli>;

    explicit NextMoment(Time now) : m_now(now) { }

    // Ignores a time that has already passed.
    void add(Time time)
    {
        if (time > m_now) {
            m_next = std::min(m_next.value_or(time), time);
        }
    }
    // Stops the alarm when nothing is to come. Never early, or whoever waits would wake twice.
    void set(Alarm &alarm) const;

private:
    Time m_now;
    std::optional<Time> m_next;
};

// Stands still until it is moved, so that things can be made to happen faster or slower than they would, and always in
// the same way.
class SteppedTime final : public TimeSource
{
public:
    [[nodiscard]] Clock::time_point now() const override { return m_now; }
    // Every alarm on the way rings at its own time.
    void moveTo(Clock::time_point time);

private:
    struct Waiting
    {
        Alarm *alarm = nullptr;
        Clock::time_point due;
    };

    void set(Alarm &alarm, std::chrono::milliseconds wait) override;
    void unset(Alarm &alarm) override;

    Clock::time_point m_now;
    // In the order in which they were set.
    QList<Waiting> m_waiting;
};

} // namespace ao::timing
