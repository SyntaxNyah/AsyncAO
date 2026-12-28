// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/connections.h"
#include "app/handlers.h"
#include "app/note.h"
#include "app/room.h"
#include "app/savedservers.h"
#include "app/searchtext.h"
#include "app/serverrows.h"
#include "config/settings.h"
#include "network/serverlist.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QElapsedTimer>
#include <QObject>
#include <QUrl>

#include <memory>
#include <optional>

namespace ao::app {

// Fills the server list screen: saved servers, the public lists and joining by address, in one list.
class ServerListPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen. The lists are fetched once the page is open, and again on request: from
    // the address in the settings, or else from these.
    ServerListPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords,
                   Connections &connections, QList<QUrl> listAddresses);
    ~ServerListPage() override;
    Q_DISABLE_COPY_MOVE(ServerListPage)

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

    // Says why the player is not on this server any more, and offers to join it again.
    void showLost(const ServerInfo &server, const QString &reason);

Q_SIGNALS:
    // The server has let the player in. The room is the receiver's.
    void joined(const std::shared_ptr<ao::app::Room> &room);

private:
    // What the player types about a server: where it is, and a name to save it under.
    struct Form
    {
        QString address;
        QString name;
        bool isSecure = false;
        bool isWrong = false;

        void setAddress(const QString &text);
        // Remembers when the address is none.
        [[nodiscard]] std::optional<QUrl> url();
    };

    void handleActions();
    void handleValues();
    void useKey(QKeyEvent *event);
    [[nodiscard]] bool useMovingKey(int key, Qt::KeyboardModifiers modifiers);
    // While no field has the keyboard.
    [[nodiscard]] bool useListKey(const QKeyEvent &event);
    // Closes or stops the nearest thing; false when there is none.
    [[nodiscard]] bool closeNearest();

    void fetch();
    void onFetched(const QList<network::ServerListEntry> &servers);
    void onFailed(const QString &error);
    void updateSaved();
    void markFirst();

    void mark(const QString &id);
    void moveMark(qsizetype steps);
    void press(const QString &id);
    void onSearchChanged();

    void toggleSaved(const QString &id);
    void openForm();
    void closeForm();
    void connectByAddress();
    void saveAddress();
    // Saves the server under the name, or under what the public list calls it.
    QString saveServer(const QUrl &url, const QString &name);
    void startEdit(const QString &id);
    void saveEdit();
    void copySaved();
    void pasteSaved();

    void joinServer(const QString &id);
    void joinLast();
    void joinAgain();
    void join(const ServerInfo &target);
    void start(const network::ProxySettings &proxy);
    void onReady();
    void fail(const QString &reason);
    void stop();

    [[nodiscard]] ListState state() const;
    void addStrip(ui::Model &model) const;
    void addForms(ui::Model &model) const;
    [[nodiscard]] QString countText() const;
    [[nodiscard]] QString hint() const;
    void show();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    Connections &m_connections;
    QList<QUrl> m_listAddresses;
    SavedServers m_saved;

    network::ServerListFetcher *m_fetcher = nullptr;
    bool m_isLoading = false;
    QString m_loadError;
    ServerRows m_rows;

    SearchText m_search{m_handlers, m_screen, QStringLiteral("servers"), this};
    QString m_marked;
    // The list marks a server by itself only once, at the start.
    bool m_wasMarked = false;
    bool m_isOpen = false;
    bool m_showsOld = false;
    bool m_isByAddress = false;
    Form m_form;
    QString m_edited;
    Form m_edit;
    // At the bottom.
    Note m_note{this};

    bool m_isJoining = false;
    // The server of the last attempt to join, also after it failed.
    ServerInfo m_target;
    QString m_joinProblem;
    QElapsedTimer m_sinceJoin;
    // The listener of the attempt that is going on. Ending it ends the callbacks, also those already on their way.
    std::unique_ptr<QObject> m_attempt;
    std::shared_ptr<Room> m_room;
};

} // namespace ao::app
