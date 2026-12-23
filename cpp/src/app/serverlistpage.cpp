#include "app/serverlistpage.h"

#include "app/action.h"
#include "app/settingspage.h"
#include "identity/hardwareid.h"

#include <QClipboard>
#include <QDesktopServices>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QRandomGenerator>

#include <algorithm>
#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using network::ServerListEntry;

namespace {

constexpr std::chrono::milliseconds noteTime{4500};
// The second click of a double click does not stop the connection that the first one started.
constexpr std::chrono::milliseconds stopDelay{600};

QString flag(bool isSet)
{
    return isSet ? u"true"_s : QString();
}

// The servers write the links, so nothing but web pages is opened.
void openWebPage(const QUrl &url)
{
    if (url.scheme() == u"https" || url.scheme() == u"http") {
        QDesktopServices::openUrl(url);
    }
}

} // namespace

void ServerListPage::Form::setAddress(const QString &text)
{
    address = text;
    isWrong = false;
    if (text.startsWith(u"wss://", Qt::CaseInsensitive)) {
        isSecure = true;
    } else if (text.startsWith(u"ws://", Qt::CaseInsensitive)) {
        isSecure = false;
    }
}

std::optional<QUrl> ServerListPage::Form::url()
{
    const auto url = network::parseDirectAddress(address, isSecure);
    isWrong = !url;
    return url ? std::optional(*url) : std::nullopt;
}

ServerListPage::ServerListPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords,
                               Connections &connections, Presence &presence, QList<QUrl> listAddresses)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_passwords(passwords), m_connections(connections),
      m_presence(presence), m_listAddresses(std::move(listAddresses)), m_saved(settings)
{
    m_noteTimer.setSingleShot(true);
    m_noteTimer.setInterval(noteTime);
    connect(&m_noteTimer, &QTimer::timeout, this, [this] {
        m_note.clear();
        show();
    });
    connect(&m_screen, &ui::Screen::valueEdited, this, &ServerListPage::edit);
    connect(&m_screen, &ui::Screen::actionRequested, this, &ServerListPage::run);
    connect(&m_screen, &ui::Screen::keyPressed, this, &ServerListPage::useKey);
    updateSaved();
    fetch();
}

ServerListPage::~ServerListPage()
{
    m_presence.leaveServer();
}

const QHash<QString, ServerListPage::Command> &ServerListPage::commands()
{
    using Page = ServerListPage;
    static const QHash<QString, Command> commands{
        {u"press"_s, [](Page &page, const QString &id) { page.press(id); }},
        {u"join"_s, [](Page &page, const QString &id) { page.joinServer(id); }},
        {u"join-marked"_s, [](Page &page, const QString &) { page.joinServer(page.m_marked); }},
        {u"join-last"_s, [](Page &page, const QString &) { page.joinLast(); }},
        {u"join-again"_s, [](Page &page, const QString &) { page.joinAgain(); }},
        {u"leave"_s, [](Page &page, const QString &) { page.stop(); }},
        {u"star"_s, [](Page &page, const QString &id) { page.toggleSaved(id); }},
        {u"edit"_s, [](Page &page, const QString &id) { page.startEdit(id); }},
        {u"edit-save"_s, [](Page &page, const QString &) { page.saveEdit(); }},
        {u"edit-cancel"_s, [](Page &page, const QString &) { page.m_edited.clear(); }},
        {u"edit-remove"_s,
         [](Page &page, const QString &) { page.toggleSaved(std::exchange(page.m_edited, QString())); }},
        {u"edit-secure"_s, [](Page &page, const QString &) { page.m_edit.isSecure = !page.m_edit.isSecure; }},
        {u"address-open"_s, [](Page &page, const QString &) { page.openForm(); }},
        {u"address-close"_s, [](Page &page, const QString &) { page.closeForm(); }},
        {u"address-secure"_s, [](Page &page, const QString &) { page.m_form.isSecure = !page.m_form.isSecure; }},
        {u"address-join"_s, [](Page &page, const QString &) { page.connectByAddress(); }},
        {u"address-save"_s, [](Page &page, const QString &) { page.saveAddress(); }},
        {u"export"_s, [](Page &page, const QString &) { page.copySaved(); }},
        {u"import"_s, [](Page &page, const QString &) { page.pasteSaved(); }},
        {u"toggle-old"_s, [](Page &page, const QString &) { page.m_showsOld = !page.m_showsOld; }},
        {u"search-clear"_s,
         [](Page &page, const QString &) {
             page.setSearch({});
             page.m_screen.focus(u"search"_s);
         }},
        {u"reload"_s, [](Page &page, const QString &) { page.fetch(); }},
        {u"browse"_s, [](Page &, const QString &link) { openWebPage(QUrl(link)); }},
        {u"strip-close"_s,
         [](Page &page, const QString &) {
             page.m_joinProblem.clear();
             page.m_form.isWrong = false;
             page.m_edit.isWrong = false;
         }},
        {u"fanat"_s,
         [](Page &page, const QString &) {
             page.say(QRandomGenerator::global()->bounded(2) == 0 ? u"don't forget FantaCrypt!"_s : u"SERGEI!!!!"_s);
         }},
    };
    return commands;
}

void ServerListPage::run(const QString &action)
{
    const Action parsed = parseAction(action);
    if (const Command command = commands().value(parsed.name)) {
        command(*this, parsed.argument);
        show();
    }
}

void ServerListPage::edit(const QString &name, const QString &value)
{
    if (name == u"search.text") {
        setSearch(value);
    } else if (name == u"address.text") {
        m_form.setAddress(value);
    } else if (name == u"address.name") {
        m_form.name = value;
    } else if (name == u"edit.text") {
        m_edit.setAddress(value);
    } else if (name == u"edit.name") {
        m_edit.name = value;
    }
    show();
}

void ServerListPage::useKey(QKeyEvent *event)
{
    const QString focused = m_screen.focusedId();
    bool isUsed = false;
    if (event->key() == Qt::Key_Escape) {
        isUsed = closeNearest();
    } else if (focused.isEmpty() || focused == u"search") {
        isUsed = useMovingKey(event->key(), event->modifiers()) || (focused.isEmpty() && useListKey(*event));
    }
    if (isUsed) {
        event->accept();
        show();
    }
}

bool ServerListPage::useListKey(const QKeyEvent &event)
{
    switch (event.key()) {
    case Qt::Key_Return:
    case Qt::Key_Enter:
        joinServer(m_marked);
        return true;
    case Qt::Key_Left:
    case Qt::Key_Right:
        m_isOpen = event.key() == Qt::Key_Right && !m_marked.isEmpty();
        m_screen.reveal(u"marked"_s);
        return true;
    default:
        break;
    }
    const QString text = event.text();
    const bool isCommand = (event.modifiers() & (Qt::ControlModifier | Qt::AltModifier | Qt::MetaModifier)) != 0;
    if (isCommand || text.trimmed().isEmpty() || !text.front().isPrint()) {
        return false;
    }
    setSearch(m_search + text);
    m_screen.focus(u"search"_s);
    return true;
}

bool ServerListPage::useMovingKey(int key, Qt::KeyboardModifiers modifiers)
{
    constexpr qsizetype pageRows = 10;
    qsizetype steps = 0;
    switch (key) {
    case Qt::Key_Down:
        steps = 1;
        break;
    case Qt::Key_Up:
        steps = -1;
        break;
    case Qt::Key_PageDown:
        steps = pageRows;
        break;
    case Qt::Key_PageUp:
        steps = -pageRows;
        break;
    default:
        return false;
    }
    if (!modifiers.testFlag(Qt::AltModifier)) {
        moveMark(steps);
        return true;
    }
    if (const ShownServer *server = m_rows.find(m_marked); server != nullptr && !server->savedAs.isEmpty()) {
        m_saved.move(server->savedAs, steps);
        updateSaved();
        m_screen.reveal(u"marked"_s);
    }
    return true;
}

bool ServerListPage::closeNearest()
{
    const bool isTyping = !m_screen.focusedId().isEmpty();
    if (!m_edited.isEmpty()) {
        m_edited.clear();
    } else if (m_join == Join::Connecting) {
        stop();
    } else if (m_isOpen) {
        m_isOpen = false;
    } else if (!m_search.isEmpty()) {
        setSearch({});
    } else if (m_isByAddress) {
        closeForm();
    } else if (!m_joinProblem.isEmpty()) {
        m_joinProblem.clear();
    } else if (!isTyping) {
        return false;
    }
    m_screen.focus({});
    return true;
}

void ServerListPage::fetch()
{
    if (m_isLoading) {
        return;
    }
    m_isLoading = true;
    m_loadError.clear();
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
    m_rows.setPublic(servers);
    markFirst();
    show();
}

void ServerListPage::onFailed(const QString &error)
{
    m_isLoading = false;
    m_loadError = error;
    if (m_rows.hasPublic()) {
        say(tr("The list could not be loaded again: %1").arg(error));
    }
    markFirst();
    show();
}

void ServerListPage::updateSaved()
{
    m_rows.setSaved(m_saved.saved(), m_saved.visits(), QDate::currentDate());
}

void ServerListPage::markFirst()
{
    if (m_wasMarked) {
        return;
    }
    const QStringList ids = m_rows.ids(state());
    const QList<ServerVisit> visits = m_saved.visits();
    const QString last = visits.isEmpty() ? QString() : visits.constFirst().url.toString();
    if (!ids.isEmpty()) {
        mark(ids.contains(last) ? last : ids.constFirst());
    }
}

void ServerListPage::mark(const QString &id)
{
    m_wasMarked = true;
    if (m_marked != id) {
        m_marked = id;
        m_isOpen = false;
    }
}

void ServerListPage::moveMark(qsizetype steps)
{
    const QStringList ids = m_rows.ids(state());
    if (ids.isEmpty()) {
        return;
    }
    const qsizetype place = ids.indexOf(m_marked);
    // Without a mark it is the nearest end of the list.
    const qsizetype from = place < 0 && steps < 0 ? ids.size() : place;
    mark(ids.at(std::clamp<qsizetype>(place < 0 ? from + (steps > 0 ? 1 : -1) : from + steps, 0, ids.size() - 1)));
    m_screen.reveal(u"marked"_s);
}

// The first click opens the server's text, the second one joins.
void ServerListPage::press(const QString &id)
{
    const ShownServer *server = m_rows.find(id);
    if (server == nullptr) {
        return;
    }
    const bool wasMarked = m_marked == id;
    if (wasMarked && m_isOpen && server->isJoinable()) {
        joinServer(id);
        return;
    }
    mark(id);
    m_isOpen = !wasMarked || !m_isOpen;
    m_edited.clear();
    m_screen.focus({});
    m_screen.reveal(u"marked"_s);
}

void ServerListPage::setSearch(const QString &search)
{
    if (search == m_search) {
        return;
    }
    m_search = search;
    m_isOpen = false;
    if (!m_search.trimmed().isEmpty()) {
        const QStringList ids = m_rows.ids(state());
        mark(ids.isEmpty() ? QString() : ids.constFirst());
    }
    m_screen.reveal(u"marked"_s);
}

void ServerListPage::say(const QString &text)
{
    m_note = text;
    m_noteTimer.start();
}

void ServerListPage::toggleSaved(const QString &id)
{
    const ShownServer *server = m_rows.find(id);
    if (server == nullptr || !server->isJoinable()) {
        return;
    }
    const QString name = server->entry.name;
    if (server->savedAs.isEmpty()) {
        m_saved.save({.name = name, .url = server->url, .description = server->entry.description});
        say(tr("%1 is saved and stays on top.").arg(name));
    } else {
        m_saved.remove(server->savedAs);
        say(tr("%1 is no longer saved.").arg(name));
    }
    updateSaved();
}

void ServerListPage::openForm()
{
    setSearch({});
    mark({});
    m_edited.clear();
    m_isByAddress = true;
    m_screen.focus(u"address"_s);
}

void ServerListPage::closeForm()
{
    m_isByAddress = false;
    m_form = {};
    m_screen.focus({});
}

void ServerListPage::connectByAddress()
{
    if (m_join == Join::Connecting) {
        stop();
        return;
    }
    const auto url = m_form.url();
    if (!url) {
        m_screen.focus(u"address"_s);
        return;
    }
    const QString name = m_form.name.trimmed();
    join({.url = *url, .name = name.isEmpty() ? url->authority() : keep(*url, name), .listedName = {}});
}

void ServerListPage::saveAddress()
{
    const auto url = m_form.url();
    if (!url) {
        m_screen.focus(u"address"_s);
        return;
    }
    const QString name = keep(*url, m_form.name.trimmed());
    closeForm();
    mark(url->toString());
    m_screen.reveal(u"marked"_s);
    say(tr("%1 is saved and stays on top.").arg(name));
}

QString ServerListPage::keep(const QUrl &url, const QString &name)
{
    const ShownServer *known = m_rows.find(url.toString());
    QString shownName = name;
    if (shownName.isEmpty()) {
        shownName = known != nullptr ? known->entry.name : url.authority();
    }
    m_saved.save(
        {.name = shownName, .url = url, .description = known != nullptr ? known->entry.description : QString()});
    updateSaved();
    return shownName;
}

void ServerListPage::startEdit(const QString &id)
{
    const ShownServer *server = m_rows.find(id);
    if (server == nullptr || !server->canEdit()) {
        return;
    }
    m_edited = id;
    m_isOpen = false;
    m_edit = {.address = server->url.authority(),
              .name = server->entry.name,
              .isSecure = server->url.scheme() == u"wss",
              .isWrong = false};
    m_screen.focus(u"edit-name"_s);
}

void ServerListPage::saveEdit()
{
    const ShownServer *server = m_rows.find(m_edited);
    const auto url = m_edit.url();
    if (server == nullptr || !url) {
        m_screen.focus(u"edit-address"_s);
        return;
    }
    const QString name = m_edit.name.trimmed().isEmpty() ? url->authority() : m_edit.name.trimmed();
    if (!m_saved.change(server->savedAs, {.name = name, .url = *url, .description = server->entry.description})) {
        say(tr("You already saved a server with that address."));
        return;
    }
    updateSaved();
    m_edited.clear();
    mark(url->toString());
    m_screen.focus({});
    say(tr("%1 is saved.").arg(name));
}

void ServerListPage::copySaved()
{
    QGuiApplication::clipboard()->setText(QString::fromUtf8(m_saved.asText()));
    say(tr("Copied %n saved server(s) as text.", nullptr, static_cast<int>(m_saved.saved().size())));
}

void ServerListPage::pasteSaved()
{
    // Longer than any list of servers, and still read at once.
    constexpr qsizetype longestText = qsizetype{1024} * 1024;
    const QString text = QGuiApplication::clipboard()->text();
    if (text.trimmed().isEmpty()) {
        say(tr("The clipboard is empty. Copy the text of the servers first."));
        return;
    }
    const auto added = text.size() > longestText ? std::nullopt : m_saved.addFromText(text.toUtf8());
    if (!added) {
        say(tr("There are no servers on the clipboard."));
    } else if (*added == 0) {
        say(tr("Nothing new, all of them are saved already."));
    } else {
        say(tr("Added %1 from the clipboard.").arg(*added));
    }
    updateSaved();
}

void ServerListPage::joinServer(const QString &id)
{
    const ShownServer *server = m_rows.find(id);
    if (server == nullptr) {
        return;
    }
    mark(id);
    if (!server->isJoinable()) {
        say(tr("This server is incompatible. Only its owner can change that."));
        return;
    }
    if (m_join != Join::Idle && m_target.url == server->url) {
        if (m_join == Join::Connected || m_sinceJoin.durationElapsed() >= stopDelay) {
            stop();
        }
        return;
    }
    join({.url = server->url,
          .name = server->entry.name,
          .listedName = server->isListed ? server->entry.name : QString()});
}

void ServerListPage::joinLast()
{
    if (const QList<ServerVisit> visits = m_saved.visits(); !visits.isEmpty()) {
        const ShownServer *server = m_rows.find(visits.constFirst().url.toString());
        const bool isListed = server != nullptr && server->isListed;
        join({.url = visits.constFirst().url,
              .name = visits.constFirst().name,
              .listedName = isListed ? server->entry.name : QString()});
    }
}

void ServerListPage::joinAgain()
{
    join(Target(m_target));
}

void ServerListPage::join(const Target &target)
{
    leave();
    m_join = Join::Connecting;
    m_target = target;
    m_joinProblem.clear();
    m_note.clear();
    m_sinceJoin.start();
    m_playerCount = -1;
    m_attempt = std::make_unique<QObject>();
    show();
    withProxySettings(m_settings, m_passwords, m_attempt.get(),
                      [this](const network::ProxySettings &proxy) { start(proxy); });
}

void ServerListPage::start(const network::ProxySettings &proxy)
{
    const QUrl url = m_target.url;
    m_connection = m_connections.create({.url = url, .proxy = proxy, .hardwareId = identity::hardwareIdFor(url)});
    const QObject *listeners = m_attempt.get();
    connect(m_connection->firstPlayer().get(), &courtroom::PlayerSession::ready, listeners, [this] { onReady(); });
    connect(m_connection->firstPlayer().get(), &courtroom::PlayerSession::refused, listeners,
            [this](const QString &reason) { fail(tr("%1 refused you: %2").arg(m_target.name, reason)); });
    connect(m_connection->server(), &courtroom::ServerSession::playersChanged, listeners,
            [this](const QList<courtroom::Player> &players) {
                m_playerCount = static_cast<int>(players.size());
                show();
            });
    connect(m_connection.get(), &Connection::closed, listeners, [this](const QString &error) {
        fail(error.isEmpty() ? tr("%1 closed the connection.").arg(m_target.name)
                             : tr("%1: %2").arg(m_target.name, error));
    });
    m_connection->open();
}

void ServerListPage::onReady()
{
    m_join = Join::Connected;
    m_presence.enterServer(m_target.listedName);
    m_saved.visited({.name = m_target.name, .url = m_target.url, .at = QDateTime::currentDateTime()});
    updateSaved();
    closeForm();
    m_edited.clear();
    m_isOpen = false;
    setSearch({});
    show();
}

void ServerListPage::fail(const QString &reason)
{
    // The first reason is the real one; the end of the connection comes after it.
    if (m_join == Join::Idle) {
        return;
    }
    m_join = Join::Idle;
    m_joinProblem = reason;
    m_presence.leaveServer();
    show();
}

void ServerListPage::leave()
{
    m_attempt.reset();
    m_connection.reset();
    m_join = Join::Idle;
    m_presence.leaveServer();
}

void ServerListPage::stop()
{
    const bool wasOnServer = m_join == Join::Connected;
    leave();
    say(wasOnServer ? tr("You left %1.").arg(m_target.name) : tr("Stopped connecting."));
}

ListState ServerListPage::state() const
{
    const QString target = m_target.url.toString();
    return {.search = m_search.trimmed(),
            .marked = m_marked,
            .isOpen = m_isOpen,
            .showsOld = m_showsOld,
            .isLoading = m_isLoading && !m_rows.hasPublic(),
            .isFailed = !m_loadError.isEmpty() && !m_rows.hasPublic(),
            .edited = m_edited,
            .joining = m_join == Join::Connecting ? target : QString(),
            .joined = m_join == Join::Connected ? target : QString(),
            .isByAddress = m_isByAddress};
}

QString ServerListPage::countText() const
{
    const ListState now = state();
    if (now.isLoading) {
        return tr("Loading …");
    }
    if (now.isFailed) {
        return tr("List not loaded");
    }
    const ServerCounts counts = m_rows.counts(m_showsOld);
    const QString servers = counts.servers == 1 ? tr("1 server") : tr("%1 servers").arg(counts.servers);
    const QString players = counts.players == 1 ? tr("1 player") : tr("%1 players").arg(counts.players);
    return u"%1, %2"_s.arg(servers, players);
}

QString ServerListPage::hint() const
{
    if (!m_note.isEmpty()) {
        return m_note;
    }
    if (m_join == Join::Connecting) {
        return tr("Connecting to %1…").arg(m_target.name);
    }
    if (m_isOpen && !m_marked.isEmpty()) {
        return tr("Enter or a second click joins, Escape closes it.");
    }
    const ShownServer *marked = m_rows.find(m_marked);
    if (marked != nullptr && !marked->savedAs.isEmpty()) {
        return tr("Alt and the arrow keys move a saved server.");
    }
    return tr("Click a server to read about it, Enter joins it.");
}

void ServerListPage::addStrip(ui::Model &model) const
{
    QString text = m_joinProblem;
    if (m_form.isWrong || m_edit.isWrong) {
        text = tr("That is not an address. Write it like 127.0.0.1:50001 or wss://example.com:443.");
    }
    model.texts.insert(u"problem.text"_s, text);
    model.texts.insert(u"problem.again"_s, flag(text == m_joinProblem));

    QString joined;
    if (m_join == Join::Connected) {
        joined = m_playerCount == 1 ? tr("You are on %1, with 1 player.").arg(m_target.name)
            : m_playerCount >= 0    ? tr("You are on %1, with %2 players.").arg(m_target.name).arg(m_playerCount)
                                    : tr("You are on %1.").arg(m_target.name);
    }
    model.texts.insert(u"joined.text"_s, joined);
}

void ServerListPage::addForms(ui::Model &model) const
{
    auto &texts = model.texts;
    texts.insert(u"address.text"_s, m_form.address);
    texts.insert(u"address.name"_s, m_form.name);
    texts.insert(u"address.secure"_s, flag(m_form.isSecure));
    texts.insert(u"address.wrong"_s, flag(m_form.isWrong));
    texts.insert(u"address.label"_s, m_join == Join::Connecting ? tr("Joining…") : tr("Connect"));
    texts.insert(u"edit.text"_s, m_edit.address);
    texts.insert(u"edit.name"_s, m_edit.name);
    texts.insert(u"edit.secure"_s, flag(m_edit.isSecure));
    texts.insert(u"edit.wrong"_s, flag(m_edit.isWrong));
}

ui::Model ServerListPage::model() const
{
    ui::Model model;
    model.lists.insert(u"rows"_s, m_rows.rows(state()));

    auto &texts = model.texts;
    const ShownServer *marked = m_rows.find(m_marked);
    if (m_isOpen && marked != nullptr) {
        QString about = marked->about;
        if (about.isEmpty()) {
            about = marked->isListed ? tr("This server has no text.")
                                     : tr("You saved this server. It is not in the public list.");
        }
        QList<ui::Model::Entry> &words = model.lists[u"words"_s];
        for (const Word &word : wordsOf(about)) {
            words.append({{u"text"_s, word.text}, {u"link"_s, word.link}, {u"starts"_s, flag(word.startsLine)}});
        }
    }
    texts.insert(u"list.count"_s, countText());
    texts.insert(u"list.busy"_s, flag(m_isLoading));
    texts.insert(u"list.error"_s, m_loadError);
    const qsizetype old = m_rows.counts(false).old;
    texts.insert(u"list.old"_s, old > 0 ? tr("Show incompatible (%1)").arg(old) : QString());
    texts.insert(u"list.showsold"_s, flag(m_showsOld));
    texts.insert(u"search.text"_s, m_search);
    texts.insert(u"saved.any"_s, flag(!m_saved.saved().isEmpty()));
    const QList<ServerVisit> visits = m_saved.visits();
    const bool showsLast = !visits.isEmpty() && m_join == Join::Idle && m_joinProblem.isEmpty();
    texts.insert(u"last.name"_s, showsLast ? visits.constFirst().name : QString());
    texts.insert(u"hint"_s, hint());
    texts.insert(u"hint.isnote"_s, flag(!m_note.isEmpty()));
    addStrip(model);
    addForms(model);
    return model;
}

void ServerListPage::show()
{
    m_screen.setModel(model());
}

} // namespace ao::app

#include "moc_serverlistpage.cpp"
