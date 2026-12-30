// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/wardrobepage.h"

#include "app/typing.h"
#include "ui/flag.h"

#include <QDateTime>

#include <algorithm>
#include <cmath>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using wardrobe::Item;
using wardrobe::Order;
using wardrobe::Source;
using Bar = WardrobeView::Bar;
using FolderTask = WardrobeView::FolderTask;

WardrobePage::WardrobePage(ui::Screen &screen, std::shared_ptr<Room> room, wardrobe::Wardrobe &saved,
                           media::MediaManager &media, Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_room(std::move(room)), m_saved(saved), m_media(media), m_pictures(pictures)
{
    handleActions();
    handleValues();
    connect(&m_handlers, &Handlers::starting, this, [this] { m_view.justStarred.clear(); });
    connect(&m_handlers, &Handlers::finished, this, &WardrobePage::showView);
    connect(&m_note, &Note::ended, this, &WardrobePage::showView);
    connect(&m_screen, &ui::Screen::keyPressed, this, &WardrobePage::useKey);
    connect(&m_screen, &ui::Screen::assetWanted, this, &WardrobePage::findPicture);
    connect(&m_saved, &wardrobe::Wardrobe::changed, this, &WardrobePage::show);
    connect(m_room.get(), &Room::changed, this, [this] {
        loadIniswaps();
        show();
    });
    loadIniswaps();
    show();
}

WardrobePage::~WardrobePage() = default;

void WardrobePage::handleActions()
{
    m_handlers.onAction(u"press"_s, {{u"cards"_s, u"character"_s}},
                        [this](const QString &character) { press(character); });
    m_handlers.onAction(u"use"_s, {{u"cards"_s, u"character"_s}},
                        [this](const QString &character) { useCard(character); });
    m_handlers.onAction(u"star"_s, {{u"cards"_s, u"character"_s}},
                        [this](const QString &character) { toggleSaved(character); });
    m_handlers.onAction(u"source"_s, [this](const QString &name) { openSource(name); });
    m_handlers.onAction(u"folder"_s, [this](const QString &id) { openFolder(id); });
    // A row of the drawer.
    m_handlers.onAction(u"drawer"_s, {{u"drawer"_s, u"row"_s}}, [this](const QString &row) {
        const auto *found = std::ranges::find(sourceRows, row, [](const auto &source) { return QString(source); });
        found != sourceRows.end() ? openSource(row) : openFolder(row);
    });
    m_handlers.onAction(u"sort"_s, {{u"sorts"_s}}, [this](const QString &name) { sortBy(name); });
    m_handlers.onAction(u"layout"_s, [this](const QString &name) { m_view.isList = name == u"list"; });
    connect(&m_search, &SearchText::changed, this, [this] { m_view.search = m_search.text(); });
    m_handlers.onAction(u"watch"_s, [this](const QString &) { m_room->watch(); });
    m_handlers.onAction(u"take-off"_s, [this](const QString &) { takeOff(); });
    // One of the actions for the selected card.
    m_handlers.onAction(u"do"_s, {{u"actions"_s}}, [this](const QString &action) { runAction(action); });
    m_handlers.onAction(u"bar-close"_s, [this](const QString &) { m_view.bar = Bar::Actions; });
    m_handlers.onAction(u"nickname-save"_s, [this](const QString &) {
        m_view.bar = Bar::Actions;
        m_saved.setNickname(m_view.selected, m_view.nickname);
    });
    m_handlers.onAction(u"nickname-clear"_s, [this](const QString &) {
        m_view.bar = Bar::Actions;
        m_saved.setNickname(m_view.selected, {});
    });
    m_handlers.onAction(u"remove"_s, [this](const QString &) {
        m_view.bar = Bar::Actions;
        m_saved.remove(m_view.selected);
    });
    m_handlers.onAction(u"folder-new"_s, [this](const QString &) { openTask(FolderTask::Create, {}); });
    m_handlers.onAction(u"folder-look"_s, {{u"drawer"_s}},
                        [this](const QString &id) { openTask(FolderTask::Look, id); });
    m_handlers.onAction(u"folder-delete"_s, {{u"drawer"_s}},
                        [this](const QString &id) { openTask(FolderTask::Delete, id); });
    m_handlers.onAction(u"folder-save"_s, [this](const QString &) { saveFolder(); });
    m_handlers.onAction(u"folder-cancel"_s, [this](const QString &) { openTask(FolderTask::None, {}); });
    m_handlers.onAction(u"folder-icon"_s, {{u"icons"_s}},
                        [this](const QString &icon) { m_saved.setFolderIcon(m_view.taskFolder, icon); });
    m_handlers.onAction(u"folder-color"_s, {{u"colors"_s}},
                        [this](const QString &color) { m_saved.setFolderColor(m_view.taskFolder, color); });
    m_handlers.onAction(u"folder-delete-all"_s, [this](const QString &) { deleteFolder(false); });
    m_handlers.onAction(u"folder-delete-keep"_s, [this](const QString &) { deleteFolder(true); });
    m_handlers.onAction(u"add-open"_s, [this](const QString &) { openForm(); });
    m_handlers.onAction(u"add-close"_s, [this](const QString &) { m_view.isAdding = false; });
    m_handlers.onAction(u"add-save"_s, [this](const QString &) { addNames(); });
}

void WardrobePage::runAction(const QString &action)
{
    const auto item = selected();
    if (action == u"take-off") {
        takeOff();
    } else if (action == u"pick" && item) {
        pick(*item);
    } else if (action == u"wear" && item) {
        wear(item->character);
    } else if (action == u"folders") {
        m_view.bar = m_view.bar == Bar::Folders ? Bar::Actions : Bar::Folders;
    } else if (action == u"nickname") {
        openNickname();
    } else if (action == u"remove") {
        m_view.bar = Bar::Remove;
    }
}

void WardrobePage::handleValues()
{
    m_handlers.onValue(u"nickname"_s, [this](const QString &name) { m_view.nickname = name; });
    m_handlers.onValue(u"folder.name"_s, [this](const QString &name) { m_view.folderName = name; });
    m_handlers.onValue(u"add.text"_s, [this](const QString &names) { m_view.addText = names; });
    m_handlers.onValue(u"add.folder"_s, {{u"targets"_s}}, [this](const QString &id) { m_view.addFolder = id; });
    m_handlers.onValue(u"shows.taken"_s, [this](const QString &isOn) { m_view.showsTaken = ui::isTrue(isOn); });
    m_handlers.onValues(u"in-folder."_s, [this](const QString &id, const QString &) { toggleFolder(id); });
}

void WardrobePage::useKey(QKeyEvent *event)
{
    const QString focused = m_screen.focusedId();
    bool isUsed = false;
    if (event->key() == Qt::Key_Escape) {
        isUsed = closeNearest();
    } else if (!m_view.isAdding && (focused.isEmpty() || m_search.hasFocus())) {
        isUsed = useListKey(*event);
    }
    if (isUsed) {
        event->accept();
        showView();
    }
}

bool WardrobePage::useListKey(const QKeyEvent &event)
{
    const bool isTyping = !m_screen.focusedId().isEmpty();
    switch (event.key()) {
    case Qt::Key_Left:
    case Qt::Key_Right:
        if (isTyping) {
            return false;
        }
        [[fallthrough]];
    case Qt::Key_Up:
    case Qt::Key_Down:
        moveSelection(event.key());
        return true;
    case Qt::Key_Return:
    case Qt::Key_Enter:
        if (const auto item = selected()) {
            use(*item);
        }
        return true;
    default:
        break;
    }
    const QString text = typedText(event);
    if (isTyping || text.isEmpty()) {
        return false;
    }
    m_search.setText(m_search.text() + text);
    m_search.focus();
    return true;
}

bool WardrobePage::closeNearest()
{
    const bool isTyping = !m_screen.focusedId().isEmpty();
    if (m_view.isAdding) {
        m_view.isAdding = false;
    } else if (m_view.folderTask != FolderTask::None) {
        openTask(FolderTask::None, {});
    } else if (m_view.bar != Bar::Actions) {
        m_view.bar = Bar::Actions;
    } else if (!m_search.isEmpty()) {
        m_search.clear();
    } else if (!m_view.selected.isEmpty()) {
        select({});
    } else if (!isTyping) {
        return false;
    }
    m_screen.focus({});
    return true;
}

void WardrobePage::loadIniswaps()
{
    const QUrl address = m_room->assets().iniswapList();
    if (address == m_iniswapsAddress) {
        return;
    }
    m_iniswapsAddress = address;
    m_iniswaps.clear();
    if (address.isEmpty()) {
        return;
    }
    m_media.get({.name = address}).then(this, [this, address](const media::MediaResult &found) {
        if (address == m_iniswapsAddress) {
            m_iniswaps = found ? wardrobe::parseServerList(found->bytes) : QStringList();
            show();
        }
    });
}

void WardrobePage::findPicture(const QString &name)
{
    const QStringList added = wardrobe::parseNames(m_view.addText, mostAddedNames);
    const auto character = std::ranges::find(added, name, addedIconName);
    const QUrl address = character != added.end() ? m_room->assets().characterIcon(*character) : QUrl(name);
    m_pictures.show(m_screen, name, address, media::Group::CharacterIcon);
}

QList<Item> WardrobePage::items() const
{
    QList<Item> items;
    for (const wardrobe::Group &group : m_groups) {
        items.append(group.items);
    }
    return items;
}

std::optional<Item> WardrobePage::selected() const
{
    const QList<Item> allItems = items();
    const auto found = std::ranges::find(allItems, m_view.selected, &Item::character);
    return found != allItems.end() ? std::optional(*found) : std::nullopt;
}

void WardrobePage::select(const QString &character)
{
    if (m_view.selected != character) {
        m_view.selected = character;
        m_view.bar = Bar::Actions;
    }
}

// The cards know best where they are, whatever the size of the window and the theme.
void WardrobePage::moveSelection(int key)
{
    const QList<Item> allItems = items();
    if (allItems.isEmpty()) {
        return;
    }
    const auto found = std::ranges::find(allItems, m_view.selected, &Item::character);
    const qsizetype index = std::distance(allItems.begin(), found);
    const bool isForward = key == Qt::Key_Right || key == Qt::Key_Down;
    const qsizetype step = isForward ? 1 : -1;
    qsizetype next = found == allItems.end() ? 0 : std::clamp<qsizetype>(index + step, 0, allItems.size() - 1);
    const auto centerOf = [this, &allItems](qsizetype card) {
        return m_screen.areaOf(cardId(allItems.at(card))).value_or(QRectF()).center();
    };
    if (found != allItems.end() && (key == Qt::Key_Up || key == Qt::Key_Down)) {
        const QPointF from = centerOf(index);
        while (next + step >= 0 && next + step < allItems.size() && qFuzzyCompare(centerOf(next).y(), from.y())) {
            next += step;
        }
        // In the next row now, so along it to what is closest.
        const double row = centerOf(next).y();
        const auto distance = [&centerOf, &from](qsizetype card) { return std::abs(centerOf(card).x() - from.x()); };
        while (next + step >= 0 && next + step < allItems.size() && qFuzzyCompare(centerOf(next + step).y(), row)
               && distance(next + step) < distance(next)) {
            next += step;
        }
        if (qFuzzyCompare(row, from.y())) {
            next = index;
        }
    }
    select(allItems.at(next).character);
    m_screen.reveal(cardId(allItems.at(next)));
}

void WardrobePage::press(const QString &character)
{
    m_screen.focus({});
    select(character);
    if (const auto item = selected(); item && m_view.source == Source::Characters) {
        pick(*item);
    }
}

void WardrobePage::useCard(const QString &character)
{
    select(character);
    const auto item = selected();
    // The first click of the two has asked for a free one already.
    const bool isAskedFor = item && m_view.source == Source::Characters && isFree(*item, *m_room);
    if (item && !isAskedFor) {
        use(*item);
    }
}

void WardrobePage::use(const Item &item)
{
    if (isFree(item, *m_room)) {
        pick(item);
    } else if (isOwn(item, *m_room)) {
        if (!m_room->worn().isEmpty()) {
            takeOff();
        }
    } else if (const bool isTaken = isTakenByOther(item, *m_room); wear(item.character)) {
        m_note.say(isTaken ? tr("%1 is taken, so it is worn as an iniswap.").arg(item.character)
                           : tr("%1 is no character of this server, so it is worn as an iniswap.").arg(item.character));
    }
}

void WardrobePage::pick(const Item &item)
{
    if (item.slot && isFree(item, *m_room)) {
        m_saved.setWorn(item.character, QDateTime::currentDateTime());
        m_room->pick(*item.slot);
    }
}

bool WardrobePage::wear(const QString &character)
{
    if (m_room->hasEntered()) {
        m_room->wear(character);
    } else {
        int free = 0;
        while (free < m_room->characters().size() && m_room->isTaken(free)) {
            ++free;
        }
        if (free == m_room->characters().size()) {
            m_note.say(tr("Every character is taken, so there is none to wear %1 over.").arg(character));
            return false;
        }
        m_room->pickAndWear(free, character);
    }
    m_saved.setWorn(character, QDateTime::currentDateTime());
    return true;
}

void WardrobePage::takeOff()
{
    m_room->takeOff();
    if (m_room->character()) {
        m_note.say(tr("Back to %1.").arg(m_room->characterName()));
    }
}

void WardrobePage::openSource(const QString &name)
{
    m_view.source = name == u"iniswaps" ? Source::Iniswaps : Source::Characters;
    if (m_view.order != Order::Custom && m_view.order != Order::Name) {
        m_view.order = Order::Custom;
        m_view.isReversed = false;
    }
    select({});
}

void WardrobePage::openFolder(const QString &id)
{
    m_view.source = Source::Saved;
    m_view.folder = id;
    select({});
}

void WardrobePage::sortBy(const QString &name)
{
    const Order order = name == u"name" ? Order::Name
        : name == u"worn"               ? Order::LastWorn
        : name == u"folder"             ? Order::Folder
                                        : Order::Custom;
    m_view.isReversed = m_view.order == order && !m_view.isReversed;
    m_view.order = order;
}

void WardrobePage::toggleSaved(const QString &character)
{
    if (m_saved.contains(character)) {
        m_saved.remove(character);
    } else {
        m_view.justStarred = character;
        m_saved.add({character});
    }
}

void WardrobePage::toggleFolder(const QString &id)
{
    const auto item = selected();
    if (!item) {
        return;
    }
    if (item->folders.contains(id)) {
        m_saved.removeFromFolder(item->character, id);
    } else {
        m_saved.add({item->character});
        m_saved.addToFolder(item->character, id);
    }
}

void WardrobePage::openTask(FolderTask task, const QString &folder)
{
    m_view.folderTask = task;
    m_view.taskFolder = folder;
    m_view.folderName.clear();
    const QList<wardrobe::Folder> &folders = m_saved.content().folders;
    if (const auto found = std::ranges::find(folders, folder, &wardrobe::Folder::id); found != folders.end()) {
        m_view.folderName = found->name;
    }
    m_screen.focus(task == FolderTask::Create || task == FolderTask::Look ? u"folder-name"_s : QString());
}

void WardrobePage::saveFolder()
{
    const bool isNew = m_view.folderTask == FolderTask::Create;
    if (const QString problem = folderProblem(m_saved, m_view.folderName, isNew ? QString() : m_view.taskFolder);
        !problem.isEmpty()) {
        m_note.say(problem);
        return;
    }
    if (isNew) {
        const auto id = m_saved.addFolder(m_view.folderName, m_room->server().url.toString(), u"folder"_s, u"blue"_s);
        if (id) {
            openFolder(*id);
        }
    } else {
        m_saved.renameFolder(m_view.taskFolder, m_view.folderName);
    }
    openTask(FolderTask::None, {});
}

void WardrobePage::deleteFolder(bool keepsCharacters)
{
    const QString id = m_view.taskFolder;
    openTask(FolderTask::None, {});
    if (m_view.folder == id) {
        m_view.folder = wardrobe::allFolders;
    }
    m_saved.deleteFolder(id, keepsCharacters);
}

void WardrobePage::openNickname()
{
    const auto item = selected();
    m_view.nickname = item && item->hasNickname ? item->name : QString();
    m_view.bar = Bar::Nickname;
    m_screen.focus(u"nickname"_s);
}

void WardrobePage::openForm()
{
    m_view.isAdding = true;
    m_view.addText.clear();
    const bool isInFolder = m_view.source == Source::Saved && m_view.folder != wardrobe::allFolders;
    m_view.addFolder = isInFolder ? m_view.folder : QString(wardrobe::noFolder);
    if (m_view.source != Source::Iniswaps) {
        m_screen.focus(u"add-text"_s);
    }
}

void WardrobePage::addNames()
{
    const QStringList names
        = m_view.source == Source::Iniswaps ? m_iniswaps : wardrobe::parseNames(m_view.addText, mostAddedNames);
    const qsizetype added = m_saved.add(names, m_view.addFolder);
    m_view.isAdding = false;
    m_screen.focus({});
    m_note.say(added == 1 ? tr("Added 1 character.") : tr("Added %1 characters.").arg(added));
}

void WardrobePage::show()
{
    m_knownCards.clear();
    m_groups = shownCards(m_view, *m_room, m_saved, m_iniswaps);
    showModel();
}

void WardrobePage::showView()
{
    if (m_view.isList != m_shownView.isList || m_view.source != m_shownView.source) {
        show();
        return;
    }
    if (!showsSameCards(m_view, m_shownView)) {
        m_groups = shownCards(m_view, *m_room, m_saved, m_iniswaps);
    }
    showModel();
}

void WardrobePage::showModel()
{
    m_shownView = m_view;
    ui::Model model
        = wardrobeModel(m_view, m_groups, *m_room, m_saved, m_iniswaps, QDateTime::currentDateTime(), m_knownCards);
    model.texts.insert(u"note"_s, m_note.text());
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_wardrobepage.cpp"
