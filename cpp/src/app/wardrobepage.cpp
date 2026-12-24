#include "app/wardrobepage.h"

#include "app/action.h"

#include <QDateTime>
#include <QGuiApplication>
#include <QStyleHints>

#include <algorithm>
#include <chrono>
#include <cmath>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using wardrobe::Item;
using wardrobe::Order;
using wardrobe::Source;
using Bar = WardrobeView::Bar;
using FolderTask = WardrobeView::FolderTask;

namespace {

constexpr std::chrono::seconds noteTime{5};

} // namespace

WardrobePage::WardrobePage(ui::Screen &screen, std::shared_ptr<Room> room, wardrobe::Wardrobe &saved,
                           media::MediaManager &media, Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_room(std::move(room)), m_saved(saved), m_media(media), m_pictures(pictures)
{
    m_noteTimer.setSingleShot(true);
    m_noteTimer.setInterval(noteTime);
    connect(&m_noteTimer, &QTimer::timeout, this, [this] {
        m_view.note.clear();
        showView();
    });
    connect(&m_screen, &ui::Screen::valueEdited, this, &WardrobePage::edit);
    connect(&m_screen, &ui::Screen::actionRequested, this, &WardrobePage::run);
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

const QHash<QString, WardrobePage::Command> &WardrobePage::commands()
{
    using Page = WardrobePage;
    static const QHash<QString, Command> commands{
        {u"press"_s, [](Page &page, const QString &character) { page.press(character); }},
        {u"star"_s, [](Page &page, const QString &character) { page.toggleSaved(character); }},
        {u"source"_s, [](Page &page, const QString &name) { page.openSource(name); }},
        {u"folder"_s, [](Page &page, const QString &id) { page.openFolder(id); }},
        {u"sort"_s, [](Page &page, const QString &name) { page.sortBy(name); }},
        {u"layout"_s, [](Page &page, const QString &name) { page.m_view.isList = name == u"list"; }},
        {u"taken"_s, [](Page &page, const QString &) { page.m_view.showsTaken = !page.m_view.showsTaken; }},
        {u"search-clear"_s,
         [](Page &page, const QString &) {
             page.m_view.search.clear();
             page.m_screen.focus(u"search"_s);
         }},
        {u"watch"_s, [](Page &page, const QString &) { page.m_room->watch(); }},
        {u"take-off"_s, [](Page &page, const QString &) { page.takeOff(); }},
        {u"do-take-off"_s, [](Page &page, const QString &) { page.takeOff(); }},
        {u"do-pick"_s,
         [](Page &page, const QString &) {
             if (const auto item = page.selected()) {
                 page.pick(*item);
             }
         }},
        {u"do-wear"_s,
         [](Page &page, const QString &) {
             if (const auto item = page.selected()) {
                 page.wear(item->character);
             }
         }},
        {u"do-folders"_s,
         [](Page &page, const QString &) {
             page.m_view.bar = page.m_view.bar == Bar::Folders ? Bar::Actions : Bar::Folders;
         }},
        {u"do-nickname"_s, [](Page &page, const QString &) { page.openNickname(); }},
        {u"do-remove"_s, [](Page &page, const QString &) { page.m_view.bar = Bar::Remove; }},
        {u"bar-close"_s, [](Page &page, const QString &) { page.m_view.bar = Bar::Actions; }},
        {u"in-folder"_s, [](Page &page, const QString &id) { page.toggleFolder(id); }},
        {u"nickname-save"_s,
         [](Page &page, const QString &) {
             page.m_view.bar = Bar::Actions;
             page.m_saved.setNickname(page.m_view.selected, page.m_view.nickname);
         }},
        {u"nickname-clear"_s,
         [](Page &page, const QString &) {
             page.m_view.bar = Bar::Actions;
             page.m_saved.setNickname(page.m_view.selected, {});
         }},
        {u"remove"_s,
         [](Page &page, const QString &) {
             page.m_view.bar = Bar::Actions;
             page.m_saved.remove(page.m_view.selected);
         }},
        {u"folder-new"_s, [](Page &page, const QString &) { page.openTask(FolderTask::Create, {}); }},
        {u"folder-look"_s, [](Page &page, const QString &id) { page.openTask(FolderTask::Look, id); }},
        {u"folder-delete"_s, [](Page &page, const QString &id) { page.openTask(FolderTask::Delete, id); }},
        {u"folder-save"_s, [](Page &page, const QString &) { page.saveFolder(); }},
        {u"folder-cancel"_s, [](Page &page, const QString &) { page.openTask(FolderTask::None, {}); }},
        {u"folder-icon"_s,
         [](Page &page, const QString &icon) { page.m_saved.setFolderIcon(page.m_view.taskFolder, icon); }},
        {u"folder-color"_s,
         [](Page &page, const QString &color) { page.m_saved.setFolderColor(page.m_view.taskFolder, color); }},
        {u"folder-delete-all"_s, [](Page &page, const QString &) { page.deleteFolder(false); }},
        {u"folder-delete-keep"_s, [](Page &page, const QString &) { page.deleteFolder(true); }},
        {u"add-open"_s, [](Page &page, const QString &) { page.openForm(); }},
        {u"add-close"_s, [](Page &page, const QString &) { page.m_view.isAdding = false; }},
        {u"add-save"_s, [](Page &page, const QString &) { page.addNames(); }},
    };
    return commands;
}

void WardrobePage::run(const QString &action)
{
    const Action parsed = parseAction(action);
    if (const Command command = commands().value(parsed.name)) {
        m_view.justStarred.clear();
        command(*this, parsed.argument);
        showView();
    }
}

void WardrobePage::edit(const QString &name, const QString &value)
{
    m_view.justStarred.clear();
    if (name == u"search.text") {
        m_view.search = value;
    } else if (name == u"nickname") {
        m_view.nickname = value;
    } else if (name == u"folder.name") {
        m_view.folderName = value;
    } else if (name == u"add.text") {
        m_view.addText = value;
    } else if (name == u"add.folder") {
        m_view.addFolder = value;
    }
    showView();
}

void WardrobePage::useKey(QKeyEvent *event)
{
    const QString focused = m_screen.focusedId();
    bool isUsed = false;
    if (event->key() == Qt::Key_Escape) {
        isUsed = closeNearest();
    } else if (!m_view.isAdding && (focused.isEmpty() || focused == u"search")) {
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
    const QString text = event.text();
    const bool isCommand = (event.modifiers() & (Qt::ControlModifier | Qt::AltModifier | Qt::MetaModifier)) != 0;
    if (isTyping || isCommand || text.trimmed().isEmpty() || !text.front().isPrint()) {
        return false;
    }
    m_view.search += text;
    m_screen.focus(u"search"_s);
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
    } else if (!m_view.search.isEmpty()) {
        m_view.search.clear();
    } else if (!m_view.selected.isEmpty()) {
        select({});
    } else if (!isTyping) {
        return false;
    }
    m_screen.focus({});
    return true;
}

void WardrobePage::say(const QString &text)
{
    m_view.note = text;
    m_noteTimer.start();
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
    m_media.get({.name = address, .otherSpellings = {}, .group = media::Group::Exact})
        .then(this, [this, address](const media::MediaResult &found) {
            if (address == m_iniswapsAddress) {
                m_iniswaps = found ? wardrobe::parseServerList(found->bytes) : QStringList();
                show();
            }
        });
}

void WardrobePage::findPicture(const QString &name)
{
    m_pictures.show(m_screen, name, QUrl(name), media::Group::CharacterIcon);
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
    const QList<Item> all = items();
    const auto found = std::ranges::find(all, m_view.selected, &Item::character);
    return found != all.end() ? std::optional(*found) : std::nullopt;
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
    const QList<Item> all = items();
    if (all.isEmpty()) {
        return;
    }
    const auto found = std::ranges::find(all, m_view.selected, &Item::character);
    const qsizetype place = std::distance(all.begin(), found);
    const bool isForward = key == Qt::Key_Right || key == Qt::Key_Down;
    const qsizetype step = isForward ? 1 : -1;
    qsizetype next = found == all.end() ? 0 : std::clamp<qsizetype>(place + step, 0, all.size() - 1);
    const auto placeOf
        = [this, &all](qsizetype card) { return m_screen.placeOf(cardId(all.at(card))).value_or(QRectF()).center(); };
    if (found != all.end() && (key == Qt::Key_Up || key == Qt::Key_Down)) {
        const QPointF from = placeOf(place);
        while (next + step >= 0 && next + step < all.size() && qFuzzyCompare(placeOf(next).y(), from.y())) {
            next += step;
        }
        // In the next row now, so along it to what is closest.
        const double row = placeOf(next).y();
        const auto distance = [&placeOf, &from](qsizetype card) { return std::abs(placeOf(card).x() - from.x()); };
        while (next + step >= 0 && next + step < all.size() && qFuzzyCompare(placeOf(next + step).y(), row)
               && distance(next + step) < distance(next)) {
            next += step;
        }
        if (qFuzzyCompare(row, from.y())) {
            next = place;
        }
    }
    select(all.at(next).character);
    m_screen.reveal(cardId(all.at(next)));
}

void WardrobePage::press(const QString &character)
{
    const bool isDouble = m_lastPressed == character && m_sincePress.isValid()
        && m_sincePress.elapsed() < QGuiApplication::styleHints()->mouseDoubleClickInterval();
    // A third click is the first of the next pair.
    m_lastPressed = isDouble ? QString() : character;
    m_sincePress.start();
    m_screen.focus({});
    select(character);
    const auto item = selected();
    if (!item) {
        return;
    }
    if (m_view.source == Source::Characters && isFree(*item, *m_room)) {
        // The second click of a pair would only ask for it again.
        if (!isDouble) {
            pick(*item);
        }
    } else if (isDouble) {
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
        say(isTaken ? tr("%1 is taken, so it is worn as an iniswap.").arg(item.character)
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
            say(tr("Every character is taken, so there is none to wear %1 over.").arg(character));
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
        say(tr("Back to %1.").arg(m_room->characterName()));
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
    if (const auto known = std::ranges::find(folders, folder, &wardrobe::Folder::id); known != folders.end()) {
        m_view.folderName = known->name;
    }
    m_screen.focus(task == FolderTask::Create || task == FolderTask::Look ? u"folder-name"_s : QString());
}

void WardrobePage::saveFolder()
{
    const bool isNew = m_view.folderTask == FolderTask::Create;
    if (const QString problem = folderProblem(m_saved, m_view.folderName, isNew ? QString() : m_view.taskFolder);
        !problem.isEmpty()) {
        say(problem);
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
    say(added == 1 ? tr("Added 1 character.") : tr("Added %1 characters.").arg(added));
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
    const QStringList changed{m_shownView.selected, m_shownView.justStarred, m_view.selected, m_view.justStarred};
    m_knownCards.removeIf(
        [&changed](const auto &card) { return changed.contains(card.value().value(u"character"_s)); });
    showModel();
}

void WardrobePage::showModel()
{
    m_shownView = m_view;
    m_screen.setModel(
        wardrobeModel(m_view, m_groups, *m_room, m_saved, m_iniswaps, QDateTime::currentDateTime(), m_knownCards));
}

} // namespace ao::app

#include "moc_wardrobepage.cpp"
