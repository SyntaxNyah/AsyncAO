// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/wardrobeview.h"

#include "ui/flag.h"

#include <QCoreApplication>

#include <algorithm>
#include <array>
#include <chrono>
#include <tuple>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;
using wardrobe::Folder;
using wardrobe::Item;
using wardrobe::Order;
using wardrobe::Source;

namespace {

struct Text
{
    Q_DECLARE_TR_FUNCTIONS(Wardrobe)
};

// What the player can choose for a folder. The theme says what each of them looks like.
constexpr std::array folderIcons{"folder", "star", "shield", "scales", "person", "heart"};
constexpr std::array folderColors{"blue", "green", "yellow", "orange", "red", "pink", "purple", "grey"};

QString oneOf(const auto &names, const QString &name, const QString &usual)
{
    return std::ranges::contains(names, name, [](const char *known) { return QLatin1StringView(known); }) ? name
                                                                                                          : usual;
}

QString iconNameOf(const QString &icon)
{
    return oneOf(folderIcons, icon, u"folder"_s);
}

QString colorOf(const QString &color)
{
    return oneOf(folderColors, color, u"blue"_s);
}

QString countOf(qsizetype characters)
{
    return characters == 1 ? Text::tr("1 character") : Text::tr("%1 characters").arg(characters);
}

const Folder *find(const QList<Folder> &folders, const QString &id)
{
    const auto found = std::ranges::find(folders, id, &Folder::id);
    return found != folders.end() ? &*found : nullptr;
}

QString lastWorn(const QDateTime &when, const QDateTime &now)
{
    using namespace std::chrono;
    if (!when.isValid()) {
        return Text::tr("Never");
    }
    const auto passed = std::max(now - when, 0ms);
    if (passed < 1min) {
        return Text::tr("Just now");
    }
    if (passed < 1h) {
        return Text::tr("%1 min ago").arg(duration_cast<minutes>(passed).count());
    }
    if (passed < days(1)) {
        return Text::tr("%1 h ago").arg(duration_cast<hours>(passed).count());
    }
    if (passed < weeks(1)) {
        return Text::tr("%1 d ago").arg(duration_cast<days>(passed).count());
    }
    return Text::tr("%1 wk ago").arg(duration_cast<weeks>(passed).count());
}

// The name of its first folder, and how many others there are.
QString foldersOf(const Item &item, const QList<Folder> &folders)
{
    if (!item.isSaved) {
        return {};
    }
    const Folder *first = item.folders.isEmpty() ? nullptr : find(folders, item.folders.constFirst());
    if (first == nullptr) {
        return Text::tr("Unfiled");
    }
    return item.folders.size() == 1 ? first->name : u"%1 +%2"_s.arg(first->name).arg(item.folders.size() - 1);
}

class ModelMaker
{
public:
    ModelMaker(const WardrobeView &view, const QList<wardrobe::Group> &groups, const Room &room,
               const wardrobe::Wardrobe &saved, const QStringList &iniswaps, const QDateTime &now, KnownCards &known)
        : m_view(view), m_groups(groups), m_room(room), m_saved(saved), m_iniswaps(iniswaps), m_now(now), m_known(known)
    {
    }

    Q_DISABLE_COPY_MOVE(ModelMaker)
    ~ModelMaker() = default;

    ui::Model make()
    {
        addPlayer();
        addDrawer();
        addToolbar();
        addCards();
        addBar();
        addForm();
        set(u"server"_s, m_room.server().name);
        set(u"entered"_s, flag(m_room.hasEntered()));
        set(u"can.watch"_s, flag(!m_room.hasEntered() || m_room.character()));
        return m_model;
    }

private:
    using Entry = ui::Model::Entry;

    void set(const QString &name, const QString &value) { m_model.texts.insert(name, value); }
    void setField(const QString &name, const QString &value) { m_model.fields.insert(name, value); }
    void add(const QString &list, const Entry &entry) { m_model.lists.append(list, entry); }
    [[nodiscard]] const QList<Folder> &folders() const { return m_saved.content().folders; }

    // The address is the picture's name on the page, so another server never gets this one's.
    [[nodiscard]] QString iconOf(const QString &character) const
    {
        return m_room.assets().characterIcon(character).toString();
    }

    void addPlayer();
    void addDrawer();
    void addFolder(const Folder &folder, qsizetype count, bool isOwn);
    void addToolbar();
    void addCards();
    [[nodiscard]] Entry card(const Item &item) const;
    [[nodiscard]] QString emptyText() const;
    void addBar();
    void addActions(const Item &item);
    void addForm();

    const WardrobeView &m_view;
    const QList<wardrobe::Group> &m_groups;
    const Room &m_room;
    const wardrobe::Wardrobe &m_saved;
    const QStringList &m_iniswaps;
    const QDateTime &m_now;
    KnownCards &m_known;
    ui::Model m_model;
};

void ModelMaker::addPlayer()
{
    const QString ownCharacter = m_room.characterName();
    const QString worn = m_room.worn();
    QString name = ownCharacter;
    QString text = Text::tr("Your character");
    if (!worn.isEmpty()) {
        name = ownCharacter.isEmpty() ? worn : ownCharacter;
        text = ownCharacter.isEmpty() ? Text::tr("Worn while spectating") : Text::tr("Wearing %1").arg(worn);
    } else if (ownCharacter.isEmpty()) {
        name = m_room.hasEntered() ? Text::tr("Spectating") : Text::tr("No character yet");
        text = m_room.hasEntered() ? Text::tr("Pick a character to play") : Text::tr("Pick one to join in");
    }
    const QString shown = worn.isEmpty() ? ownCharacter : worn;
    set(u"you.name"_s, name);
    set(u"you.text"_s, text);
    set(u"you.shown"_s, shown);
    set(u"you.initials"_s, shown.left(2));
    set(u"you.icon"_s, shown.isEmpty() ? QString() : iconOf(shown));
    set(u"you.worn"_s, worn);
}

void ModelMaker::addFolder(const Folder &folder, qsizetype count, bool isOwn)
{
    const bool isOpen = m_view.source == Source::Saved && m_view.folder == folder.id;
    const bool isTask = isOwn && m_view.taskFolder == folder.id;
    add(u"drawer"_s,
        {{u"kind"_s, u"row"_s},
         {u"element"_s, u"folder-%1"_s.arg(m_model.lists.value(u"drawer"_s).size())},
         {u"row"_s, folder.id},
         {u"id"_s, folder.id},
         {u"name"_s, folder.name},
         {u"icon"_s, iconNameOf(folder.icon)},
         {u"color"_s, colorOf(folder.color)},
         {u"count"_s, QString::number(count)},
         {u"open"_s, flag(isOpen)},
         {u"own"_s, flag(isOwn)},
         {u"here"_s, flag(isOwn && !folder.server.isEmpty() && folder.server == m_room.server().url.toString())}});
    if (isTask && m_view.folderTask == WardrobeView::FolderTask::Look) {
        add(u"drawer"_s, {{u"kind"_s, u"look"_s}});
    } else if (isTask && m_view.folderTask == WardrobeView::FolderTask::Delete) {
        add(u"drawer"_s,
            {{u"kind"_s, u"delete"_s},
             {u"name"_s, folder.name},
             {u"with"_s, count == 0 ? Text::tr("Delete folder") : Text::tr("Delete with its %1").arg(countOf(count))},
             {u"filled"_s, flag(count > 0)}});
    }
}

void ModelMaker::addDrawer()
{
    const auto serverRow = [this](const QString &name, Source source, const QString &id, const QString &icon,
                                  const QString &color, qsizetype count) {
        add(u"drawer"_s,
            {{u"kind"_s, u"row"_s},
             {u"element"_s, id},
             {u"row"_s, id},
             {u"name"_s, name},
             {u"icon"_s, icon},
             {u"color"_s, color},
             {u"count"_s, QString::number(count)},
             {u"open"_s, flag(m_view.source == source)}});
    };
    add(u"drawer"_s, {{u"kind"_s, u"head"_s}, {u"name"_s, Text::tr("This server")}});
    serverRow(Text::tr("Characters"), Source::Characters, u"characters"_s, u"person"_s, u"blue"_s,
              m_room.characters().size());
    if (!m_iniswaps.isEmpty()) {
        serverRow(Text::tr("Iniswaps"), Source::Iniswaps, u"iniswaps"_s, u"folder"_s, u"grey"_s, m_iniswaps.size());
    }

    QHash<QString, qsizetype> counts;
    for (const wardrobe::Entry &entry : m_saved.content().entries) {
        for (const QString &folder : entry.folders) {
            ++counts[folder];
        }
        if (entry.folders.isEmpty()) {
            ++counts[wardrobe::noFolder];
        }
    }
    add(u"drawer"_s, {{u"kind"_s, u"head"_s}, {u"name"_s, Text::tr("My folders")}});
    addFolder({.id = wardrobe::allFolders,
               .name = Text::tr("All favourites"),
               .server = {},
               .icon = u"star"_s,
               .color = u"yellow"_s,
               .image = {}},
              m_saved.content().entries.size(), false);
    for (const Folder &folder : folders()) {
        addFolder(folder, counts.value(folder.id), true);
    }
    addFolder({.id = wardrobe::noFolder,
               .name = Text::tr("Unfiled"),
               .server = {},
               .icon = u"folder"_s,
               .color = u"grey"_s,
               .image = {}},
              counts.value(wardrobe::noFolder), false);
    const bool isCreating = m_view.folderTask == WardrobeView::FolderTask::Create;
    add(u"drawer"_s, {{u"kind"_s, isCreating ? u"create"_s : u"new"_s}});

    setField(u"folder.name"_s, m_view.folderName);
    if (m_view.folderTask == WardrobeView::FolderTask::Look) {
        const Folder *folder = find(folders(), m_view.taskFolder);
        for (const char *icon : folderIcons) {
            const QString id = QString::fromLatin1(icon);
            add(u"icons"_s, {{u"id"_s, id}, {u"on"_s, flag(folder != nullptr && iconNameOf(folder->icon) == id)}});
        }
        for (const char *color : folderColors) {
            const QString id = QString::fromLatin1(color);
            add(u"colors"_s, {{u"id"_s, id}, {u"on"_s, flag(folder != nullptr && colorOf(folder->color) == id)}});
        }
    }
    const bool isNaming = isCreating || m_view.folderTask == WardrobeView::FolderTask::Look;
    // An empty field is no mistake yet.
    set(u"folder.problem"_s,
        isNaming && !m_view.folderName.trimmed().isEmpty()
            ? folderProblem(m_saved, m_view.folderName, isCreating ? QString() : m_view.taskFolder)
            : QString());
}

void ModelMaker::addToolbar()
{
    m_model.searches.insert(u"wardrobe.search"_s, m_view.search);
    set(u"wardrobe.search.any"_s, flag(!m_view.search.isEmpty()));
    set(u"as.list"_s, flag(m_view.isList));
    set(u"as.grid"_s, flag(!m_view.isList));
    set(u"source"_s,
        m_view.source == Source::Characters     ? u"characters"_s
            : m_view.source == Source::Iniswaps ? u"iniswaps"_s
                                                : u"saved"_s);
    set(u"shows.taken"_s, flag(m_view.showsTaken));
    qsizetype count = 0;
    for (const wardrobe::Group &group : m_groups) {
        count += group.items.size();
    }
    set(u"count"_s, countOf(count));

    const bool isSaved = m_view.source == Source::Saved;
    const auto sort = [this](const QString &id, const QString &name, Order order) {
        const bool isOn = m_view.order == order;
        add(u"sorts"_s,
            {{u"id"_s, id}, {u"name"_s, name}, {u"on"_s, flag(isOn)}, {u"reversed"_s, flag(m_view.isReversed)}});
    };
    sort(u"custom"_s, isSaved ? Text::tr("Custom") : Text::tr("Server order"), Order::Custom);
    sort(u"name"_s, Text::tr("Name"), Order::Name);
    if (isSaved) {
        sort(u"worn"_s, Text::tr("Last worn"), Order::LastWorn);
        sort(u"folder"_s, Text::tr("Folder"), Order::Folder);
    }
}

ui::Model::Entry ModelMaker::card(const Item &item) const
{
    const bool isWorn = !m_room.worn().isEmpty() && item.character.compare(m_room.worn(), Qt::CaseInsensitive) == 0;
    const bool isTaken = !isWorn && isTakenByOther(item, m_room);
    const bool isSelected = item.character == m_view.selected;
    return {{u"kind"_s, u"card"_s},
            {u"element"_s, cardId(item)},
            {u"character"_s, item.character},
            {u"name"_s, item.name},
            {u"real"_s, item.hasNickname ? item.character : QString()},
            {u"icon"_s, iconOf(item.character)},
            {u"initials"_s, item.character.left(2)},
            {u"selected"_s, flag(isSelected)},
            {u"taken"_s, flag(isTaken)},
            {u"badge"_s,
             isWorn                    ? Text::tr("Wearing")
                 : isOwn(item, m_room) ? Text::tr("You")
                                       : QString()},
            {u"saved"_s, flag(item.isSaved)},
            {u"starred"_s, flag(item.isSaved && item.character == m_view.justStarred)},
            // What only the list has.
            {u"folders"_s, m_view.isList ? foldersOf(item, folders()) : QString()},
            {u"worn"_s, m_view.isList && m_view.source == Source::Saved ? lastWorn(item.lastWorn, m_now) : QString()}};
}

QString ModelMaker::emptyText() const
{
    if (!m_view.search.trimmed().isEmpty()) {
        return Text::tr("No characters match.");
    }
    switch (m_view.source) {
    case Source::Characters:
        return m_room.characters().isEmpty() ? Text::tr("This server has no characters. You can still spectate.")
                                             : Text::tr("Every character is taken.");
    case Source::Iniswaps:
        return Text::tr("This server publishes no iniswaps.ini.");
    case Source::Saved:
        break;
    }
    if (!m_saved.isLoaded()) {
        return Text::tr("Loading your Wardrobe …");
    }
    return m_view.folder == wardrobe::allFolders
        ? Text::tr("Your Wardrobe is empty. Use Add to save characters, or the stars of the server's characters.")
        : Text::tr("This folder is empty. Fill it with Add, or with Folders… below a character.");
}

void ModelMaker::addCards()
{
    QList<Entry> cards;
    for (const wardrobe::Group &group : m_groups) {
        if (group.folder) {
            const Folder *folder = find(folders(), *group.folder);
            const QString name = folder != nullptr ? folder->name : Text::tr("Unfiled");
            cards.append({{u"kind"_s, u"head"_s},
                          {u"name"_s, name},
                          {u"count"_s, QString::number(group.items.size())},
                          {u"color"_s, folder != nullptr ? colorOf(folder->color) : u"grey"_s}});
        }
        for (const Item &item : group.items) {
            // These look different as soon as the player goes on.
            if (item.character == m_view.selected || item.character == m_view.justStarred) {
                cards.append(card(item));
                continue;
            }
            auto found = m_known.find(item.id);
            if (found == m_known.end()) {
                found = m_known.insert(item.id, card(item));
            }
            cards.append(*found);
        }
    }
    m_model.lists.insert(u"cards"_s, cards);
    set(u"empty"_s, cards.isEmpty() ? emptyText() : QString());
}

void ModelMaker::addActions(const Item &item)
{
    enum class Kind { Main, Other, Risky };
    const auto action = [this](const QString &id, const QString &name, Kind kind = Kind::Other) {
        add(u"actions"_s,
            {{u"id"_s, id},
             {u"name"_s, name},
             {u"main"_s, flag(kind == Kind::Main)},
             {u"risky"_s, flag(kind == Kind::Risky)}});
    };
    const QString &worn = m_room.worn();
    const bool canPick = isFree(item, m_room);
    if (canPick) {
        action(u"pick"_s, m_room.character() ? Text::tr("Switch to character") : Text::tr("Pick character"),
               Kind::Main);
    }
    const Kind next = canPick ? Kind::Other : Kind::Main;
    if (!worn.isEmpty() && item.character.compare(worn, Qt::CaseInsensitive) == 0) {
        action(u"take-off"_s, Text::tr("Take off"), next);
    } else if (!isOwn(item, m_room)) {
        action(u"wear"_s, Text::tr("Wear as iniswap"), next);
    } else if (!worn.isEmpty()) {
        action(u"take-off"_s, Text::tr("Back to this character"), next);
    }
    if (!m_saved.isLoaded()) {
        return;
    }
    action(u"folders"_s, item.isSaved ? Text::tr("Folders…") : Text::tr("Add to a folder…"));
    if (item.isSaved) {
        if (m_view.source == Source::Saved) {
            action(u"nickname"_s, Text::tr("Nickname…"));
        }
        action(u"remove"_s, Text::tr("Remove…"), Kind::Risky);
    }
}

void ModelMaker::addBar()
{
    const Item *selected = nullptr;
    for (const wardrobe::Group &group : m_groups) {
        const auto found = std::ranges::find(group.items, m_view.selected, &Item::character);
        if (found != group.items.end()) {
            selected = &*found;
            break;
        }
    }
    if (selected == nullptr) {
        set(u"bar"_s, u"hint"_s);
        set(u"hint"_s,
            m_view.source == Source::Characters
                ? Text::tr("Click a free character to play it. Double-click a taken one to wear it as an iniswap.")
                : Text::tr("Select a character to see what you can do with it. Double-click wears it."));
        return;
    }
    set(u"selected.name"_s, selected->name);
    set(u"selected.character"_s, selected->character);
    set(u"selected.real"_s, selected->hasNickname ? selected->character : QString());
    switch (m_view.bar) {
    case WardrobeView::Bar::Nickname:
        set(u"bar"_s, u"nickname"_s);
        setField(u"nickname"_s, m_view.nickname);
        set(u"nickname.has"_s, flag(selected->hasNickname));
        return;
    case WardrobeView::Bar::Remove:
        set(u"bar"_s, u"remove"_s);
        return;
    case WardrobeView::Bar::Folders:
        for (const Folder &folder : folders()) {
            add(u"choices"_s,
                {{u"id"_s, folder.id},
                 {u"name"_s, folder.name},
                 {u"icon"_s, iconNameOf(folder.icon)},
                 {u"color"_s, colorOf(folder.color)}});
            set(u"in-folder."_s + folder.id, flag(selected->folders.contains(folder.id)));
        }
        set(u"menu"_s, u"true"_s);
        set(u"menu.empty"_s, flag(folders().isEmpty()));
        break;
    case WardrobeView::Bar::Actions:
        break;
    }
    set(u"bar"_s, u"actions"_s);
    addActions(*selected);
}

void ModelMaker::addForm()
{
    set(u"add"_s, flag(m_view.isAdding));
    if (!m_view.isAdding) {
        return;
    }
    setField(u"add.text"_s, m_view.addText);
    set(u"add.folder"_s, m_view.addFolder);
    add(u"targets"_s, {{u"id"_s, QString(wardrobe::noFolder)}, {u"name"_s, Text::tr("Unfiled")}});
    for (const Folder &folder : folders()) {
        add(u"targets"_s, {{u"id"_s, folder.id}, {u"name"_s, folder.name}});
    }
    const bool isImport = m_view.source == Source::Iniswaps;
    const QStringList names = isImport ? m_iniswaps : wardrobe::parseNames(m_view.addText, mostAddedNames);
    const wardrobe::Slots characters(m_room.characters());
    qsizetype fresh = 0;
    for (const QString &name : names) {
        const bool isSaved = m_saved.contains(name);
        fresh += isSaved ? 0 : 1;
        if (!isImport) {
            const QString id = QString::number(m_model.lists.value(u"names"_s).size());
            setField(u"add.name."_s + id, name);
            add(u"names"_s,
                {{u"id"_s, id},
                 {u"icon"_s, addedIconName(name)},
                 {u"saved"_s, flag(isSaved)},
                 {u"about"_s,
                  isSaved                     ? Text::tr("Already saved")
                      : characters.find(name) ? Text::tr("On this server")
                                              : Text::tr("Iniswap")}});
        }
    }
    set(u"add.import"_s,
        isImport ? Text::tr("This server's iniswaps.ini has %1 that you have not saved.").arg(countOf(fresh))
                 : QString());
    set(u"add.fresh"_s, flag(fresh > 0));
    set(u"add.label"_s, Text::tr("Add %1").arg(countOf(fresh)));
}

} // namespace

QString addedIconName(const QString &character)
{
    return u"wardrobe.added:%1"_s.arg(qHash(character, QHashSeed::globalSeed()));
}

QList<wardrobe::Group> shownCards(const WardrobeView &view, const Room &room, const wardrobe::Wardrobe &saved,
                                  const QStringList &iniswaps)
{
    wardrobe::Query query{.source = view.source,
                          .folder = view.folder,
                          .search = view.search,
                          .order = view.order,
                          .isReversed = view.isReversed,
                          .hidden = {}};
    if (view.source == Source::Characters && !view.showsTaken) {
        for (int i = 0; i < room.characters().size(); ++i) {
            if (room.isTaken(i) && room.character() != i) {
                query.hidden.insert(i);
            }
        }
    }
    return shownGroups(saved.content(), wardrobe::Slots(room.characters()), iniswaps, query);
}

bool isOwn(const Item &item, const Room &room)
{
    return item.slot && room.character() == item.slot;
}

bool isTakenByOther(const Item &item, const Room &room)
{
    return item.slot && !isOwn(item, room) && room.isTaken(*item.slot);
}

bool isFree(const Item &item, const Room &room)
{
    return item.slot && !isOwn(item, room) && !room.isTaken(*item.slot);
}

QString folderProblem(const wardrobe::Wardrobe &saved, const QString &name, const QString &id)
{
    for (const QString &reserved : {Text::tr("All favourites"), Text::tr("Unfiled")}) {
        if (name.trimmed().compare(reserved, Qt::CaseInsensitive) == 0) {
            return Text::tr("That name belongs to a built-in list.");
        }
    }
    const auto problem = saved.problemWith(name, id);
    if (!problem) {
        return {};
    }
    switch (*problem) {
    case wardrobe::NameProblem::Empty:
        return Text::tr("Give the folder a name.");
    case wardrobe::NameProblem::Taken:
        return Text::tr("You already have a folder with that name.");
    case wardrobe::NameProblem::TooMany:
        break;
    }
    return Text::tr("There is no room for more folders.");
}

QString cardId(const Item &item)
{
    return u"card-"_s + item.id;
}

bool showsSameCards(const WardrobeView &view, const WardrobeView &other)
{
    const auto cardsOf = [](const WardrobeView &view) {
        return std::tie(view.source, view.folder, view.search, view.order, view.isReversed, view.isList,
                        view.showsTaken);
    };
    return cardsOf(view) == cardsOf(other);
}

ui::Model wardrobeModel(const WardrobeView &view, const QList<wardrobe::Group> &groups, const Room &room,
                        const wardrobe::Wardrobe &saved, const QStringList &iniswaps, const QDateTime &now,
                        KnownCards &known)
{
    return ModelMaker(view, groups, room, saved, iniswaps, now, known).make();
}

} // namespace ao::app
