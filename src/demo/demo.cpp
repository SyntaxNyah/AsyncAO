// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "demo/demo.h"

#include "courtroom/messagetext.h"

#include <algorithm>

namespace ao::demo {

std::chrono::milliseconds lengthOf(const courtroom::ChatMessage &message)
{
    // For a shout or an animation before the text.
    constexpr std::chrono::seconds beforeText{3};
    return courtroom::readMessageText(message.text, message.textColor, {}).length + beforeText;
}

void advance(Moment &moment, const Demo &demo)
{
    using Clock = courtroom::ServerClock::Clock;
    const qsizetype number = moment.next++;
    const Event &event = demo.events.at(number);
    if (const auto *message = std::get_if<Message>(&event.what)) {
        // A comment leaves the stage to the one who speaks there.
        if (!isComment(**message)) {
            moment.message = number;
        }
    } else if (const auto *background = std::get_if<courtroom::AreaBackground>(&event.what)) {
        moment.background = *background;
        if (background->position) {
            // The stage starts over.
            moment.message.reset();
        }
    } else if (const auto *song = std::get_if<courtroom::Song>(&event.what)) {
        if (const auto channel = static_cast<std::size_t>(song->channel); channel < moment.songs.size()) {
            moment.songs.at(channel) = number;
        }
    } else if (const auto *health = std::get_if<Health>(&event.what)) {
        moment.health.at(static_cast<std::size_t>(health->bar))
            = std::clamp(health->value, 0, courtroom::highestHealth);
    } else if (const auto *evidence = std::get_if<Evidence>(&event.what)) {
        moment.evidence = *evidence;
    } else if (const auto *testimony = std::get_if<Testimony>(&event.what)) {
        moment.recordsTestimony = testimony->isRecorded;
    } else if (const auto *clock = std::get_if<ao2::TI>(&event.what)) {
        if (clock->timer_id >= 0 && static_cast<std::size_t>(clock->timer_id) < moment.clocks.size()) {
            moment.clocks.at(static_cast<std::size_t>(clock->timer_id))
                .applyPacket(*clock, Clock::time_point(event.time));
        }
    }
}

Moment momentAt(const Demo &demo, std::chrono::milliseconds time)
{
    const auto next = std::ranges::upper_bound(demo.events, time, {}, &Event::time);
    return momentAfter(demo, next - demo.events.begin() - 1);
}

Moment momentAfter(const Demo &demo, qsizetype event)
{
    Moment moment;
    while (moment.next <= event && moment.next < demo.events.size()) {
        advance(moment, demo);
    }
    return moment;
}

} // namespace ao::demo
