// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/room.h"
#include "ui/theme.h"
#include "wardrobe/wardrobe.h"
#include "wardrobe/wardrobelist.h"

#include <QDateTime>
#include <QHash>
#include <QList>
#include <QSet>
#include <QString>
#include <QStringList>

#include <optional>

namespace ao::app {

// What the player has open and typed on the Wardrobe screen.
struct WardrobeView
{
    // What the bar at the bottom is for.
    enum class Bar {
        Actions,
        Nickname,
        Remove,
        Folders,
    };
    enum class FolderTask {
        None,
        Create,
        // Name, icon and colour of an existing one.
        Look,
        Delete,
    };

    wardrobe::Source source = wardrobe::Source::Characters;
    // The id of a folder, or one of the two that are always there. Only for what is saved.
    QString folder = wardrobe::allFolders;
    // Follows the search field.
    QString search;
    wardrobe::Order order = wardrobe::Order::Custom;
    bool isReversed = false;
    bool isList = false;
    bool showsTaken = true;
    // The character; empty for none.
    QString selected;
    // The character that was starred by the last click, so that its star can show it.
    QString justStarred;

    Bar bar = Bar::Actions;
    QString nickname;

    FolderTask folderTask = FolderTask::None;
    QString taskFolder;
    QString folderName;

    bool isAdding = false;
    QString addText;
    QString addFolder;
};

// Whether the same cards are shown in the same order, whatever is selected.
[[nodiscard]] bool showsSameCards(const WardrobeView &view, const WardrobeView &other);

inline constexpr qsizetype mostAddedNames = 200;
// What the page calls the icon of a character whose name is being typed. It does not say which.
[[nodiscard]] QString addedIconName(const QString &character);
// The rows of the drawer that are no folders.
inline constexpr std::array sourceRows{QLatin1StringView("characters"), QLatin1StringView("iniswaps")};

[[nodiscard]] QList<wardrobe::Group> shownCards(const WardrobeView &view, const Room &room,
                                                const wardrobe::Wardrobe &saved, const QStringList &iniswaps);

// Somebody else is playing it.
[[nodiscard]] bool isTakenByOther(const wardrobe::Item &item, const Room &room);
// The server would give it to the player.
[[nodiscard]] bool isFree(const wardrobe::Item &item, const Room &room);
[[nodiscard]] bool isOwn(const wardrobe::Item &item, const Room &room);

// Why a folder cannot have the name; empty when it can.
[[nodiscard]] QString folderProblem(const wardrobe::Wardrobe &saved, const QString &name, const QString &id);

// The id of the element that shows this card.
[[nodiscard]] QString cardId(const wardrobe::Item &item);

// What was shown of every card so far, by the id of its item, apart from the selected one. A card that is in here is
// not made again.
using KnownCards = QHash<QString, ui::Model::Entry>;

// Everything the screen shows. The groups are those of shownCards().
[[nodiscard]] ui::Model wardrobeModel(const WardrobeView &view, const QList<wardrobe::Group> &groups, const Room &room,
                                      const wardrobe::Wardrobe &saved, const QStringList &iniswaps,
                                      const QDateTime &now, KnownCards &known);

} // namespace ao::app
