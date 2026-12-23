#pragma once

#include "app/room.h"
#include "ui/theme.h"
#include "wardrobe/wardrobe.h"
#include "wardrobe/wardrobelist.h"

#include <QDateTime>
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

    // The message at the top, until its time is over.
    QString note;
};

// Whether the same cards are shown in the same order, whatever is selected.
[[nodiscard]] bool showsSameCards(const WardrobeView &view, const WardrobeView &other);

inline constexpr qsizetype mostAddedNames = 200;

[[nodiscard]] QList<wardrobe::Group> shownCards(const WardrobeView &view, const Room &room,
                                                const wardrobe::Wardrobe &saved, const QStringList &iniswaps);

// Somebody else is playing it.
[[nodiscard]] bool isTakenByOther(const wardrobe::Item &item, const Room &room);
// The server would give it to the player.
[[nodiscard]] bool isFree(const wardrobe::Item &item, const Room &room);
[[nodiscard]] bool isOwn(const wardrobe::Item &item, const Room &room);

// Why a folder cannot have the name; empty when it can.
[[nodiscard]] QString folderProblem(const wardrobe::Wardrobe &saved, const QString &name, const QString &id);

// The cards of the last model, which are passed on except for those that changed.
struct KeptCards
{
    QList<ui::Model::Entry> cards;
    // Of these characters.
    QStringList changed;
};

// Everything the screen shows. The groups are those of shownCards().
[[nodiscard]] ui::Model wardrobeModel(const WardrobeView &view, const QList<wardrobe::Group> &groups, const Room &room,
                                      const wardrobe::Wardrobe &saved, const QStringList &iniswaps,
                                      const QDateTime &now, const std::optional<KeptCards> &kept = {});

} // namespace ao::app
