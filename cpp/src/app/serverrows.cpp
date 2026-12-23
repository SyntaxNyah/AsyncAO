#include "app/serverrows.h"

#include <QCoreApplication>

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using network::ServerListEntry;
using network::ServerSecurity;
using Entry = ui::Model::Entry;

namespace {

QString text(const char *source, int count = -1)
{
    return QCoreApplication::translate("ServerRows", source, nullptr, count);
}

QString flag(bool isSet)
{
    return isSet ? u"true"_s : QString();
}

ServerListEntry entryFor(const QString &name, const QUrl &url, const QString &description)
{
    ServerListEntry entry;
    entry.host = url.host();
    entry.name = name;
    entry.description = description;
    const auto port = static_cast<quint16>(url.port());
    (url.scheme() == u"wss" ? entry.secureWebSocketPort : entry.webSocketPort) = port;
    return entry;
}

ShownServer shown(const ServerListEntry &entry, bool isListed)
{
    ShownServer server;
    server.entry = entry;
    server.url = network::webSocketUrl(entry);
    server.id = server.isJoinable() ? server.url.toString() : u"%1:%2"_s.arg(entry.host).arg(entry.tcpPort.value_or(0));
    server.isListed = isListed;
    server.about = tidied(entry.description);
    server.line = onOneLine(server.about);
    return server;
}

// A server may have been saved under its plain address while the list now has an encrypted one, too.
bool isReachedBy(const ShownServer &server, const QUrl &url)
{
    ServerListEntry plain = server.entry;
    plain.secureWebSocketPort.reset();
    return server.url == url || (server.isJoinable() && network::webSocketUrl(plain) == url);
}

QString addressOf(const ShownServer &server)
{
    return server.isJoinable() ? server.url.authority() : server.id;
}

bool isFound(const ShownServer &server, const QString &search)
{
    return search.isEmpty() || server.entry.name.contains(search, Qt::CaseInsensitive)
        || server.entry.description.contains(search, Qt::CaseInsensitive)
        || addressOf(server).contains(search, Qt::CaseInsensitive);
}

// While searching, the text starts near the word that was found.
QString aboutFor(const ShownServer &server, const QString &search)
{
    constexpr qsizetype mostAhead = 60;
    constexpr qsizetype lead = 12;
    QString line = server.line;
    if (!search.isEmpty()) {
        qsizetype place = line.indexOf(search, 0, Qt::CaseInsensitive);
        if (place < 0) {
            const QString all = QString(server.about).replace(u'\n', u' ');
            place = all.indexOf(search, 0, Qt::CaseInsensitive);
            line = place < 0 ? line : all;
        }
        if (place > mostAhead) {
            line = u"… "_s + line.sliced(line.lastIndexOf(u' ', place - lead) + 1);
        }
    }
    return line.isEmpty() ? server.visit : line;
}

class RowWriter
{
public:
    explicit RowWriter(const ListState &state) : m_state(state) { }
    ~RowWriter() = default;
    Q_DISABLE_COPY_MOVE(RowWriter)

    void head(const char *kind, const QString &after = {})
    {
        endCard();
        m_rows.append({{u"kind"_s, QString::fromLatin1(kind)}, {u"after"_s, after}});
    }

    void servers(const QList<const ShownServer *> &servers)
    {
        for (const ShownServer *server : servers) {
            add(entryOf(*server, m_servers++));
        }
    }

    void add(Entry entry)
    {
        entry.insert(u"first"_s, flag(!m_isInCard));
        m_isInCard = true;
        m_rows.append(std::move(entry));
    }

    // The next row starts another box.
    void endCard()
    {
        if (std::exchange(m_isInCard, false)) {
            m_rows.last().insert(u"last"_s, u"true"_s);
        }
    }

    [[nodiscard]] QList<Entry> take()
    {
        endCard();
        return std::exchange(m_rows, {});
    }

private:
    [[nodiscard]] Entry entryOf(const ShownServer &server, qsizetype place) const
    {
        if (!m_state.edited.isEmpty() && server.id == m_state.edited) {
            return {{u"kind"_s, u"edit"_s}, {u"id"_s, server.id}, {u"saved"_s, u"true"_s}};
        }
        const bool isMarked = server.id == m_state.marked;
        const bool isJoining = server.id == m_state.joining;
        const ServerSecurity security = network::securityOf(server.entry);
        QString securityText = text(QT_TRANSLATE_NOOP("ServerRows", "Incompatible"));
        if (security == ServerSecurity::SecureWebSocket) {
            securityText = text(QT_TRANSLATE_NOOP("ServerRows", "Encrypted"));
        } else if (security == ServerSecurity::WebSocket) {
            securityText = text(QT_TRANSLATE_NOOP("ServerRows", "Not encrypted"));
        }
        QString label = text(QT_TRANSLATE_NOOP("ServerRows", "Join"));
        if (isJoining) {
            label = text(QT_TRANSLATE_NOOP("ServerRows", "Joining…"));
        } else if (server.id == m_state.joined) {
            label = text(QT_TRANSLATE_NOOP("ServerRows", "Leave"));
        }
        return {{u"kind"_s, u"server"_s},
                {u"id"_s, server.id},
                {u"element"_s, u"server-%1"_s.arg(place)},
                {u"name"_s, server.entry.name},
                {u"about"_s, aboutFor(server, m_state.search)},
                {u"players"_s, server.isListed ? QString::number(server.entry.players) : u"–"_s},
                {u"busy"_s, flag(server.isListed && server.entry.players > 0)},
                {u"secure"_s, flag(security == ServerSecurity::SecureWebSocket)},
                {u"plain"_s, flag(security == ServerSecurity::WebSocket)},
                {u"old"_s, flag(!server.isJoinable())},
                {u"saved"_s, flag(!server.savedAs.isEmpty())},
                {u"marked"_s, flag(isMarked)},
                {u"open"_s, flag(isMarked && m_state.isOpen)},
                {u"address"_s, addressOf(server)},
                {u"security"_s, securityText},
                {u"visit"_s, server.visit},
                {u"editable"_s, flag(server.canEdit())},
                {u"joining"_s, flag(isJoining)},
                {u"label"_s, label}};
    }

    const ListState &m_state;
    QList<Entry> m_rows;
    // So far.
    qsizetype m_servers = 0;
    bool m_isInCard = false;
};

} // namespace

void ServerRows::setPublic(const QList<ServerListEntry> &servers)
{
    m_public = servers;
    network::sortServers(m_public);
    merge();
}

void ServerRows::setSaved(const QList<SavedServer> &saved, const QList<ServerVisit> &visits, QDate today)
{
    m_saved = saved;
    m_visits = visits;
    m_today = today;
    merge();
}

void ServerRows::merge()
{
    m_servers.clear();
    m_savedServers.clear();
    m_visitedServers.clear();
    for (const ServerListEntry &entry : std::as_const(m_public)) {
        m_servers.append(shown(entry, true));
    }
    for (const SavedServer &saved : std::as_const(m_saved)) {
        const auto listed = std::ranges::find_if(
            m_servers, [&saved](const ShownServer &server) { return isReachedBy(server, saved.url); });
        ShownServer server = listed == m_servers.end()
            ? shown(entryFor(saved.name, saved.url, saved.description), false)
            : m_servers.takeAt(listed - m_servers.begin());
        server.savedAs = saved.url;
        m_savedServers.append(server);
    }
    for (const ServerVisit &visit : std::as_const(m_visits)) {
        constexpr qsizetype mostShown = 30;
        const auto isIt = [&visit](const ShownServer &server) { return isReachedBy(server, visit.url); };
        if (m_visitedServers.size() < mostShown && std::ranges::none_of(m_savedServers, isIt)) {
            m_visitedServers.append(shown(entryFor(visit.name, visit.url, {}), false));
        }
    }
    for (QList<ShownServer> *servers : {&m_savedServers, &m_servers, &m_visitedServers}) {
        for (ShownServer &server : *servers) {
            const auto visit = std::ranges::find_if(
                m_visits, [&server](const ServerVisit &each) { return isReachedBy(server, each.url); });
            server.visit = visit == m_visits.end() ? text(QT_TRANSLATE_NOOP("ServerRows", "Never visited"))
                                                   : text(QT_TRANSLATE_NOOP("ServerRows", "Last visit: %1"))
                                                         .arg(visitedWhen(visit->at.toLocalTime().date(), m_today));
        }
    }
}

const ShownServer *ServerRows::find(const QString &id) const
{
    for (const QList<ShownServer> *servers : {&m_savedServers, &m_servers, &m_visitedServers}) {
        const auto found = std::ranges::find(*servers, id, &ShownServer::id);
        if (found != servers->end()) {
            return &*found;
        }
    }
    return nullptr;
}

ServerCounts ServerRows::counts(bool showsOld) const
{
    ServerCounts counts;
    for (const ServerListEntry &entry : m_public) {
        const bool isOld = !network::isJoinable(entry);
        counts.old += isOld ? 1 : 0;
        if (!isOld || showsOld) {
            ++counts.servers;
            counts.players += entry.players;
        }
    }
    return counts;
}

ServerRows::Groups ServerRows::groups(const ListState &state) const
{
    Groups groups;
    for (const ShownServer &server : m_savedServers) {
        if (isFound(server, state.search)) {
            groups.saved.append(&server);
        }
    }
    for (const ShownServer &server : m_servers) {
        if (!isFound(server, state.search)) {
            continue;
        }
        if (server.isJoinable()) {
            groups.open.append(&server);
        } else if (state.showsOld) {
            groups.old.append(&server);
        } else {
            ++groups.hidden;
        }
    }
    for (const ShownServer &server : m_visitedServers) {
        if (state.isFailed && isFound(server, state.search)) {
            groups.visited.append(&server);
        }
    }
    return groups;
}

QStringList ServerRows::ids(const ListState &state) const
{
    const Groups all = groups(state);
    QStringList ids;
    for (const auto *group : {&all.saved, &all.open, &all.visited, &all.old}) {
        for (const ShownServer *server : *group) {
            ids.append(server->id);
        }
    }
    return ids;
}

QList<Entry> ServerRows::rows(const ListState &state) const
{
    const Groups all = groups(state);
    const qsizetype found = all.saved.size() + all.open.size() + all.visited.size() + all.old.size();
    RowWriter writer(state);

    if (state.search.isEmpty() || !all.saved.isEmpty() || found == 0) {
        writer.head("saved-head",
                    m_savedServers.isEmpty()
                        ? text(QT_TRANSLATE_NOOP("ServerRows", "Click the star of a server to keep it here."))
                        : QString());
        writer.servers(all.saved);
        writer.add({{u"kind"_s, state.isByAddress ? u"address"_s : u"tools"_s}});
    }
    if (state.isLoading) {
        constexpr int loadingRows = 15;
        writer.head("loading-head");
        for (int i = 0; i < loadingRows; ++i) {
            // Bars of different lengths look like text.
            writer.add(
                {{u"kind"_s, u"loading"_s}, {u"longname"_s, flag(i % 2 == 1)}, {u"longabout"_s, flag(i / 2 % 2 == 1)}});
        }
    } else if (state.isFailed) {
        writer.endCard();
        writer.add({{u"kind"_s, u"failed"_s}});
    } else {
        writer.head("public-head");
        writer.servers(all.open);
    }
    if (!all.visited.isEmpty()) {
        writer.head("visited-head");
        writer.servers(all.visited);
    }
    if (!all.old.isEmpty()) {
        writer.head("old-head");
        writer.servers(all.old);
    }
    if (!state.search.isEmpty() && all.hidden > 0) {
        writer.endCard();
        writer.add(
            {{u"kind"_s, u"hidden"_s},
             {u"about"_s,
              all.hidden == 1 ? text(QT_TRANSLATE_NOOP("ServerRows", "One of them matches your search. Click to show."))
                              : text(QT_TRANSLATE_NOOP("ServerRows", "%n of them match your search. Click to show."),
                                     static_cast<int>(all.hidden))}});
    } else if (!state.search.isEmpty() && found == 0) {
        writer.endCard();
        writer.add({{u"kind"_s, u"no-match"_s}});
    }
    return writer.take();
}

} // namespace ao::app
