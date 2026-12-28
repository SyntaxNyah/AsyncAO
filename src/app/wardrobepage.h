// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/note.h"
#include "app/pictures.h"
#include "app/room.h"
#include "app/searchtext.h"
#include "app/wardrobeview.h"
#include "media/mediamanager.h"
#include "ui/screen.h"
#include "wardrobe/wardrobe.h"

#include <QHash>
#include <QKeyEvent>
#include <QObject>

#include <memory>
#include <optional>

namespace ao::app {

// Fills the Wardrobe screen: the server's characters and iniswaps, and those the player saved in folders. It is also
// where a character is picked after joining a server.
class WardrobePage : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    WardrobePage(ui::Screen &screen, std::shared_ptr<Room> room, wardrobe::Wardrobe &saved, media::MediaManager &media,
                 Pictures &pictures);
    Q_DISABLE_COPY_MOVE(WardrobePage)
    ~WardrobePage() override;

    // What the screen shows right now.
    [[nodiscard]] const ui::Model &model() const { return m_screen.model(); }

private:
    void handleActions();
    void handleValues();
    void useKey(QKeyEvent *event);
    [[nodiscard]] bool useListKey(const QKeyEvent &event);
    // Closes the nearest thing that is open; false when there is none.
    [[nodiscard]] bool closeNearest();

    // After something else than the view changed.
    void show();
    // After a step of the player: only the cards that look different are made again.
    void showView();
    void showModel();
    void loadIniswaps();
    void findPicture(const QString &name);

    // The shown items, from the first to the last.
    [[nodiscard]] QList<wardrobe::Item> items() const;
    [[nodiscard]] std::optional<wardrobe::Item> selected() const;
    void select(const QString &character);
    void moveSelection(int key);
    void press(const QString &character);
    void useCard(const QString &character);
    // Plays it, or wears it when that is not possible.
    void use(const wardrobe::Item &item);
    void pick(const wardrobe::Item &item);
    // False when nobody is free to wear it over.
    bool wear(const QString &character);
    void takeOff();

    void openSource(const QString &name);
    void openFolder(const QString &id);
    void sortBy(const QString &name);
    void toggleSaved(const QString &character);
    void toggleFolder(const QString &id);
    void openTask(WardrobeView::FolderTask task, const QString &folder);
    void saveFolder();
    void deleteFolder(bool keepsCharacters);
    void openNickname();
    void runAction(const QString &action);
    void openForm();
    void addNames();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    std::shared_ptr<Room> m_room;
    wardrobe::Wardrobe &m_saved;
    media::MediaManager &m_media;
    Pictures &m_pictures;

    WardrobeView m_view;
    SearchText m_search{m_handlers, m_screen, QStringLiteral("wardrobe"), this};
    // How it was when the screen was last brought up to date, and what is in the list since then.
    WardrobeView m_shownView;
    QList<wardrobe::Group> m_groups;
    // Emptied when the room or what is saved changes.
    KnownCards m_knownCards;
    // From the server's iniswaps.ini.
    QStringList m_iniswaps;
    // Whose list that is.
    QUrl m_iniswapsAddress;
    Note m_note{this};
};

} // namespace ao::app
