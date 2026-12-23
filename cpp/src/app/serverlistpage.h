#pragma once

#include "app/connections.h"
#include "app/presence.h"
#include "app/savedservers.h"
#include "app/serverrows.h"
#include "config/settings.h"
#include "network/serverlist.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QElapsedTimer>
#include <QObject>
#include <QTimer>
#include <QUrl>

#include <memory>
#include <optional>

namespace ao::app {

// Fills the server list screen: saved servers, the public lists and joining by address, in one list. It shows what the
// connection it opened is doing.
class ServerListPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen. The lists are fetched from the addresses once the page is open, and again on request.
    ServerListPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords,
                   Connections &connections, Presence &presence, QList<QUrl> listAddresses);
    ~ServerListPage() override;
    Q_DISABLE_COPY_MOVE(ServerListPage)

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    enum class Join {
        Idle,
        Connecting,
        Connected,
    };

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

    struct Target
    {
        QUrl url;
        QString name;
        // As the public lists name it; empty for any other server.
        QString listedName;
    };

    using Command = void (*)(ServerListPage &page, const QString &argument);
    [[nodiscard]] static const QHash<QString, Command> &commands();
    void run(const QString &action);
    void edit(const QString &name, const QString &value);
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
    void setSearch(const QString &search);
    void say(const QString &text);

    void toggleSaved(const QString &id);
    void openForm();
    void closeForm();
    void connectByAddress();
    void saveAddress();
    // Saves the server under the name, or under what the public list calls it.
    QString keep(const QUrl &url, const QString &name);
    void startEdit(const QString &id);
    void saveEdit();
    void copySaved();
    void pasteSaved();

    void joinServer(const QString &id);
    void joinLast();
    void joinAgain();
    void join(const Target &target);
    void start(const network::ProxySettings &proxy);
    void onReady();
    void fail(const QString &reason);
    // Ends the connection or the attempt.
    void leave();
    void stop();

    [[nodiscard]] ListState state() const;
    void addStrip(ui::Model &model) const;
    void addForms(ui::Model &model) const;
    [[nodiscard]] QString countText() const;
    [[nodiscard]] QString hint() const;
    void show();

    ui::Screen &m_screen;
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    Connections &m_connections;
    Presence &m_presence;
    QList<QUrl> m_listAddresses;
    SavedServers m_saved;

    network::ServerListFetcher *m_fetcher = nullptr;
    bool m_isLoading = false;
    QString m_loadError;
    ServerRows m_rows;

    QString m_search;
    QString m_marked;
    // The list marks a server by itself only once, at the start.
    bool m_wasMarked = false;
    bool m_isOpen = false;
    bool m_showsOld = false;
    bool m_isByAddress = false;
    Form m_form;
    QString m_edited;
    Form m_edit;
    // The message at the bottom, until the time is over.
    QString m_note;
    QTimer m_noteTimer{this};

    Join m_join = Join::Idle;
    // Of the last attempt, also after it failed.
    Target m_target;
    QString m_joinProblem;
    QElapsedTimer m_sinceJoin;
    // Players as the server counts them; negative until it has said.
    int m_playerCount = -1;
    // The listeners of the attempt that is going on. Ending it ends the callbacks, also those already on their way.
    std::unique_ptr<QObject> m_attempt;
    std::unique_ptr<Connection> m_connection;
};

} // namespace ao::app
