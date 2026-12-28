// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "wardrobe/wardrobelist.h"

#include "values/search.h"

#include <QStringTokenizer>

#include <algorithm>

namespace ao::wardrobe {

namespace {

constexpr qsizetype mostInServerList = 4096;

// Adds names until there are enough, each only once.
class NameList
{
public:
    explicit NameList(qsizetype maximumNames) : m_most(maximumNames) { }

    void add(const QString &text)
    {
        const QString name = text.trimmed();
        const QString folded = name.toCaseFolded();
        if (!name.isEmpty() && m_names.size() < m_most && !m_known.contains(folded)) {
            m_known.insert(folded);
            m_names.append(name);
        }
    }

    [[nodiscard]] const QStringList &names() const { return m_names; }

private:
    qsizetype m_most;
    QStringList m_names;
    QSet<QString> m_known;
};

bool isIn(const QStringList &folders, const QString &folder)
{
    if (folder == allFolders) {
        return true;
    }
    return folder == noFolder ? folders.isEmpty() : folders.contains(folder);
}

QList<Item> savedItems(const Content &saved, const Slots &characters, const Query &query)
{
    const values::Search search(query.search);
    QList<Item> items;
    int index = -1;
    for (const Entry &entry : saved.entries) {
        ++index;
        const bool isShown = search.isEmpty() ? isIn(entry.folders, query.folder)
                                              : search.finds(entry.nickname) || search.finds(entry.character);
        if (!isShown) {
            continue;
        }
        const bool hasNickname = !entry.nickname.isEmpty();
        items.append({.id = QString::number(index),
                      .character = entry.character,
                      .name = hasNickname ? entry.nickname : entry.character,
                      .hasNickname = hasNickname,
                      .folders = entry.folders,
                      .slot = characters.find(entry.character),
                      .lastWorn = entry.lastWorn,
                      .isSaved = true});
    }
    return items;
}

QList<Item> serverItems(const Content &saved, const Slots &characters, const QStringList &names, const Query &query)
{
    const values::Search search(query.search);
    QHash<QString, QStringList> folders;
    for (const Entry &entry : saved.entries) {
        folders.insert(entry.character.toCaseFolded(), entry.folders);
    }
    QList<Item> items;
    const bool isOfServer = query.source == Source::Characters;
    int index = -1;
    for (const QString &name : names) {
        ++index;
        if ((isOfServer && query.hidden.contains(index)) || !search.finds(name)) {
            continue;
        }
        // The same name can be in the server's list more than once.
        const std::optional<int> slot = isOfServer ? index : characters.find(name);
        const auto found = folders.constFind(name.toCaseFolded());
        const bool isSaved = found != folders.constEnd();
        items.append({.id = QString::number(index),
                      .character = name,
                      .name = name,
                      .hasNickname = false,
                      .folders = isSaved ? *found : QStringList(),
                      .slot = slot,
                      .lastWorn = {},
                      .isSaved = isSaved});
    }
    return items;
}

bool isNameBefore(const Item &a, const Item &b)
{
    const int names = a.name.compare(b.name, Qt::CaseInsensitive);
    return names != 0 ? names < 0 : a.character < b.character;
}

// The one worn last comes first, those never worn come last.
bool isWornBefore(const Item &a, const Item &b)
{
    if (a.lastWorn == b.lastWorn) {
        return isNameBefore(a, b);
    }
    return a.lastWorn.isValid() && (!b.lastWorn.isValid() || a.lastWorn > b.lastWorn);
}

} // namespace

QStringList parseServerList(const QByteArray &text)
{
    NameList names(mostInServerList);
    const QString lines = QString::fromUtf8(text);
    for (const QStringView line : QStringTokenizer(lines, u'\n')) {
        names.add(line.toString());
    }
    return names.names();
}

QStringList parseNames(const QString &text, qsizetype most)
{
    NameList names(most);
    QString lines = text;
    lines.replace(u',', u'\n');
    for (const QStringView line : QStringTokenizer(lines, u'\n')) {
        names.add(line.toString());
    }
    return names.names();
}

Slots::Slots(const QStringList &characters) : m_characters(characters)
{
    int index = 0;
    for (const QString &character : characters) {
        const QString folded = character.toCaseFolded();
        if (!m_places.contains(folded)) {
            m_places.insert(folded, index);
        }
        ++index;
    }
}

std::optional<int> Slots::find(const QString &character) const
{
    const auto found = m_places.constFind(character.toCaseFolded());
    return found == m_places.constEnd() ? std::nullopt : std::optional(*found);
}

QList<Group> shownGroups(const Content &saved, const Slots &characters, const QStringList &iniswaps, const Query &query)
{
    const bool isSaved = query.source == Source::Saved;
    QList<Item> items = isSaved
        ? savedItems(saved, characters, query)
        : serverItems(saved, characters, query.source == Source::Characters ? characters.characters() : iniswaps,
                      query);
    const bool isByFolder = isSaved && query.order == Order::Folder;
    if (query.order == Order::LastWorn) {
        std::ranges::stable_sort(items, isWornBefore);
    } else if (query.order != Order::Custom) {
        std::ranges::stable_sort(items, isNameBefore);
    }
    if (query.isReversed) {
        std::ranges::reverse(items);
    }
    if (const values::Search search(query.search); !search.isEmpty()) {
        std::ranges::stable_partition(items, [&search](const Item &item) {
            return search.isStartOf(item.name) || search.isStartOf(item.character);
        });
    }
    if (!isByFolder) {
        return {{.folder = std::nullopt, .items = items}};
    }

    QStringList order;
    for (const Folder &folder : saved.folders) {
        order.append(folder.id);
    }
    order.append(QString(noFolder));
    QList<Group> groups;
    for (const QString &folder : std::as_const(order)) {
        Group group{.folder = folder, .items = items};
        group.items.removeIf([&folder](const Item &item) { return !isIn(item.folders, folder); });
        // A character can be in several of them.
        for (Item &item : group.items) {
            item.id += u'-' + folder;
        }
        if (!group.items.isEmpty()) {
            groups.append(group);
        }
    }
    if (query.isReversed) {
        std::ranges::reverse(groups);
    }
    return groups;
}

} // namespace ao::wardrobe
