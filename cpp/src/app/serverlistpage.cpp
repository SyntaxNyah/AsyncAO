#include "app/serverlistpage.h"

#include "app/action.h"
#include "app/settingspage.h"

#include <QCryptographicHash>
#include <QSysInfo>

namespace ao::app {

using namespace Qt::StringLiterals;
using network::ServerListEntry;
using network::ServerSecurity;

namespace {

constexpr QStringView hardwareIdPrefix = u"asyncao-";

// What a server bans a player by: the same on every start, and different for every server.
std::string hardwareIdFor(const QUrl &url)
{
    QCryptographicHash hash(QCryptographicHash::Sha256);
    hash.addData(url.host().toLower().toUtf8());
    hash.addData(QSysInfo::machineUniqueId());
    return QString(hardwareIdPrefix.toString() + QString::fromLatin1(hash.result().toHex())).toStdString();
}

QString flag(bool isSet)
{
    return isSet ? u"true"_s : QString();
}

// Why this is no address of a server; empty when it is one.
QString problemWith(const QString &address)
{
    const auto url = network::parseDirectAddress(address, false);
    return url ? QString() : url.error();
}

} // namespace

ServerListPage::ServerListPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords,
                               Connections &connections, QList<QUrl> listAddresses)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_passwords(passwords), m_connections(connections),
      m_listAddresses(std::move(listAddresses))
{
    connect(&m_screen, &ui::Screen::valueEdited, this, &ServerListPage::edit);
    connect(&m_screen, &ui::Screen::actionRequested, this, &ServerListPage::run);
    fetch();
}

ServerListPage::~ServerListPage() = default;

void ServerListPage::run(const QString &action)
{
    const Action parsed = parseAction(action);
    if (parsed.name == u"select") {
        select(parsed.argument.toLongLong());
    } else if (parsed.name == u"join") {
        joinSelected();
    } else if (parsed.name == u"join-address") {
        joinAddress();
    } else if (parsed.name == u"cancel") {
        cancel();
    } else if (parsed.name == u"reload") {
        fetch();
    }
}

void ServerListPage::edit(const QString &name, const QString &value)
{
    if (name == u"search.text") {
        m_search = value;
    } else if (name == u"direct.text") {
        m_direct = value;
        m_directProblem = value.isEmpty() ? QString() : problemWith(value);
    }
    show();
}

void ServerListPage::fetch()
{
    if (m_isLoading) {
        return;
    }
    m_isLoading = true;
    m_loadError.clear();
    m_servers.clear();
    m_rows.clear();
    m_selected = -1;
    show();
    withProxySettings(m_settings, m_passwords, this, [this](const network::ProxySettings &proxy) {
        delete m_fetcher;
        m_fetcher = new network::ServerListFetcher(m_listAddresses, proxy,
                                                   network::ServerListFetcher::defaultTransferTimeout, this);
        connect(m_fetcher, &network::ServerListFetcher::fetched, this, &ServerListPage::onFetched);
        connect(m_fetcher, &network::ServerListFetcher::failed, this, &ServerListPage::onFailed);
        m_fetcher->fetch();
    });
}

void ServerListPage::onFetched(const QList<ServerListEntry> &servers)
{
    m_isLoading = false;
    m_servers = servers;
    network::sortServers(m_servers);

    m_rows.clear();
    for (qsizetype i = 0; i < m_servers.size(); ++i) {
        const ServerListEntry &server = m_servers.at(i);
        QString security = tr("Not joinable");
        if (network::securityOf(server) == ServerSecurity::SecureWebSocket) {
            security = tr("Encrypted");
        } else if (network::securityOf(server) == ServerSecurity::WebSocket) {
            security = tr("Not encrypted");
        }
        m_rows.append({{u"id"_s, QString::number(i)},
                       {u"name"_s, server.name},
                       {u"players"_s, QString::number(server.players)},
                       {u"security"_s, security},
                       {u"unjoinable"_s, flag(!network::isJoinable(server))},
                       {u"selected"_s, QString()}});
    }
    m_selected = -1;
    show();
}

void ServerListPage::onFailed(const QString &error)
{
    m_isLoading = false;
    m_loadError = error;
    show();
}

void ServerListPage::select(qsizetype index)
{
    m_selected = index >= 0 && index < m_servers.size() ? index : -1;
    show();
}

void ServerListPage::joinSelected()
{
    if (m_selected < 0 || isBusy()) {
        return;
    }
    const ServerListEntry &server = m_servers.at(m_selected);
    if (network::isJoinable(server)) {
        join(network::webSocketUrl(server), server.name);
    }
}

void ServerListPage::joinAddress()
{
    if (isBusy()) {
        return;
    }
    if (m_direct.isEmpty()) {
        m_directProblem = tr("Type the server's address first.");
        show();
        return;
    }
    const auto url = network::parseDirectAddress(m_direct, false);
    if (!url) {
        m_directProblem = url.error();
        show();
        return;
    }
    join(*url, url->authority());
}

void ServerListPage::join(const QUrl &url, const QString &name)
{
    cancel();
    m_join = Join::Connecting;
    m_joinName = name;
    m_playerCount = -1;
    m_attempt = std::make_unique<QObject>();
    show();
    withProxySettings(m_settings, m_passwords, m_attempt.get(),
                      [this, url](const network::ProxySettings &proxy) { start(url, proxy); });
}

void ServerListPage::start(const QUrl &url, const network::ProxySettings &proxy)
{
    m_connection = m_connections.create({.url = url, .proxy = proxy, .hardwareId = hardwareIdFor(url)});
    const QObject *listeners = m_attempt.get();
    connect(m_connection->firstPlayer().get(), &courtroom::PlayerSession::ready, listeners, [this] {
        m_join = Join::Connected;
        show();
    });
    connect(m_connection->firstPlayer().get(), &courtroom::PlayerSession::refused, listeners,
            [this](const std::string &reason) {
                fail(tr("The server refused you: %1").arg(QString::fromStdString(reason)));
            });
    connect(m_connection->server(), &courtroom::ServerSession::playersChanged, listeners,
            [this](const QList<courtroom::Player> &players) {
                m_playerCount = static_cast<int>(players.size());
                show();
            });
    connect(m_connection.get(), &Connection::closed, listeners,
            [this](const QString &error) { fail(error.isEmpty() ? tr("The server closed the connection.") : error); });
    m_connection->open();
}

void ServerListPage::fail(const QString &reason)
{
    // The first reason is the real one; the end of the connection comes after it.
    if (m_join == Join::Failed || m_join == Join::Idle) {
        return;
    }
    m_join = Join::Failed;
    m_joinProblem = reason;
    show();
}

void ServerListPage::cancel()
{
    m_attempt.reset();
    m_connection.reset();
    m_join = Join::Idle;
    show();
}

QList<qsizetype> ServerListPage::shownServers() const
{
    QList<qsizetype> shown;
    for (qsizetype i = 0; i < m_servers.size(); ++i) {
        const ServerListEntry &server = m_servers.at(i);
        if (m_search.isEmpty() || server.name.contains(m_search, Qt::CaseInsensitive)
            || server.description.contains(m_search, Qt::CaseInsensitive)) {
            shown.append(i);
        }
    }
    return shown;
}

ui::Model ServerListPage::model() const
{
    const QList<qsizetype> shown = shownServers();
    ui::Model model;
    QList<ui::Model::Entry> &rows = model.lists[u"servers"_s];
    rows.reserve(shown.size());
    for (const qsizetype index : shown) {
        rows.append(m_rows.at(index));
        if (index == m_selected) {
            rows.back().insert(u"selected"_s, u"true"_s);
        }
    }

    auto &texts = model.texts;
    texts.insert(u"list.loading"_s, flag(m_isLoading));
    texts.insert(u"list.error"_s, m_loadError);
    const bool isLoaded = !m_isLoading && m_loadError.isEmpty();
    texts.insert(u"list.empty"_s, flag(isLoaded && m_servers.isEmpty()));
    texts.insert(u"list.nomatch"_s, flag(isLoaded && !m_servers.isEmpty() && shown.isEmpty()));
    texts.insert(u"search.text"_s, m_search);
    texts.insert(u"direct.text"_s, m_direct);
    texts.insert(u"direct.problem"_s, m_directProblem);

    const bool hasSelected = m_selected >= 0;
    const ServerListEntry selected = hasSelected ? m_servers.at(m_selected) : ServerListEntry();
    texts.insert(u"selected.any"_s, flag(hasSelected));
    texts.insert(u"selected.name"_s, selected.name);
    texts.insert(u"selected.description"_s,
                 selected.description.isEmpty() ? tr("This server has no description.") : selected.description);
    texts.insert(u"selected.unjoinable"_s, flag(hasSelected && !network::isJoinable(selected)));
    texts.insert(u"join.cannot"_s, flag(!hasSelected || !network::isJoinable(selected) || isBusy()));
    texts.insert(u"join.busy"_s, flag(isBusy()));

    QString status;
    QString action;
    switch (m_join) {
    case Join::Idle:
        break;
    case Join::Connecting:
        status = tr("Connecting to %1…").arg(m_joinName);
        action = tr("Cancel");
        break;
    case Join::Connected:
        status = m_playerCount >= 0 ? tr("Connected to %1, %n player(s) here", nullptr, m_playerCount).arg(m_joinName)
                                    : tr("Connected to %1").arg(m_joinName);
        action = tr("Disconnect");
        break;
    case Join::Failed:
        status = m_joinProblem;
        action = tr("Close");
        break;
    }
    texts.insert(u"join.status"_s, status);
    texts.insert(u"join.action"_s, action);
    texts.insert(u"join.failed"_s, flag(m_join == Join::Failed));
    return model;
}

void ServerListPage::show()
{
    m_screen.setModel(model());
}

} // namespace ao::app

#include "moc_serverlistpage.cpp"
