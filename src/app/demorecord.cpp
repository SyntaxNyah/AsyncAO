// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/demorecord.h"

#include "demo/demofile.h"

#include <chrono>
#include <utility>

namespace ao::app {

DemoRecord::DemoRecord(ChatLogs &logs, const Room &room, const config::Settings &settings, ChatLogFile file)
    : m_logs(logs), m_room(room), m_settings(settings), m_file(std::move(file))
{
    connect(&room, &Room::packetReceived, this, &DemoRecord::record);
}

void DemoRecord::record(const ao2::PacketToClient &packet)
{
    if (!m_settings.savesDemos()) {
        return;
    }
    const std::optional<QString> text = demo::recordOf(packet);
    if (!text) {
        return;
    }
    if (m_sinceLast.isValid()) {
        const std::chrono::milliseconds pause(m_sinceLast.restart());
        m_logs.append(m_file, demo::recordOf(pause), ChatLogs::Kind::Demo);
    } else {
        m_sinceLast.start();
        begin();
    }
    m_logs.append(m_file, *text, ChatLogs::Kind::Demo);
}

void DemoRecord::write(const ao2::PacketToClient &packet)
{
    if (const std::optional<QString> text = demo::recordOf(packet)) {
        m_logs.append(m_file, *text, ChatLogs::Kind::Demo);
    }
}

void DemoRecord::begin()
{
    // AO2-Client wants this one first.
    ao2::SC characters;
    for (const QString &name : m_room.characters()) {
        characters.char_data.append({.name = name, .desc = {}, .evidence = {}});
    }
    write(characters);
    write(ao2::ASS{.asset_url = m_room.assets().base().toString(), .extras = {}});
    const courtroom::AreaBackground &background = m_room.background();
    write(ao2::BN{.background = background.name, .position = background.position, .extras = {}});
    if (!m_room.evidence().isEmpty()) {
        write(ao2::LE{.evidence = m_room.evidence(), .extras = {}});
    }
    for (const ao2::PenaltyBar bar : {ao2::PenaltyBar::defense, ao2::PenaltyBar::prosecution}) {
        if (const auto health = m_room.health(bar)) {
            write(ao2::HPToClient{.bar = bar, .value = *health, .extras = {}});
        }
    }
    for (const ao2::MusicChannel channel : {ao2::MusicChannel::music, ao2::MusicChannel::ambience}) {
        if (const auto song = m_room.song(channel); song && !song->track.isEmpty()) {
            write(ao2::MCToClient{.name = song->track,
                                  .char_id = song->characterId,
                                  .showname = song->showname,
                                  .looping = song->loops,
                                  .channel = channel,
                                  .effects = song->effects,
                                  .extras = {}});
        }
    }
    int number = 0;
    for (const courtroom::ServerClock &clock : m_room.clocks()) {
        if (clock.isVisible) {
            const auto left = clock.remaining(courtroom::ServerClock::Clock::now());
            write(ao2::TI{.timer_id = number, .command = ao2::TimerCommand::show, .time = 0, .extras = {}});
            write(ao2::TI{.timer_id = number,
                          .command = clock.end ? ao2::TimerCommand::start : ao2::TimerCommand::pause,
                          .time = static_cast<int>(left.count()),
                          .extras = {}});
        }
        ++number;
    }
}

} // namespace ao::app

#include "moc_demorecord.cpp"
