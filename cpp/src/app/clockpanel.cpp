#include "app/clockpanel.h"

#include "ui/condition.h"

#include <QTime>

#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;
using ui::flag;

namespace {

QString textOf(milliseconds time)
{
    const QTime rest = QTime::fromMSecsSinceStartOfDay(static_cast<int>((time % std::chrono::days(1)).count()));
    return rest.toString(u"hh:mm:ss.zzz"_s);
}

} // namespace

ClockPanel::ClockPanel(ui::Screen &screen, const Room &room, QObject *page) : QObject(page), m_room(room)
{
    // About as often as AO2-Client.
    constexpr milliseconds step{16};
    m_nextTime.setInterval(step);
    connect(&m_nextTime, &QTimer::timeout, this, &ClockPanel::showTimes);
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        screen.embed(u"clock-%1"_s.arg(i), m_texts.at(i));
    }
    connect(&m_room, &Room::clocksChanged, this, [this] {
        showTimes();
        Q_EMIT changed();
    });
    showTimes();
}

ClockPanel::~ClockPanel() = default;

void ClockPanel::showTimes()
{
    const auto now = courtroom::ServerClock::Clock::now();
    bool isRunning = false;
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        const courtroom::ServerClock &clock = m_room.clocks().at(i);
        const milliseconds left = clock.remaining(now);
        const QString text = clock.isVisible ? textOf(left) : QString();
        m_texts.at(i).show({.isVisible = true,
                            .showname = {},
                            .before = {},
                            .text = {.text = text, .styles = {{.length = text.size(), .style = {}}}},
                            .shown = text.size()});
        isRunning = isRunning || (clock.isVisible && clock.end && left > milliseconds(0));
    }
    if (isRunning != m_nextTime.isActive()) {
        isRunning ? m_nextTime.start() : m_nextTime.stop();
    }
}

void ClockPanel::addTo(ui::Model &model) const
{
    for (std::size_t i = 0; i < m_texts.size(); ++i) {
        const courtroom::ServerClock &clock = m_room.clocks().at(i);
        model.texts.insert(u"clock.%1"_s.arg(i), flag(clock.isVisible));
        model.texts.insert(u"clock.%1.running"_s.arg(i), flag(clock.end.has_value()));
        model.texts.insert(u"clocks.any"_s, flag(clock.isVisible || !model.texts.value(u"clocks.any"_s).isEmpty()));
    }
}

} // namespace ao::app

#include "moc_clockpanel.cpp"
