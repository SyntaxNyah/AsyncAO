// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "wardrobe/wardrobe.h"

#include <QDateTime>
#include <QHash>
#include <QList>
#include <QSet>
#include <QString>
#include <QStringList>

#include <optional>

namespace ao::wardrobe {

// The server's list of characters to wear without taking them, one per line (AO2-Client courtroom.cpp, iniswaps.ini).
// Later copies are left out.
[[nodiscard]] QStringList parseServerList(const QByteArray &text);

// Names the player typed, one per line or with commas in between, without later copies.
[[nodiscard]] QStringList parseNames(const QString &text, qsizetype most);

// The server's characters, and where each is in its list.
class Slots
{
public:
    Slots() = default;
    explicit Slots(const QStringList &characters);

    [[nodiscard]] const QStringList &characters() const { return m_characters; }
    [[nodiscard]] std::optional<int> find(const QString &character) const;

private:
    QStringList m_characters;
    QHash<QString, int> m_places;
};

enum class Source {
    // What the player saved.
    Saved,
    // The server's characters.
    Characters,
    // The server's iniswaps.ini.
    Iniswaps,
};

enum class Order {
    // The player's own order, or that of the server.
    Custom,
    Name,
    LastWorn,
    // Sorted by folder, and by name inside each folder.
    Folder,
};

// Besides the id of a folder.
inline constexpr QLatin1StringView allFolders{"*"};
inline constexpr QLatin1StringView noFolder{""};

struct Query
{
    Source source = Source::Saved;
    // Only for what is saved. A search looks in all folders.
    QString folder = allFolders;
    // Looks in the name that is shown and in the character's own. Names that start with it come first.
    QString search;
    Order order = Order::Custom;
    bool isReversed = false;
    // Slots of the server that are left out.
    QSet<int> hidden;
};

// One card of the Wardrobe.
struct Item
{
    // Stays the same whatever is searched for and however the cards are ordered.
    QString id;
    QString character;
    // The nickname when there is one.
    QString name;
    bool hasNickname = false;
    QStringList folders;
    // Nothing when the server does not have the character, so it can only be worn.
    std::optional<int> slot;
    QDateTime lastWorn;
    bool isSaved = false;
};

struct Group
{
    // Only when the cards are ordered by folder; empty for those in none.
    std::optional<QString> folder;
    QList<Item> items;
};

[[nodiscard]] QList<Group> shownGroups(const Content &saved, const Slots &characters, const QStringList &iniswaps,
                                       const Query &query);

} // namespace ao::wardrobe
