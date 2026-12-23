#pragma once

#include "app/connections.h"
#include "app/presence.h"
#include "config/settings.h"
#include "network/serverlist.h"
#include "passwords/passwordstore.h"
#include "ui/screen.h"

#include <QObject>
#include <QUrl>

#include <memory>

namespace ao::app {

// Fills the server list screen: the lists of public servers, the search, and joining a server from the list or by its
// address. It shows what the connection it opened is doing.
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
        Failed,
    };

    void run(const QString &action);
    void edit(const QString &name, const QString &value);
    void fetch();
    void onFetched(const QList<network::ServerListEntry> &servers);
    void onFailed(const QString &error);
    void select(qsizetype index);
    void joinSelected();
    void joinAddress();
    void join(const QUrl &url, const QString &name, const QString &listedName);
    void start(const QUrl &url, const network::ProxySettings &proxy);
    void fail(const QString &reason);
    void cancel();
    [[nodiscard]] bool isBusy() const { return m_join == Join::Connecting || m_join == Join::Connected; }
    [[nodiscard]] QList<qsizetype> shownServers() const;
    void show();

    ui::Screen &m_screen;
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    Connections &m_connections;
    Presence &m_presence;
    QList<QUrl> m_listAddresses;

    network::ServerListFetcher *m_fetcher = nullptr;
    bool m_isLoading = false;
    QString m_loadError;
    // Sorted. The rows are what the screen shows of each server that does not change by selecting or searching.
    QList<network::ServerListEntry> m_servers;
    QList<ui::Model::Entry> m_rows;
    qsizetype m_selected = -1;
    QString m_search;
    QString m_direct;
    // Why the typed address cannot be used; empty while it can, or while nothing is typed and nobody asked to join.
    QString m_directProblem;

    Join m_join = Join::Idle;
    QString m_joinName;
    // As the public lists name it; empty when it was joined by its address.
    QString m_listedName;
    QString m_joinProblem;
    // Players as the server counts them; negative until it has said.
    int m_playerCount = -1;
    // The listeners of the attempt that is going on. Ending it ends the callbacks, also those already on their way.
    std::unique_ptr<QObject> m_attempt;
    std::unique_ptr<Connection> m_connection;
};

} // namespace ao::app
