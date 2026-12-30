// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/playerpart.h"

#include "app/entries.h"
#include "ui/flag.h"
#include "values/convert.h"

#include <algorithm>
#include <limits>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// As in AO2-Client.
constexpr qsizetype longestReason = 255;

const QHash<QString, int> &minutesOfUnits()
{
    static const QHash<QString, int> minutes{{u"minutes"_s, 1}, {u"hours"_s, 60}, {u"days"_s, 60 * 24}};
    return minutes;
}

} // namespace

PlayerPart::PlayerPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    forgetTask();
    handleInput();
    connect(&m_courtroom.room(), &Room::playersChanged, this, &PlayerPart::updateChosenPlayer);
    // For the names of the areas.
    connect(&m_courtroom.room(), &Room::areasChanged, this, &PlayerPart::updateChosenPlayer);
    // For who can be invited.
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, &PlayerPart::updateChosenPlayer);
    connect(&m_courtroom, &Courtroom::mutedCharactersChanged, this, &PlayerPart::updateChosenPlayer);
    list();
}

void PlayerPart::handleInput()
{
    m_handlers.onNumber(u"players.choose"_s, {{u"players"_s}}, [this](int player) { choose(player); });
    m_handlers.onAction(u"players.call"_s, [this](const QString &) {
        m_chosen.reset();
        begin(Task::CallModerator);
    });
    m_handlers.onAction(u"players.report"_s, [this](const QString &) { begin(Task::Report); });
    m_handlers.onAction(u"players.kick"_s, [this](const QString &) { begin(Task::Kick); });
    m_handlers.onAction(u"players.ban"_s, [this](const QString &) { begin(Task::Ban); });
    // One that is chosen, or every message of its character.
    m_handlers.onAction(u"players.mute"_s, [this](const QString &) {
        const auto &players = m_courtroom.room().players();
        const auto chosen = std::ranges::find(players, m_chosen.value_or(-1), &courtroom::PlayerInfo::id);
        if (const int character = chosen != players.end() ? m_courtroom.room().characterNamed(chosen->character) : -1;
            character >= 0) {
            m_courtroom.muteCharacter(character, !m_courtroom.mutedCharacters().contains(character));
        }
    });
    m_handlers.onAction(u"players.mute.add"_s, [this](const QString &) { muteByName(); });
    m_handlers.onNumber(u"players.unmute"_s, {{u"players.muted"_s}},
                        [this](int character) { m_courtroom.muteCharacter(character, false); });
    m_handlers.onValue(u"players.mute.name"_s, [this](const QString &name) {
        m_nameToMute = name;
        m_isNameUnknown = false;
        Q_EMIT changed();
    });
    m_handlers.onAction(u"players.cancel"_s, [this](const QString &) {
        forgetTask();
        Q_EMIT changed();
    });
    m_handlers.onAction(u"players.send"_s, [this](const QString &) { send(); });
    connect(&m_search, &SearchText::changed, this, [this] {
        list();
        Q_EMIT changed();
    });
    const auto edit = [this](const QString &name, QString PlayerPart::*value) {
        m_handlers.onValue(name, [this, value](const QString &text) {
            this->*value = text;
            m_isAsked = false;
            Q_EMIT changed();
        });
    };
    edit(u"players.reason"_s, &PlayerPart::m_reason);
    edit(u"players.length"_s, &PlayerPart::m_length);
    edit(u"players.unit"_s, &PlayerPart::m_unit);
    m_handlers.onValue(u"players.forever"_s, [this](const QString &isOn) {
        m_isForever = ui::isTrue(isOn);
        m_isAsked = false;
        Q_EMIT changed();
    });
}

void PlayerPart::muteByName()
{
    const QString name = m_nameToMute.trimmed();
    if (name.isEmpty()) {
        return;
    }
    int character = m_courtroom.room().characterNamed(name);
    // A part of the name does when only one has it.
    const QStringList parts = m_courtroom.room().characters().filter(name, Qt::CaseInsensitive);
    if (character < 0 && parts.size() == 1) {
        character = m_courtroom.room().characterNamed(parts.constFirst());
    }
    m_isNameUnknown = character < 0 || character == m_courtroom.room().character();
    if (!m_isNameUnknown) {
        m_nameToMute.clear();
        m_courtroom.muteCharacter(character, true);
    }
    Q_EMIT changed();
}

void PlayerPart::updateChosenPlayer()
{
    const bool canModerate = m_courtroom.room().isModerator();
    if (m_chosen && !isThere(*m_chosen)) {
        m_chosen.reset();
        forgetTask();
    } else if (!canModerate && (m_task == Task::Kick || m_task == Task::Ban)) {
        forgetTask();
    }
    list();
    Q_EMIT changed();
}

bool PlayerPart::isThere(int player) const
{
    return std::ranges::contains(m_courtroom.room().players(), player, &courtroom::PlayerInfo::id);
}

QString PlayerPart::areaName(int area) const
{
    const QList<courtroom::Area> &areas = m_courtroom.room().areas();
    return area >= 0 && area < areas.size() ? areas.at(area).name : QString::number(area);
}

ui::Model::Entry PlayerPart::entryOf(const courtroom::PlayerInfo &player) const
{
    const Room &room = m_courtroom.room();
    ui::Model::Entry entry = playerEntry(room, player);
    const QString name = entry.value(u"name"_s);
    // What the name already says is not said again.
    const auto unlessNamed = [&name](const QString &other) { return other == name ? QString() : other; };
    const int character = room.characterNamed(player.character);
    entry.insert({{u"invitable"_s, flag(room.canInvite() && !room.pairGroup().has(player.id))},
                  {u"mutable"_s, flag(character >= 0)},
                  {u"muted"_s, flag(m_courtroom.mutedCharacters().contains(character))},
                  {u"character"_s, unlessNamed(player.character)},
                  {u"ooc"_s, unlessNamed(player.oocName)},
                  {u"ipid"_s, player.ipid},
                  {u"own"_s, flag(player.id == room.number())}});
    return entry;
}

void PlayerPart::list()
{
    const Room &room = m_courtroom.room();
    QList<courtroom::PlayerInfo> players = room.isModerator() ? room.players() : room.playersHere();
    if (room.isModerator()) {
        const auto ownPlayer = std::ranges::find(std::as_const(players), room.number(), &courtroom::PlayerInfo::id);
        const std::optional<int> area = ownPlayer != players.cend() ? std::optional(ownPlayer->areaId) : std::nullopt;
        // The area the player is in comes first.
        std::ranges::stable_sort(players, {}, [area](const courtroom::PlayerInfo &player) {
            return std::pair(player.areaId != area, player.areaId);
        });
    }

    m_entries.clear();
    std::optional<int> areaBefore;
    for (const courtroom::PlayerInfo &player : std::as_const(players)) {
        if (!m_search.finds(searchedText(player))) {
            continue;
        }
        ui::Model::Entry entry = entryOf(player);
        if (room.isModerator() && areaBefore != player.areaId) {
            areaBefore = player.areaId;
            entry.insert(u"area"_s, areaName(player.areaId));
        }
        m_entries.append(entry);
    }
}

void PlayerPart::choose(int player)
{
    if (!isThere(player) || player == m_courtroom.room().number()) {
        return;
    }
    m_chosen = m_chosen == player ? std::nullopt : std::optional(player);
    forgetTask();
    Q_EMIT changed();
}

void PlayerPart::begin(Task task)
{
    const bool isAllowed
        = task == Task::CallModerator || (m_chosen && (task == Task::Report || m_courtroom.room().isModerator()));
    if (isAllowed) {
        forgetTask();
        m_task = task;
        Q_EMIT changed();
        m_screen.focus(u"players-reason"_s);
    }
}

void PlayerPart::forgetTask()
{
    m_task = Task::None;
    m_reason.clear();
    m_length = u"1"_s;
    m_unit = u"days"_s;
    m_isForever = false;
    m_isAsked = false;
}

bool PlayerPart::acceptsReason() const
{
    return m_courtroom.room().features().has(courtroom::feature::modcallReason);
}

std::optional<int> PlayerPart::banMinutes() const
{
    const int length = values::numberIn(m_length).value_or(0);
    const int unit = minutesOfUnits().value(m_unit);
    // Servers take 0 for a kick.
    if (unit <= 0 || length <= 0 || length > std::numeric_limits<int>::max() / unit) {
        return std::nullopt;
    }
    return length * unit;
}

void PlayerPart::send()
{
    const QString reason = m_reason.trimmed();
    if (reason.size() > longestReason) {
        return;
    }
    if (m_task == Task::CallModerator) {
        if (reason.isEmpty() && acceptsReason()) {
            return;
        }
        m_courtroom.callModerator(reason);
        forgetTask();
        Q_EMIT changed();
        return;
    }
    if (!m_chosen || m_task == Task::None) {
        return;
    }
    if (m_task == Task::Report) {
        if (reason.isEmpty()) {
            return;
        }
        m_courtroom.report(*m_chosen, reason);
    } else {
        const bool isBan = m_task == Task::Ban;
        const std::optional<int> minutes = banMinutes();
        if (isBan && !m_isForever && !minutes) {
            return;
        }
        if (!m_isAsked && (reason.isEmpty() || (isBan && m_isForever))) {
            m_isAsked = true;
            Q_EMIT changed();
            return;
        }
        if (!isBan) {
            m_courtroom.kick(*m_chosen, reason);
        } else {
            m_courtroom.ban(*m_chosen, m_isForever ? std::nullopt : minutes, reason);
        }
    }
    m_chosen.reset();
    forgetTask();
    Q_EMIT changed();
}

void PlayerPart::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const bool isBan = m_task == Task::Ban;
    const QString reason = m_reason.trimmed();
    const bool isTooLong = reason.size() > longestReason;
    const bool isWrongLength = isBan && !m_isForever && !banMinutes();
    const bool needsReason = m_task == Task::Report || (m_task == Task::CallModerator && acceptsReason());
    QList<ui::Model::Entry> entries = m_entries;
    if (m_chosen) {
        const auto chosen = std::ranges::find(entries, QString::number(*m_chosen),
                                              [](const ui::Model::Entry &entry) { return entry.value(u"id"_s); });
        if (chosen != entries.end()) {
            chosen->insert(u"on"_s, flag(true));
        }
    }
    m_search.addTo(model);
    model.lists.insert(u"players"_s, entries);
    QList<ui::Model::Entry> muted;
    for (const int character : m_courtroom.mutedCharacters()) {
        muted.append({{u"id"_s, QString::number(character)}, {u"name"_s, room.characters().value(character)}});
    }
    std::ranges::sort(muted, {}, [](const ui::Model::Entry &entry) { return entry.value(u"name"_s).toLower(); });
    model.lists.insert(u"players.muted"_s, muted);
    model.fields.insert(u"players.mute.name"_s, m_nameToMute);
    model.fields.insert(u"players.reason"_s, m_reason);
    model.fields.insert(u"players.length"_s, m_length);
    model.texts.insert({{u"players.muted.any"_s, flag(!muted.isEmpty())},
                        {u"players.mute.unknown"_s, flag(m_isNameUnknown)},
                        {u"players.count"_s, QString::number(m_entries.size())},
                        {u"players.total"_s, room.playerCount() ? QString::number(*room.playerCount()) : QString()},
                        {u"players.none"_s, flag(room.players().isEmpty())},
                        {u"players.unfound"_s, flag(!m_search.isEmpty() && m_entries.isEmpty())},
                        {u"players.moderator"_s, flag(room.isModerator())},
                        {u"players.task"_s, flag(m_task != Task::None && m_task != Task::CallModerator)},
                        {u"players.calling"_s, flag(m_task == Task::CallModerator)},
                        {u"players.calling.reason"_s, flag(acceptsReason())},
                        {u"players.reporting"_s, flag(m_task == Task::Report)},
                        {u"players.kicking"_s, flag(m_task == Task::Kick)},
                        {u"players.banning"_s, flag(isBan)},
                        {u"players.reason.long"_s, flag(isTooLong)},
                        {u"players.length.wrong"_s, flag(isWrongLength)},
                        {u"players.unit"_s, m_unit},
                        {u"players.forever"_s, flag(m_isForever)},
                        {u"players.unready"_s, flag(isTooLong || isWrongLength || (needsReason && reason.isEmpty()))},
                        {u"players.sure"_s, flag(m_isAsked)},
                        {u"players.sure.reason"_s, flag(m_isAsked && reason.isEmpty())},
                        {u"players.sure.forever"_s, flag(m_isAsked && isBan && m_isForever)}});
}

} // namespace ao::app

#include "moc_playerpart.cpp"
