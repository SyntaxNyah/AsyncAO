#include "app/playerpanel.h"

#include "ui/condition.h"
#include "values/search.h"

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

PlayerPanel::PlayerPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    forgetTask();
    handleInput();
    connect(&m_courtroom.room(), &Room::playersChanged, this, &PlayerPanel::follow);
    // For the names of the areas.
    connect(&m_courtroom.room(), &Room::areasChanged, this, &PlayerPanel::follow);
    // For who can be invited.
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, &PlayerPanel::follow);
    connect(&m_courtroom, &Courtroom::mutedCharactersChanged, this, &PlayerPanel::follow);
    list();
}

PlayerPanel::~PlayerPanel() = default;

void PlayerPanel::handleInput()
{
    m_handlers.onAction(u"players.choose"_s, [this](const QString &player) { choose(player); });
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
        const auto chosen = std::ranges::find(players, m_chosen.value_or(-1), &courtroom::Player::id);
        if (const int character = chosen != players.end() ? characterNamed(chosen->character) : -1; character >= 0) {
            m_courtroom.muteCharacter(character, !m_courtroom.mutedCharacters().contains(character));
        }
    });
    m_handlers.onAction(u"players.mute.add"_s, [this](const QString &) { muteByName(); });
    m_handlers.onAction(u"players.unmute"_s, [this](const QString &character) {
        bool isNumber = false;
        if (const int number = character.toInt(&isNumber); isNumber) {
            m_courtroom.muteCharacter(number, false);
        }
    });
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
    handleSearch(m_handlers, m_screen,
                 {.value = u"players.search"_s, .clear = u"players.clear"_s, .id = u"players-search"_s},
                 [this](const QString &text) {
                     m_search = text;
                     list();
                     Q_EMIT changed();
                 });
    const auto edit = [this](const QString &name, QString PlayerPanel::*value) {
        m_handlers.onValue(name, [this, value](const QString &text) {
            this->*value = text;
            m_isAsked = false;
            Q_EMIT changed();
        });
    };
    edit(u"players.reason"_s, &PlayerPanel::m_reason);
    edit(u"players.length"_s, &PlayerPanel::m_length);
    edit(u"players.unit"_s, &PlayerPanel::m_unit);
    m_handlers.onValue(u"players.forever"_s, [this](const QString &isOn) {
        m_isForever = ui::isTrue(isOn);
        m_isAsked = false;
        Q_EMIT changed();
    });
}

int PlayerPanel::characterNamed(const QString &name) const
{
    const QStringList &characters = m_courtroom.room().characters();
    return name.isEmpty() ? -1 : static_cast<int>(characters.indexOf(name, 0, Qt::CaseInsensitive));
}

void PlayerPanel::muteByName()
{
    const QString name = m_nameToMute.trimmed();
    if (name.isEmpty()) {
        return;
    }
    int character = characterNamed(name);
    // A part of the name does when only one has it.
    const QStringList parts = m_courtroom.room().characters().filter(name, Qt::CaseInsensitive);
    if (character < 0 && parts.size() == 1) {
        character = characterNamed(parts.constFirst());
    }
    m_isNameUnknown = character < 0 || character == m_courtroom.room().character();
    if (!m_isNameUnknown) {
        m_nameToMute.clear();
        m_courtroom.muteCharacter(character, true);
    }
    Q_EMIT changed();
}

void PlayerPanel::follow()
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

bool PlayerPanel::isThere(int player) const
{
    return std::ranges::contains(m_courtroom.room().players(), player, &courtroom::Player::id);
}

QString PlayerPanel::areaName(int area) const
{
    const QList<courtroom::Area> &areas = m_courtroom.room().areas();
    return area >= 0 && area < areas.size() ? areas.at(area).name : QString::number(area);
}

ui::Model::Entry PlayerPanel::entryOf(const courtroom::Player &player) const
{
    const Room &room = m_courtroom.room();
    const QStringList names{player.showname, player.character, player.oocName};
    const auto known = std::ranges::find_if(names, [](const QString &name) { return !name.trimmed().isEmpty(); });
    const QString name = known != names.end() ? *known : QString();
    // What the name already says is not said again.
    const auto unlessNamed = [&name](const QString &other) { return other == name ? QString() : other; };
    const int character = characterNamed(player.character);
    const courtroom::PairGroup &group = room.pairGroup();
    const bool canInvite = room.features().has(courtroom::feature::pairGroups)
        && (group.members.isEmpty() || group.admin == room.number())
        && !std::ranges::contains(group.members, player.id, &courtroom::PairGroup::Member::number);
    return {
        {u"id"_s, QString::number(player.id)},
        {u"invitable"_s, flag(canInvite)},
        {u"mutable"_s, flag(character >= 0)},
        {u"muted"_s, flag(m_courtroom.mutedCharacters().contains(character))},
        {u"name"_s, name},
        {u"character"_s, unlessNamed(player.character)},
        {u"ooc"_s, unlessNamed(player.oocName)},
        {u"ipid"_s, player.ipid},
        {u"initials"_s, (player.character.isEmpty() ? name : player.character).left(2)},
        {u"icon"_s, player.character.isEmpty() ? QString() : room.assets().characterIcon(player.character).toString()},
        {u"own"_s, flag(player.id == room.number())}};
}

void PlayerPanel::list()
{
    const Room &room = m_courtroom.room();
    QList<courtroom::Player> players = room.players();
    const auto own = std::ranges::find(std::as_const(players), room.number(), &courtroom::Player::id);
    const std::optional<int> area = own != players.cend() ? std::optional(own->areaId) : std::nullopt;
    if (room.isModerator()) {
        // The area the player is in comes first.
        std::ranges::stable_sort(players, {}, [area](const courtroom::Player &player) {
            return std::pair(player.areaId != area, player.areaId);
        });
    } else if (area) {
        players.removeIf([area](const courtroom::Player &player) { return player.areaId != *area; });
    }

    const values::Search search(m_search);
    m_entries.clear();
    std::optional<int> areaBefore;
    for (const courtroom::Player &player : std::as_const(players)) {
        const QStringList known{QString::number(player.id), player.showname, player.character, player.oocName,
                                player.ipid};
        if (!search.finds(known.join(u' '))) {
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

void PlayerPanel::choose(const QString &player)
{
    bool isNumber = false;
    const int number = player.toInt(&isNumber);
    if (!isNumber || !isThere(number) || number == m_courtroom.room().number()) {
        return;
    }
    m_chosen = m_chosen == number ? std::nullopt : std::optional(number);
    forgetTask();
    Q_EMIT changed();
}

void PlayerPanel::begin(Task task)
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

void PlayerPanel::forgetTask()
{
    m_task = Task::None;
    m_reason.clear();
    m_length = u"1"_s;
    m_unit = u"days"_s;
    m_isForever = false;
    m_isAsked = false;
}

bool PlayerPanel::takesReason() const
{
    return m_courtroom.room().features().has(courtroom::feature::modcallReason);
}

std::optional<int> PlayerPanel::banMinutes() const
{
    bool isNumber = false;
    const int length = m_length.trimmed().toInt(&isNumber);
    const int unit = minutesOfUnits().value(m_unit);
    // Servers take 0 for a kick.
    if (!isNumber || unit <= 0 || length <= 0 || length > std::numeric_limits<int>::max() / unit) {
        return std::nullopt;
    }
    return length * unit;
}

void PlayerPanel::send()
{
    const QString reason = m_reason.trimmed();
    if (reason.size() > longestReason) {
        return;
    }
    if (m_task == Task::CallModerator) {
        if (reason.isEmpty() && takesReason()) {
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

void PlayerPanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const bool isBan = m_task == Task::Ban;
    const QString reason = m_reason.trimmed();
    const bool isTooLong = reason.size() > longestReason;
    const bool isWrongLength = isBan && !m_isForever && !banMinutes();
    const bool needsReason = m_task == Task::Report || (m_task == Task::CallModerator && takesReason());
    QList<ui::Model::Entry> entries = m_entries;
    if (m_chosen) {
        const auto chosen = std::ranges::find(entries, QString::number(*m_chosen),
                                              [](const ui::Model::Entry &entry) { return entry.value(u"id"_s); });
        if (chosen != entries.end()) {
            chosen->insert(u"on"_s, flag(true));
        }
    }
    model.lists.insert(u"players"_s, entries);
    QList<ui::Model::Entry> muted;
    for (const int character : m_courtroom.mutedCharacters()) {
        muted.append({{u"id"_s, QString::number(character)}, {u"name"_s, room.characters().value(character)}});
    }
    std::ranges::sort(muted, {}, [](const ui::Model::Entry &entry) { return entry.value(u"name"_s).toLower(); });
    model.lists.insert(u"players.muted"_s, muted);
    model.texts.insert({{u"players.search"_s, m_search},
                        {u"players.muted.any"_s, flag(!muted.isEmpty())},
                        {u"players.mute.name"_s, m_nameToMute},
                        {u"players.mute.unknown"_s, flag(m_isNameUnknown)},
                        {u"players.count"_s, QString::number(m_entries.size())},
                        {u"players.none"_s, flag(room.players().isEmpty())},
                        {u"players.unfound"_s, flag(!m_search.isEmpty() && m_entries.isEmpty())},
                        {u"players.moderator"_s, flag(room.isModerator())},
                        {u"players.task"_s, flag(m_task != Task::None && m_task != Task::CallModerator)},
                        {u"players.calling"_s, flag(m_task == Task::CallModerator)},
                        {u"players.calling.reason"_s, flag(takesReason())},
                        {u"players.reporting"_s, flag(m_task == Task::Report)},
                        {u"players.kicking"_s, flag(m_task == Task::Kick)},
                        {u"players.banning"_s, flag(isBan)},
                        {u"players.reason"_s, m_reason},
                        {u"players.reason.long"_s, flag(isTooLong)},
                        {u"players.length"_s, m_length},
                        {u"players.length.wrong"_s, flag(isWrongLength)},
                        {u"players.unit"_s, m_unit},
                        {u"players.forever"_s, flag(m_isForever)},
                        {u"players.unready"_s, flag(isTooLong || isWrongLength || (needsReason && reason.isEmpty()))},
                        {u"players.sure"_s, flag(m_isAsked)},
                        {u"players.sure.reason"_s, flag(m_isAsked && reason.isEmpty())},
                        {u"players.sure.forever"_s, flag(m_isAsked && isBan && m_isForever)}});
}

} // namespace ao::app

#include "moc_playerpanel.cpp"
