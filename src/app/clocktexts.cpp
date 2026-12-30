// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/clocktexts.h"

#include "ui/flag.h"

#include <QTime>

#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;
using ui::flag;

namespace {

// About as often as AO2-Client.
constexpr milliseconds step{16};

QString textOf(milliseconds time)
{
    const QTime rest = QTime::fromMSecsSinceStartOfDay(static_cast<int>((time % std::chrono::days(1)).count()));
    return rest.toString(u"hh:mm:ss.zzz"_s);
}

} // namespace

ClockTexts::ClockTexts(ui::Screen &screen, QObject *page, timing::TimeSource &time) : QObject(page), m_time(time)
{
    connect(&m_nextTime, &timing::Alarm::rang, this, &ClockTexts::showTimes);
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        screen.embed(u"clock-%1"_s.arg(i), m_texts.at(i));
    }
}

ClockTexts::~ClockTexts() = default;

void ClockTexts::setClocks(const courtroom::ServerClocks &clocks)
{
    m_clocks = clocks;
    showTimes();
    Q_EMIT changed();
}

void ClockTexts::showTimes()
{
    const auto now = m_time.now();
    bool isRunning = false;
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        const courtroom::ServerClock &clock = m_clocks.at(i);
        const milliseconds left = clock.remaining(now);
        const QString text = clock.isVisible ? textOf(left) : QString();
        m_texts.at(i).show({.isVisible = true,
                            .showname = {},
                            .before = {},
                            .text = {.text = text, .styles = {{.length = text.size(), .style = {}}}},
                            .shown = text.size()});
        isRunning = isRunning || (clock.isVisible && clock.end && left > milliseconds(0));
    }
    if (isRunning) {
        m_nextTime.start(step);
    } else {
        m_nextTime.stop();
    }
}

void ClockTexts::addTo(ui::Model &model) const
{
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        const courtroom::ServerClock &clock = m_clocks.at(i);
        model.texts.insert(u"clock.%1"_s.arg(i), flag(clock.isVisible));
        model.texts.insert(u"clock.%1.running"_s.arg(i), flag(clock.end.has_value()));
        model.texts.insert(u"clocks.any"_s, flag(clock.isVisible || !model.texts.value(u"clocks.any"_s).isEmpty()));
    }
}

} // namespace ao::app

#include "moc_clocktexts.cpp"
