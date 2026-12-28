// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/serversettingspart.h"

#include "app/knownvalues.h"
#include "ui/flag.h"

#include <QTimer>

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::ServerSetting;
using courtroom::SettingPage;
using ui::flag;
using Type = ServerSetting::Type;

namespace {

// How long the server has for its answer, and how long it shows that a change was saved.
constexpr std::chrono::milliseconds answerTime{1500};
constexpr std::chrono::milliseconds savedTime{2500};
constexpr auto areaPage = "area"_L1;
// Pages after these begin again with the first.
constexpr qsizetype pageColors = 6;

QString kindOf(Type type)
{
    switch (type) {
    case Type::YesNo:
        return u"switch"_s;
    case Type::Choice:
        return u"choice"_s;
    case Type::LongText:
        return u"long"_s;
    case Type::Color:
        return u"color"_s;
    case Type::List:
        return u"list"_s;
    case Type::Table:
        return u"table"_s;
    default:
        return u"text"_s;
    }
}

} // namespace

ServerSettingsPart::ServerSettingsPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page), m_area(courtroom.room().areaName())
{
    handleInput();
    const Room *room = &m_courtroom.room();
    connect(room, &Room::serverSettingsChanged, this, &ServerSettingsPart::onSettings);
    connect(room, &Room::playersChanged, this, &ServerSettingsPart::onArea);
    connect(room, &Room::areasChanged, this, &ServerSettingsPart::onArea);
    // The reason can come after the time for it.
    connect(&m_courtroom, &Courtroom::oocChanged, this, [this] {
        if (std::ranges::contains(m_sent, Sent::State::Refused, &Sent::state)) {
            update();
        }
    });
    update();
}

void ServerSettingsPart::handleInput()
{
    connect(&m_search, &SearchText::changed, this, &ServerSettingsPart::update);
    m_handlers.onAction(u"server.settings.group"_s, {{u"server.settings.groups"_s}}, [this](const QString &id) {
        if (const std::optional<Item> first = itemOf(id)) {
            m_section = first->section();
            m_search.clear();
            update();
        }
    });
    m_handlers.onValues(u"server.setting.value."_s, {{u"server.setting.choices."_s}},
                        [this](const QString &id, const QString &written) { write(id, written); });
    m_handlers.onAction(u"server.setting.clear"_s, {{u"server.settings"_s}}, [this](const QString &id) {
        if (const std::optional<Item> item = itemOf(id)) {
            send(*item, {});
            update();
        }
    });
    m_handlers.onAction(u"server.settings.save"_s, [this](const QString &) { save(); });
    m_handlers.onAction(u"server.settings.undo"_s, [this](const QString &) {
        m_drafts.clear();
        update();
    });
}

QList<ServerSettingsPart::Item> ServerSettingsPart::items() const
{
    QList<Item> items;
    const QList<SettingPage> &pages = m_courtroom.room().serverSettings();
    for (qsizetype page = 0; page < pages.size(); ++page) {
        const QList<ServerSetting> &settings = pages.at(page).settings;
        for (qsizetype i = 0; i < settings.size(); ++i) {
            items.append({.page = &pages.at(page), .setting = &settings.at(i), .id = u"%1.%2"_s.arg(page).arg(i)});
        }
    }
    return items;
}

std::optional<ServerSettingsPart::Item> ServerSettingsPart::itemOf(const QString &id) const
{
    const QList<Item> allItems = items();
    const auto found = std::ranges::find(allItems, id, &Item::id);
    return found != allItems.end() ? std::optional(*found) : std::nullopt;
}

void ServerSettingsPart::onSettings()
{
    const QList<Item> allItems = items();
    for (auto sent = m_sent.begin(); sent != m_sent.end(); ++sent) {
        const auto item = std::ranges::find(allItems, sent.key(), &Item::key);
        // Of a secret, the server only says that there is one.
        if (item != allItems.end() && sent->state != Sent::State::Saved
            && (item->setting->isSecret || item->setting->value != sent->before)) {
            sent->state = Sent::State::Saved;
            QTimer::singleShot(savedTime, this, [this, key = sent.key(), number = sent->number] {
                expire(key, number, Sent::State::Saved);
            });
        }
    }
    update();
}

void ServerSettingsPart::onArea()
{
    if (m_area == m_courtroom.room().areaName()) {
        return;
    }
    m_area = m_courtroom.room().areaName();
    const auto isOfArea = [](const auto &entry) { return entry.key().startsWith(areaPage + u'\n'); };
    m_drafts.removeIf(isOfArea);
    m_sent.removeIf(isOfArea);
    update();
}

void ServerSettingsPart::expire(const QString &key, int number, Sent::State from)
{
    const auto sent = m_sent.find(key);
    if (sent == m_sent.end() || sent->number != number || sent->state != from) {
        return;
    }
    if (from == Sent::State::Waiting) {
        sent->state = Sent::State::Refused;
    } else {
        m_sent.erase(sent);
    }
    update();
}

void ServerSettingsPart::write(const QString &id, const QString &written)
{
    const std::optional<Item> item = itemOf(id);
    if (!item || !item->setting->refusal.isEmpty()) {
        return;
    }
    const Type type = item->setting->type;
    if (type == Type::YesNo) {
        send(*item, ui::isTrue(written) ? u"yes"_s : u"no"_s);
    } else if (type == Type::Choice) {
        send(*item, written);
    } else if (written == item->setting->written()) {
        m_drafts.remove(item->key());
    } else {
        m_drafts.insert(item->key(), written);
        m_sent.remove(item->key());
    }
    update();
}

bool ServerSettingsPart::send(const Item &item, const QString &written)
{
    const std::optional<QString> command = item.setting->commandFor(item.setting->valueOf(written));
    const QList<OocLine> &lines = m_courtroom.oocLines();
    const int lineBefore = lines.isEmpty() ? 0 : lines.constLast().number;
    if (!command || !m_courtroom.sayOoc(*command)) {
        return false;
    }
    const QString key = item.key();
    const int number = ++m_lastSent;
    m_drafts.remove(key);
    m_sent.insert(key, {.number = number, .before = item.setting->value, .written = written, .lineBefore = lineBefore});
    QTimer::singleShot(answerTime, this, [this, key, number] { expire(key, number, Sent::State::Waiting); });
    return true;
}

void ServerSettingsPart::save()
{
    const auto drafts = std::as_const(m_drafts);
    const QList<Item> allItems = items();
    const auto isWrong = [&drafts](const Item &item) {
        const auto draft = drafts.find(item.key());
        return draft != drafts.end() && !item.setting->problemWith(*draft).isEmpty();
    };
    if (std::ranges::any_of(allItems, isWrong)) {
        return;
    }
    for (const Item &item : allItems) {
        if (const auto draft = drafts.find(item.key()); draft != drafts.end()) {
            send(item, *draft);
        }
    }
    update();
}

// The draft, the value that is on its way so that nothing jumps back and forth, or the one it has.
QString ServerSettingsPart::writtenIn(const Item &item) const
{
    if (const auto draft = m_drafts.find(item.key()); draft != m_drafts.end()) {
        return *draft;
    }
    const auto sent = m_sent.find(item.key());
    const bool isOnItsWay = sent != m_sent.end() && sent->state == Sent::State::Waiting && !item.setting->isSecret;
    return isOnItsWay ? sent->written : item.setting->written();
}

QString ServerSettingsPart::answerTo(const Sent &sent, const QString &name) const
{
    QString first;
    for (const OocLine &line : m_courtroom.oocLines()) {
        if (line.number <= sent.lineBefore || !line.isFromServer) {
            continue;
        }
        if (line.text.contains(name)) {
            return line.text;
        }
        if (first.isEmpty()) {
            first = line.text;
        }
    }
    return first.isEmpty() ? tr("The server has not changed it.") : first;
}

void ServerSettingsPart::update()
{
    m_shown = {};
    const QList<Item> allItems = items();
    if (!std::ranges::contains(allItems, m_section, &Item::section)) {
        m_section = allItems.isEmpty() ? QString() : allItems.constFirst().section();
    }
    const Sections sections = sectionsOf(allItems);
    listSections(allItems, sections);
    listItems(allItems, sections);
    const auto draftOf = [this](const Item &item) { return m_drafts.contains(item.key()); };
    const bool isWrong = std::ranges::any_of(allItems, [this](const Item &item) {
        const auto draft = m_drafts.find(item.key());
        return draft != m_drafts.end() && !item.setting->problemWith(*draft).isEmpty();
    });
    const qsizetype drafts = std::ranges::count_if(allItems, draftOf);
    m_shown.texts.insert(u"server.settings.any"_s, flag(!allItems.isEmpty()));
    m_search.addTo(m_shown);
    m_shown.texts.insert(u"server.settings.drafts"_s, drafts > 0 ? QString::number(drafts) : QString());
    m_shown.texts.insert(u"server.settings.wrong"_s, flag(isWrong));
    Q_EMIT changed();
}

ServerSettingsPart::Sections ServerSettingsPart::sectionsOf(const QList<Item> &items)
{
    Sections sections;
    QHash<QString, int> counts;
    QStringList pages;
    for (const Item &item : items) {
        const QString &group = item.setting->group;
        const bool isNewPage = !pages.contains(item.page->id);
        if (isNewPage) {
            pages.append(item.page->id);
        }
        ui::Model::Entry &section = sections[item.section()];
        if (section.isEmpty()) {
            section = {{u"id"_s, item.id},
                       {u"title"_s, group.isEmpty() ? item.page->title : group},
                       {u"page"_s, isNewPage ? item.page->title : QString()},
                       {u"color"_s, QString::number((pages.size() - 1) % pageColors + 1)}};
        }
        if (section.value(u"icon"_s).isEmpty()) {
            section.insert(u"icon"_s, iconName(item.setting->icon));
        }
        section.insert(u"count"_s, QString::number(++counts[item.section()]));
    }
    return sections;
}

void ServerSettingsPart::listSections(const QList<Item> &items, const Sections &sections)
{
    QList<ui::Model::Entry> entries;
    for (const Item &item : items) {
        ui::Model::Entry section = sections.value(item.section());
        if (section.value(u"id"_s) == item.id) {
            section.insert(u"on"_s, flag(item.section() == m_section && m_search.isEmpty()));
            entries.append(section);
        }
    }
    m_shown.lists.insert(u"server.settings.groups"_s, entries);
}

void ServerSettingsPart::listItems(const QList<Item> &items, const Sections &sections)
{
    QList<Item> shown;
    std::ranges::copy_if(items, std::back_inserter(shown), [this](const Item &item) {
        const ServerSetting &setting = *item.setting;
        return m_search.isEmpty()
            ? item.section() == m_section
            : m_search.finds(u"%1 %2 %3 %4"_s.arg(setting.title, setting.name, setting.description, setting.group));
    });
    // The groups of a page do not have to be in one piece.
    QStringList order;
    for (const Item &item : std::as_const(shown)) {
        if (const QString section = item.section(); !order.contains(section)) {
            order.append(section);
        }
    }
    std::ranges::stable_sort(shown, {}, [&order](const Item &item) { return order.indexOf(item.section()); });

    QList<ui::Model::Entry> entries;
    for (qsizetype i = 0; i < shown.size(); ++i) {
        const Item &item = shown.at(i);
        const bool isFirst = i == 0 || shown.at(i - 1).section() != item.section();
        ui::Model::Entry entry = entryOf(item);
        entry.insert(u"first"_s, flag(isFirst));
        entry.insert(u"last"_s, flag(i == shown.size() - 1 || shown.at(i + 1).section() != item.section()));
        if (isFirst) {
            const ui::Model::Entry section = sections.value(item.section());
            entry.insert(u"group"_s, section.value(u"title"_s));
            entry.insert(u"page"_s, item.setting->group.isEmpty() ? QString() : item.page->title);
            entry.insert(u"icon"_s, section.value(u"icon"_s));
            entry.insert(u"color"_s, section.value(u"color"_s));
        }
        entries.append(entry);
    }
    m_shown.texts.insert(u"server.settings.unfound"_s, flag(!items.isEmpty() && shown.isEmpty()));
    m_shown.lists.insert(u"server.settings"_s, entries);
}

ui::Model::Entry ServerSettingsPart::entryOf(const Item &item)
{
    const ServerSetting &setting = *item.setting;
    const bool isDraft = m_drafts.contains(item.key());
    const QString written = writtenIn(item);
    const auto sent = m_sent.constFind(item.key());
    const bool wasSent = sent != m_sent.cend();
    const bool isRefused = wasSent && sent->state == Sent::State::Refused;

    const QString value = u"server.setting.value.%1"_s.arg(item.id);
    if (setting.type == Type::YesNo) {
        m_shown.texts.insert(value, flag(written == u"yes"));
    } else if (setting.type == Type::Choice) {
        m_shown.texts.insert(value, written);
    } else {
        m_shown.fields.insert(value, written);
    }
    if (setting.type == Type::Choice) {
        QList<ui::Model::Entry> choices;
        for (const QString &choice : setting.choices) {
            choices.append({{u"id"_s, choice}, {u"title"_s, courtroom::titleOfChoice(choice)}});
        }
        m_shown.lists.insert(u"server.setting.choices.%1"_s.arg(item.id), choices);
    }
    const QList<QStringList> rows = setting.rows();
    QList<ui::Model::Entry> shownRows;
    for (qsizetype i = 0; i < rows.size(); ++i) {
        const QString row = QString::number(i);
        QList<ui::Model::Entry> cells;
        for (const QString &cell : rows.at(i)) {
            cells.append({{u"text"_s, cell}});
        }
        shownRows.append({{u"id"_s, row}, {u"head"_s, flag(i == 0)}});
        m_shown.lists.insert(u"server.setting.cells.%1.%2"_s.arg(item.id, row), cells);
    }
    m_shown.lists.insert(u"server.setting.rows.%1"_s.arg(item.id), shownRows);

    return {{u"id"_s, item.id},
            {u"name"_s, setting.name},
            {u"title"_s, setting.title},
            {u"description"_s, setting.description},
            {u"kind"_s, kindOf(setting.type)},
            {u"shade"_s, setting.type == Type::Color && setting.problemWith(written).isEmpty() ? written : QString()},
            {u"secret"_s, flag(setting.isSecret)},
            {u"set"_s, flag(setting.isSecret ? setting.isSet : !setting.value.isEmpty())},
            {u"clearable"_s, flag(setting.isSecret && setting.isSet && setting.commandFor({}))},
            {u"restart"_s, flag(setting.needsRestart)},
            {u"refusal"_s, setting.refusal},
            {u"draft"_s, flag(isDraft)},
            {u"problem"_s, isDraft ? setting.problemWith(written) : QString()},
            {u"saved"_s, flag(wasSent && sent->state == Sent::State::Saved)},
            {u"answer"_s, isRefused ? answerTo(*sent, setting.name) : QString()}};
}

void ServerSettingsPart::addTo(ui::Model &model) const
{
    model.texts.insert(m_shown.texts);
    model.fields.insert(m_shown.fields);
    model.searches.insert(m_shown.searches);
    model.texts.insert(u"server.settings.nameless"_s, flag(m_courtroom.oocName().trimmed().isEmpty()));
    model.lists.insert(m_shown.lists);
}

} // namespace ao::app

#include "moc_serversettingspart.cpp"
