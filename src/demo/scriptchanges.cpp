// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "demo/scriptchanges.h"

#include "courtroom/serverstate.h"
#include "values/webaddress.h"

#include <algorithm>
#include <ao2/codec.h>
#include <utility>

namespace ao::demo {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;

namespace {

constexpr QLatin1StringView messageHeader{"MS"};
constexpr QLatin1StringView oocHeader{"CT"};
constexpr QLatin1StringView songHeader{"MC"};
constexpr QLatin1StringView charactersHeader{"SC"};
constexpr QLatin1StringView testimony{"testimony"};

// The packet that the record is about. A message has the one with its style before it.
QString packetOf(const Record &record)
{
    return record.packets.value(record.packets.size() - 1);
}

// Much faster than reading the packet.
QString headerOf(const Record &record)
{
    return packetOf(record).section(u'#', 0, 0);
}

bool isTime(const ao2::TI &clock)
{
    return clock.command == ao2::TimerCommand::start || clock.command == ao2::TimerCommand::pause;
}

// What the packet is the last word on until the next one of the same kind; nothing when it says something by itself.
QString stateOf(const ao2::PacketToClient &packet)
{
    if (std::holds_alternative<ao2::BN>(packet)) {
        return u"background"_s;
    }
    if (std::holds_alternative<ao2::LE>(packet)) {
        return u"evidence"_s;
    }
    if (const auto *health = std::get_if<ao2::HPToClient>(&packet)) {
        return u"health %1"_s.arg(static_cast<int>(health->bar));
    }
    if (const auto *song = std::get_if<ao2::MCToClient>(&packet)) {
        return u"song %1"_s.arg(static_cast<int>(song->channel));
    }
    if (const auto *clock = std::get_if<ao2::TI>(&packet)) {
        return u"clock %1 %2"_s.arg(clock->timer_id).arg(isTime(*clock) ? u"time"_s : u"shown"_s);
    }
    return {};
}

bool isStop(const ao2::MCToClient &song)
{
    return song.name.trimmed().startsWith(QLatin1StringView("~stop"), Qt::CaseInsensitive);
}

// Servers also send the name of an area this way.
bool isArea(const ao2::PacketToClient &packet)
{
    const auto *song = std::get_if<ao2::MCToClient>(&packet);
    return song != nullptr && !isStop(*song) && !values::isWebAddress(song->name.trimmed())
        && !courtroom::isAudioFile(song->name.trimmed());
}

// It only ends what was before.
bool isEnd(const ao2::PacketToClient &packet)
{
    if (const auto *animation = std::get_if<ao2::RTToClient>(&packet)) {
        return animation->animation != ao2::RTAnimation::witness_testimony;
    }
    const auto *song = std::get_if<ao2::MCToClient>(&packet);
    return song != nullptr && isStop(*song);
}

// The records that still count behind those that were added.
class Remaining
{
public:
    void add(qsizetype index, const ao2::PacketToClient &packet)
    {
        if (isArea(packet)) {
            return;
        }
        QString state = stateOf(packet);
        if (const auto *animation = std::get_if<ao2::RTToClient>(&packet)) {
            if (animation->animation == ao2::RTAnimation::custom) {
                return;
            }
            state = testimony;
        } else if (std::holds_alternative<ao2::BN>(packet)) {
            // It also ends a testimony.
            m_latest.remove(testimony);
        }
        if (isEnd(packet)) {
            m_latest.remove(state);
        } else if (state.isEmpty()) {
            addOther(index);
        } else {
            m_latest.insert(state, index);
        }
    }
    // One that only the server or other programs know.
    void addOther(qsizetype index) { m_others.append(index); }
    [[nodiscard]] QList<qsizetype> places() const { return m_others + m_latest.values(); }

private:
    QHash<QString, qsizetype> m_latest;
    QList<qsizetype> m_others;
};

// A clock that has been running for this long.
QStringList runFor(const QStringList &packets, milliseconds time)
{
    const auto packet = ao2::readPacketToClient(packets.constLast());
    const auto *clock = packet ? std::get_if<ao2::TI>(&*packet) : nullptr;
    if (clock == nullptr || clock->command != ao2::TimerCommand::start) {
        return packets;
    }
    ao2::TI later = *clock;
    later.time = static_cast<int>(std::max<qint64>(0, later.time - time.count()));
    const auto text = ao2::writePacket(later, ao2::WireFormat::Text);
    return text ? QStringList{*text} : packets;
}

// As the transcript shows it; nothing for a record without a line.
std::optional<QString> shownNameOf(const Record &record, const QStringList &characters)
{
    const QString header = headerOf(record);
    if (header != messageHeader && header != oocHeader && header != songHeader) {
        return std::nullopt;
    }
    const auto packet = ao2::readPacketToClient(packetOf(record));
    if (!packet) {
        return std::nullopt;
    }
    if (const auto *message = std::get_if<ao2::MSToClient>(&*packet)) {
        return message->showname.trimmed().isEmpty() ? message->character : message->showname;
    }
    if (const auto *song = std::get_if<ao2::MCToClient>(&*packet)) {
        return song->showname.isEmpty() ? characters.value(song->char_id) : song->showname;
    }
    const auto *line = std::get_if<ao2::CTToClient>(&*packet);
    return line != nullptr ? std::optional(line->name) : std::nullopt;
}

QStringList charactersOf(const Script &script)
{
    QStringList names;
    const auto list = std::ranges::find(script, charactersHeader, headerOf);
    if (list == script.end()) {
        return names;
    }
    const auto packet = ao2::readPacketToClient(packetOf(*list));
    if (const auto *characters = packet ? std::get_if<ao2::SC>(&*packet) : nullptr) {
        std::ranges::transform(characters->char_data, std::back_inserter(names), &ao2::SCCharDataItem::name);
    }
    return names;
}

} // namespace

Records startingWith(const Script &script, qsizetype record)
{
    Remaining remaining;
    QList<milliseconds> times;
    milliseconds time{0};
    for (qsizetype i = 0; i < record; ++i) {
        time += script.at(i).pause;
        times.append(time);
        const QString header = headerOf(script.at(i));
        if (header == messageHeader || header == oocHeader) {
            continue;
        }
        if (const auto packet = ao2::readPacketToClient(packetOf(script.at(i)))) {
            remaining.add(i, *packet);
        } else {
            remaining.addOther(i);
        }
    }
    time += script.at(record).pause;

    Script changed(record);
    changed.append({.pause = {}, .packets = script.at(record).packets});
    const QList<qsizetype> places = remaining.places();
    for (const qsizetype index : places) {
        changed[index].packets = runFor(script.at(index).packets, time - times.at(index));
    }
    Records different;
    for (qsizetype i = 0; i < changed.size(); ++i) {
        if (changed.at(i) != script.at(i)) {
            different.insert(i, changed.at(i));
        }
    }
    return different;
}

Records endingWith(const Script &script, qsizetype record)
{
    Records different;
    for (qsizetype i = record + 1; i < script.size(); ++i) {
        if (script.at(i) != Record()) {
            different.insert(i, {});
        }
    }
    return different;
}

Records withoutOoc(const Script &script)
{
    Records different;
    for (qsizetype i = 0; i < script.size(); ++i) {
        if (headerOf(script.at(i)) == oocHeader) {
            different.insert(i, {.pause = script.at(i).pause, .packets = {}});
        }
    }
    return different;
}

Records renamed(const Script &script, qsizetype record, const QString &name)
{
    const QStringList characters = charactersOf(script);
    const std::optional<QString> before = shownNameOf(script.at(record), characters);
    Records different;
    for (qsizetype i = 0; before && i < script.size(); ++i) {
        const Record &each = script.at(i);
        // Nobody in the out-of-character chat has a character to be named after.
        if (shownNameOf(each, characters) != before || (name.isEmpty() && headerOf(each) == oocHeader)) {
            continue;
        }
        auto words = wordsOf(each);
        if (!words || words->name == name) {
            continue;
        }
        words->name = name;
        if (const auto changed = withWords(each, *words)) {
            different.insert(i, *changed);
        }
    }
    return different;
}

} // namespace ao::demo
