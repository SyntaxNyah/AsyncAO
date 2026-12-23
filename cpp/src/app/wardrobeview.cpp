#include "app/wardrobeview.h"

#include <QCoreApplication>

#include <algorithm>
#include <array>
#include <chrono>
#include <tuple>

namespace ao::app {

using namespace Qt::StringLiterals;
using wardrobe::Folder;
using wardrobe::Item;
using wardrobe::Order;
using wardrobe::Source;

namespace {

struct Text
{
    Q_DECLARE_TR_FUNCTIONS(Wardrobe)
};

struct Choice
{
    const char *id;
    // A letter of the icon font.
    const char *letter;
};
constexpr std::array folderIcons{Choice{.id = "folder", .letter = "F"}, Choice{.id = "star", .letter = "S"},
                                 Choice{.id = "shield", .letter = "E"}, Choice{.id = "scales", .letter = "b"},
                                 Choice{.id = "person", .letter = "P"}, Choice{.id = "heart", .letter = "H"}};
constexpr std::array folderColors{"blue", "green", "yellow", "orange", "red", "pink", "purple", "grey"};

QString flag(bool isOn)
{
    return isOn ? u"true"_s : QString();
}

QString letterOf(const QString &icon)
{
    const auto known = std::ranges::find_if(
        folderIcons, [&icon](const Choice &choice) { return icon == QLatin1StringView(choice.id); });
    return QString::fromLatin1(known != folderIcons.end() ? known->letter : folderIcons.front().letter);
}

QString colorOf(const QString &color)
{
    const bool isKnown
        = std::ranges::any_of(folderColors, [&color](const char *known) { return color == QLatin1StringView(known); });
    return isKnown ? color : u"blue"_s;
}

QString countOf(qsizetype characters)
{
    return characters == 1 ? Text::tr("1 character") : Text::tr("%1 characters").arg(characters);
}

const Folder *find(const QList<Folder> &folders, const QString &id)
{
    const auto known = std::ranges::find(folders, id, &Folder::id);
    return known != folders.end() ? &*known : nullptr;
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
               const wardrobe::Wardrobe &saved, const QStringList &iniswaps, const QDateTime &now,
               const std::optional<KeptCards> &kept)
        : m_view(view), m_groups(groups), m_room(room), m_saved(saved), m_iniswaps(iniswaps), m_now(now), m_kept(kept)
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
        set(u"note"_s, m_view.note);
        set(u"server"_s, m_room.server().name);
        set(u"entered"_s, flag(m_room.hasEntered()));
        set(u"can.watch"_s, flag(!m_room.hasEntered() || m_room.character()));
        return m_model;
    }

private:
    using Entry = ui::Model::Entry;

    void set(const QString &name, const QString &value) { m_model.texts.insert(name, value); }
    QList<Entry> &list(const QString &name) { return m_model.lists[name]; }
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
    [[nodiscard]] Entry card(const Item &item, qsizetype place) const;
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
    const std::optional<KeptCards> &m_kept;
    ui::Model m_model;
};

void ModelMaker::addPlayer()
{
    const QString own = m_room.characterName();
    const QString worn = m_room.worn();
    QString name = own;
    QString text = Text::tr("Your character");
    if (!worn.isEmpty()) {
        name = own.isEmpty() ? worn : own;
        text = own.isEmpty() ? Text::tr("Worn while spectating") : Text::tr("Wearing %1").arg(worn);
    } else if (own.isEmpty()) {
        name = m_room.hasEntered() ? Text::tr("Spectating") : Text::tr("No character yet");
        text = m_room.hasEntered() ? Text::tr("Pick a character to play") : Text::tr("Pick one to join in");
    }
    const QString shown = worn.isEmpty() ? own : worn;
    set(u"you.name"_s, name);
    set(u"you.text"_s, text);
    set(u"you.shown"_s, shown);
    set(u"you.initials"_s, shown.left(2));
    set(u"you.icon"_s, shown.isEmpty() ? QString() : iconOf(shown));
    set(u"you.worn"_s, worn);
}

void ModelMaker::addFolder(const Folder &folder, qsizetype count, bool isOwn)
{
    QList<Entry> &rows = list(u"drawer"_s);
    const bool isOpen = m_view.source == Source::Saved && m_view.folder == folder.id;
    const bool isTask = isOwn && m_view.taskFolder == folder.id;
    rows.append(
        {{u"kind"_s, u"row"_s},
         {u"element"_s, u"folder-%1"_s.arg(rows.size())},
         {u"action"_s, u"folder(%1)"_s.arg(folder.id)},
         {u"id"_s, folder.id},
         {u"name"_s, folder.name},
         {u"letter"_s, letterOf(folder.icon)},
         {u"color"_s, colorOf(folder.color)},
         {u"count"_s, QString::number(count)},
         {u"open"_s, flag(isOpen)},
         {u"own"_s, flag(isOwn)},
         {u"here"_s, flag(isOwn && !folder.server.isEmpty() && folder.server == m_room.server().url.toString())}});
    if (isTask && m_view.folderTask == WardrobeView::FolderTask::Look) {
        rows.append({{u"kind"_s, u"look"_s}});
    } else if (isTask && m_view.folderTask == WardrobeView::FolderTask::Delete) {
        rows.append(
            {{u"kind"_s, u"delete"_s},
             {u"name"_s, folder.name},
             {u"with"_s, count == 0 ? Text::tr("Delete folder") : Text::tr("Delete with its %1").arg(countOf(count))},
             {u"filled"_s, flag(count > 0)}});
    }
}

void ModelMaker::addDrawer()
{
    QList<Entry> &rows = list(u"drawer"_s);
    const auto serverRow = [&rows, this](const QString &name, Source source, const QString &id, const QString &letter,
                                         const QString &color, qsizetype count) {
        rows.append({{u"kind"_s, u"row"_s},
                     {u"element"_s, id},
                     {u"action"_s, u"source(%1)"_s.arg(id)},
                     {u"name"_s, name},
                     {u"letter"_s, letter},
                     {u"color"_s, color},
                     {u"count"_s, QString::number(count)},
                     {u"open"_s, flag(m_view.source == source)}});
    };
    rows.append({{u"kind"_s, u"head"_s}, {u"name"_s, Text::tr("THIS SERVER")}});
    serverRow(Text::tr("Characters"), Source::Characters, u"characters"_s, letterOf(u"person"_s), u"blue"_s,
              m_room.characters().size());
    if (!m_iniswaps.isEmpty()) {
        serverRow(Text::tr("Iniswaps"), Source::Iniswaps, u"iniswaps"_s, letterOf(u"folder"_s), u"grey"_s,
                  m_iniswaps.size());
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
    rows.append({{u"kind"_s, u"head"_s}, {u"name"_s, Text::tr("MY FOLDERS")}});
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
    rows.append({{u"kind"_s, isCreating ? u"create"_s : u"new"_s}});

    set(u"folder.name"_s, m_view.folderName);
    if (m_view.folderTask == WardrobeView::FolderTask::Look) {
        const Folder *folder = find(folders(), m_view.taskFolder);
        for (const Choice &icon : folderIcons) {
            const QString id = QString::fromLatin1(icon.id);
            list(u"icons"_s)
                .append(
                    {{u"id"_s, id},
                     {u"letter"_s, QString::fromLatin1(icon.letter)},
                     {u"on"_s, flag(folder != nullptr && letterOf(folder->icon) == QLatin1StringView(icon.letter))}});
        }
        for (const char *color : folderColors) {
            const QString id = QString::fromLatin1(color);
            list(u"colors"_s)
                .append({{u"id"_s, id}, {u"on"_s, flag(folder != nullptr && colorOf(folder->color) == id)}});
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
    set(u"search.text"_s, m_view.search);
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
        list(u"sorts"_s)
            .append({{u"id"_s, id},
                     {u"name"_s, name},
                     {u"on"_s, flag(isOn)},
                     {u"arrow"_s, isOn ? (m_view.isReversed ? u"u"_s : u"n"_s) : QString()}});
    };
    sort(u"custom"_s, isSaved ? Text::tr("Custom") : Text::tr("Server order"), Order::Custom);
    sort(u"name"_s, Text::tr("Name"), Order::Name);
    if (isSaved) {
        sort(u"worn"_s, Text::tr("Last worn"), Order::LastWorn);
        sort(u"folder"_s, Text::tr("Folder"), Order::Folder);
    }
}

ui::Model::Entry ModelMaker::card(const Item &item, qsizetype place) const
{
    const bool isWorn = !m_room.worn().isEmpty() && item.character.compare(m_room.worn(), Qt::CaseInsensitive) == 0;
    const bool isTaken = !isWorn && isTakenByOther(item, m_room);
    const bool isSelected = item.character == m_view.selected;
    return {{u"kind"_s, u"card"_s},
            {u"element"_s, u"card-%1"_s.arg(place)},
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
            {u"star"_s, item.isSaved ? u"S"_s : u"s"_s},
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
    QList<Entry> &cards = list(u"cards"_s);
    qsizetype place = 0;
    if (m_kept) {
        cards = m_kept->cards;
        qsizetype row = 0;
        for (const wardrobe::Group &group : m_groups) {
            row += group.folder ? 1 : 0;
            for (const Item &item : group.items) {
                if (m_kept->changed.contains(item.character)) {
                    cards[row] = card(item, place);
                }
                ++row;
                ++place;
            }
        }
        set(u"empty"_s, cards.isEmpty() ? emptyText() : QString());
        return;
    }
    for (const wardrobe::Group &group : m_groups) {
        if (group.folder) {
            const Folder *folder = find(folders(), *group.folder);
            const QString name = folder != nullptr ? folder->name : Text::tr("Unfiled");
            cards.append({{u"kind"_s, u"head"_s},
                          {u"name"_s, u"%1  %2"_s.arg(name.toUpper()).arg(group.items.size())},
                          {u"color"_s, folder != nullptr ? colorOf(folder->color) : u"grey"_s}});
        }
        for (const Item &item : group.items) {
            cards.append(card(item, place));
            ++place;
        }
    }
    set(u"empty"_s, cards.isEmpty() ? emptyText() : QString());
}

void ModelMaker::addActions(const Item &item)
{
    const auto action = [this](const QString &id, const QString &name, const QString &look = {}) {
        list(u"actions"_s).append({{u"id"_s, id}, {u"name"_s, name}, {u"look"_s, look}});
    };
    const QString main = u"strong"_s;
    const QString &worn = m_room.worn();
    const bool canPick = isFree(item, m_room);
    if (canPick) {
        action(u"pick"_s, m_room.character() ? Text::tr("Switch to character") : Text::tr("Pick character"), main);
    }
    const QString look = canPick ? QString() : main;
    if (!worn.isEmpty() && item.character.compare(worn, Qt::CaseInsensitive) == 0) {
        action(u"take-off"_s, Text::tr("Take off"), look);
    } else if (!isOwn(item, m_room)) {
        action(u"wear"_s, Text::tr("Wear as iniswap"), look);
    } else if (!worn.isEmpty()) {
        action(u"take-off"_s, Text::tr("Back to this character"), look);
    }
    if (!m_saved.isLoaded()) {
        return;
    }
    action(u"folders"_s, item.isSaved ? Text::tr("Folders…") : Text::tr("Add to a folder…"));
    if (item.isSaved) {
        if (m_view.source == Source::Saved) {
            action(u"nickname"_s, Text::tr("Nickname…"));
        }
        action(u"remove"_s, Text::tr("Remove…"), u"danger"_s);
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
        set(u"nickname"_s, m_view.nickname);
        set(u"nickname.has"_s, flag(selected->hasNickname));
        return;
    case WardrobeView::Bar::Remove:
        set(u"bar"_s, u"remove"_s);
        return;
    case WardrobeView::Bar::Folders:
        for (const Folder &folder : folders()) {
            list(u"choices"_s)
                .append({{u"id"_s, folder.id},
                         {u"name"_s, folder.name},
                         {u"letter"_s, letterOf(folder.icon)},
                         {u"color"_s, colorOf(folder.color)},
                         {u"on"_s, flag(selected->folders.contains(folder.id))}});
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
    set(u"add.text"_s, m_view.addText);
    set(u"add.folder"_s, m_view.addFolder);
    list(u"targets"_s).append({{u"id"_s, QString(wardrobe::noFolder)}, {u"name"_s, Text::tr("Unfiled")}});
    for (const Folder &folder : folders()) {
        list(u"targets"_s).append({{u"id"_s, folder.id}, {u"name"_s, folder.name}});
    }
    const bool isImport = m_view.source == Source::Iniswaps;
    const QStringList names = isImport ? m_iniswaps : wardrobe::parseNames(m_view.addText, mostAddedNames);
    const wardrobe::Slots characters(m_room.characters());
    qsizetype fresh = 0;
    for (const QString &name : names) {
        const bool isSaved = m_saved.contains(name);
        fresh += isSaved ? 0 : 1;
        if (!isImport) {
            list(u"names"_s)
                .append({{u"name"_s, name},
                         {u"icon"_s, iconOf(name)},
                         {u"initials"_s, name.left(2)},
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

bool showsSameCards(const WardrobeView &view, const WardrobeView &other)
{
    const auto cardsOf = [](const WardrobeView &of) {
        return std::tie(of.source, of.folder, of.search, of.order, of.isReversed, of.isList, of.showsTaken);
    };
    return cardsOf(view) == cardsOf(other);
}

ui::Model wardrobeModel(const WardrobeView &view, const QList<wardrobe::Group> &groups, const Room &room,
                        const wardrobe::Wardrobe &saved, const QStringList &iniswaps, const QDateTime &now,
                        const std::optional<KeptCards> &kept)
{
    return ModelMaker(view, groups, room, saved, iniswaps, now, kept).make();
}

} // namespace ao::app
