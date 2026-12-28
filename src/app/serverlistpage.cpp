// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/serverlistpage.h"

#include "app/linkquestion.h"
#include "app/proxysettings.h"
#include "app/typing.h"
#include "identity/hardwareid.h"
#include "ui/flag.h"

#include <QClipboard>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QRandomGenerator>

#include <algorithm>
#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using network::ServerListEntry;
using ui::flag;

namespace {

// The second click of a double click does not stop the connection that the first one started.
constexpr std::chrono::milliseconds stopDelay{600};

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
                               Connections &connections, QList<QUrl> listAddresses)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_passwords(passwords), m_connections(connections),
      m_listAddresses(std::move(listAddresses)), m_saved(settings)
{
    handleActions();
    handleValues();
    connect(&m_handlers, &Handlers::finished, this, &ServerListPage::show);
    connect(&m_note, &Note::ended, this, &ServerListPage::show);
    connect(&m_screen, &ui::Screen::keyPressed, this, &ServerListPage::useKey);
    updateSaved();
    fetch();
}

ServerListPage::~ServerListPage() = default;

void ServerListPage::handleActions()
{
    m_handlers.onAction(u"press"_s, {{u"rows"_s}}, [this](const QString &id) { press(id); });
    m_handlers.onAction(u"join"_s, {{u"rows"_s}}, [this](const QString &id) { joinServer(id); });
    m_handlers.onAction(u"join-marked"_s, [this](const QString &) { joinServer(m_marked); });
    m_handlers.onAction(u"join-last"_s, [this](const QString &) { joinLast(); });
    m_handlers.onAction(u"join-again"_s, [this](const QString &) { joinAgain(); });
    m_handlers.onAction(u"star"_s, {{u"rows"_s}}, [this](const QString &id) { toggleSaved(id); });
    m_handlers.onAction(u"edit"_s, {{u"rows"_s}}, [this](const QString &id) { startEdit(id); });
    m_handlers.onAction(u"edit-save"_s, [this](const QString &) { saveEdit(); });
    m_handlers.onAction(u"edit-cancel"_s, [this](const QString &) { m_edited.clear(); });
    m_handlers.onAction(u"edit-remove"_s, [this](const QString &) { toggleSaved(std::exchange(m_edited, QString())); });
    m_handlers.onAction(u"address-open"_s, [this](const QString &) { openForm(); });
    m_handlers.onAction(u"address-close"_s, [this](const QString &) { closeForm(); });
    m_handlers.onAction(u"address-join"_s, [this](const QString &) { connectByAddress(); });
    m_handlers.onAction(u"address-save"_s, [this](const QString &) { saveAddress(); });
    m_handlers.onAction(u"export"_s, [this](const QString &) { copySaved(); });
    m_handlers.onAction(u"import"_s, [this](const QString &) { pasteSaved(); });
    m_handlers.onAction(u"show-old"_s, [this](const QString &) { m_showsOld = true; });
    connect(&m_search, &SearchText::changed, this, &ServerListPage::onSearchChanged);
    m_handlers.onAction(u"reload"_s, [this](const QString &) { fetch(); });
    m_handlers.onAction(u"browse"_s, {{u"words"_s, u"link"_s}}, [this](const QString &page) {
        if (m_screen.window() != nullptr) {
            LinkQuestion::ask(*m_screen.window(), QUrl(page));
        }
    });
    m_handlers.onAction(u"problem-close"_s, [this](const QString &) {
        m_joinProblem.clear();
        m_form.isWrong = false;
        m_edit.isWrong = false;
    });
    m_handlers.onAction(u"fanat"_s, [this](const QString &) {
        m_note.say(QRandomGenerator::global()->bounded(2) == 0 ? u"don't forget FantaCrypt!"_s : u"SERGEI!!!!"_s);
    });
}

void ServerListPage::handleValues()
{
    m_handlers.onValue(u"address.text"_s, [this](const QString &text) { m_form.setAddress(text); });
    m_handlers.onValue(u"address.name"_s, [this](const QString &name) { m_form.name = name; });
    m_handlers.onValue(u"address.secure"_s, [this](const QString &isOn) { m_form.isSecure = ui::isTrue(isOn); });
    m_handlers.onValue(u"edit.text"_s, [this](const QString &text) { m_edit.setAddress(text); });
    m_handlers.onValue(u"edit.name"_s, [this](const QString &name) { m_edit.name = name; });
    m_handlers.onValue(u"edit.secure"_s, [this](const QString &isOn) { m_edit.isSecure = ui::isTrue(isOn); });
    m_handlers.onValue(u"list.showsold"_s, [this](const QString &isOn) { m_showsOld = ui::isTrue(isOn); });
}

void ServerListPage::useKey(QKeyEvent *event)
{
    const QString focused = m_screen.focusedId();
    bool isUsed = false;
    if (event->key() == Qt::Key_Escape) {
        isUsed = closeNearest();
    } else if (focused.isEmpty() || m_search.hasFocus()) {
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
    const QString text = typedText(event);
    if (text.isEmpty()) {
        return false;
    }
    m_search.setText(m_search.text() + text);
    m_search.focus();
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
    } else if (m_isJoining) {
        stop();
    } else if (m_isOpen) {
        m_isOpen = false;
    } else if (!m_search.isEmpty()) {
        m_search.clear();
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
        const QUrl chosen = network::serverListAddress(m_settings.serverListAddress());
        const QList<QUrl> addresses = chosen.isValid() ? QList{chosen} : m_listAddresses;
        m_fetcher = new network::ServerListFetcher(addresses, proxy, network::ServerListFetcher::defaultTransferTimeout,
                                                   this);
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
        m_note.say(tr("The list could not be loaded again: %1").arg(error));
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
    const qsizetype index = ids.indexOf(m_marked);
    // Without a mark it is the nearest end of the list.
    const qsizetype from = index < 0 && steps < 0 ? ids.size() : index;
    mark(ids.at(std::clamp<qsizetype>(index < 0 ? from + (steps > 0 ? 1 : -1) : from + steps, 0, ids.size() - 1)));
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

void ServerListPage::onSearchChanged()
{
    m_isOpen = false;
    if (!m_search.isEmpty()) {
        const QStringList ids = m_rows.ids(state());
        mark(ids.isEmpty() ? QString() : ids.constFirst());
    }
    m_screen.reveal(u"marked"_s);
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
        m_note.say(tr("%1 is saved and stays on top.").arg(name));
    } else {
        m_saved.remove(server->savedAs);
        m_note.say(tr("%1 is no longer saved.").arg(name));
    }
    updateSaved();
}

void ServerListPage::openForm()
{
    m_search.clear();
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
    if (m_isJoining) {
        stop();
        return;
    }
    const auto url = m_form.url();
    if (!url) {
        m_screen.focus(u"address"_s);
        return;
    }
    const QString name = m_form.name.trimmed();
    join({.url = *url, .name = name.isEmpty() ? url->authority() : saveServer(*url, name), .listedName = {}});
}

void ServerListPage::saveAddress()
{
    const auto url = m_form.url();
    if (!url) {
        m_screen.focus(u"address"_s);
        return;
    }
    const QString name = saveServer(*url, m_form.name.trimmed());
    closeForm();
    mark(url->toString());
    m_screen.reveal(u"marked"_s);
    m_note.say(tr("%1 is saved and stays on top.").arg(name));
}

QString ServerListPage::saveServer(const QUrl &url, const QString &name)
{
    const ShownServer *listed = m_rows.find(url.toString());
    QString shownName = name;
    if (shownName.isEmpty()) {
        shownName = listed != nullptr ? listed->entry.name : url.authority();
    }
    m_saved.save(
        {.name = shownName, .url = url, .description = listed != nullptr ? listed->entry.description : QString()});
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
        m_note.say(tr("You already saved a server with that address."));
        return;
    }
    updateSaved();
    m_edited.clear();
    mark(url->toString());
    m_screen.focus({});
    m_note.say(tr("%1 is saved.").arg(name));
}

void ServerListPage::copySaved()
{
    QGuiApplication::clipboard()->setText(QString::fromUtf8(m_saved.asText()));
    m_note.say(tr("Copied %n saved server(s) as text.", nullptr, static_cast<int>(m_saved.saved().size())));
}

void ServerListPage::pasteSaved()
{
    // Longer than any list of servers, and still read at once.
    constexpr qsizetype longestText = qsizetype{1024} * 1024;
    const QString text = QGuiApplication::clipboard()->text();
    if (text.trimmed().isEmpty()) {
        m_note.say(tr("The clipboard is empty. Copy the text of the servers first."));
        return;
    }
    const auto added = text.size() > longestText ? std::nullopt : m_saved.addFromText(text.toUtf8());
    if (!added) {
        m_note.say(tr("There are no servers on the clipboard."));
    } else if (*added == 0) {
        m_note.say(tr("Nothing new, all of them are saved already."));
    } else {
        m_note.say(tr("Added %1 from the clipboard.").arg(*added));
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
        m_note.say(tr("This server is incompatible. Only its owner can change that."));
        return;
    }
    if (m_isJoining && m_target.url == server->url) {
        if (m_sinceJoin.durationElapsed() >= stopDelay) {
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
    join(ServerInfo(m_target));
}

void ServerListPage::join(const ServerInfo &target)
{
    m_attempt.reset();
    m_room.reset();
    m_isJoining = true;
    m_target = target;
    m_joinProblem.clear();
    m_note.clear();
    m_sinceJoin.start();
    m_attempt = std::make_unique<QObject>();
    show();
    withProxySettings(m_settings, m_passwords, m_attempt.get(),
                      [this](const network::ProxySettings &proxy) { start(proxy); });
}

void ServerListPage::start(const network::ProxySettings &proxy)
{
    const ServerAddress address{
        .url = m_target.url, .proxy = proxy, .hardwareId = identity::hardwareIdFor(m_target.url)};
    m_room = std::make_shared<Room>([&connections = m_connections, address] { return connections.create(address); },
                                    m_target);
    connect(m_room.get(), &Room::ready, m_attempt.get(), [this] { onReady(); });
    connect(m_room.get(), &Room::ended, m_attempt.get(), [this](const QString &reason) { fail(reason); });
    m_room->open();
}

void ServerListPage::onReady()
{
    m_isJoining = false;
    m_saved.visited({.name = m_target.name, .url = m_target.url, .at = QDateTime::currentDateTime()});
    updateSaved();
    closeForm();
    m_edited.clear();
    m_isOpen = false;
    m_search.clear();
    show();
    m_attempt.reset();
    Q_EMIT joined(std::exchange(m_room, nullptr));
}

void ServerListPage::showLost(const ServerInfo &server, const QString &reason)
{
    m_target = server;
    m_joinProblem = reason;
    show();
}

void ServerListPage::fail(const QString &reason)
{
    m_isJoining = false;
    m_joinProblem = reason;
    show();
}

void ServerListPage::stop()
{
    m_attempt.reset();
    m_room.reset();
    m_isJoining = false;
    m_note.say(tr("Stopped connecting."));
}

ListState ServerListPage::state() const
{
    const QString target = m_target.url.toString();
    return {.search = m_search.search(),
            .marked = m_marked,
            .isOpen = m_isOpen,
            .showsOld = m_showsOld,
            .isLoading = m_isLoading && !m_rows.hasPublic(),
            .isFailed = !m_loadError.isEmpty() && !m_rows.hasPublic(),
            .edited = m_edited,
            .joining = m_isJoining ? target : QString(),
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
    if (!m_note.text().isEmpty()) {
        return m_note.text();
    }
    if (m_isJoining) {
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
}

void ServerListPage::addForms(ui::Model &model) const
{
    auto &texts = model.texts;
    model.fields.insert(u"address.text"_s, m_form.address);
    model.fields.insert(u"address.name"_s, m_form.name);
    texts.insert(u"address.secure"_s, flag(m_form.isSecure));
    texts.insert(u"address.wrong"_s, flag(m_form.isWrong));
    texts.insert(u"address.label"_s, m_isJoining ? tr("Joining…") : tr("Connect"));
    model.fields.insert(u"edit.text"_s, m_edit.address);
    model.fields.insert(u"edit.name"_s, m_edit.name);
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
        QList<ui::Model::Entry> words;
        const QList<Word> found = wordsOf(about);
        for (const Word &word : found) {
            words.append({{u"text"_s, word.text}, {u"link"_s, word.link}, {u"starts"_s, flag(word.startsLine)}});
        }
        model.lists.insert(u"words"_s, words);
    }
    texts.insert(u"list.count"_s, countText());
    texts.insert(u"list.busy"_s, flag(m_isLoading));
    texts.insert(u"list.error"_s, m_loadError);
    const qsizetype old = m_rows.counts(false).old;
    texts.insert(u"list.old"_s, old > 0 ? tr("Show incompatible (%1)").arg(old) : QString());
    texts.insert(u"list.showsold"_s, flag(m_showsOld));
    m_search.addTo(model);
    texts.insert(u"saved.any"_s, flag(!m_saved.saved().isEmpty()));
    const QList<ServerVisit> visits = m_saved.visits();
    const bool showsLast = !visits.isEmpty() && !m_isJoining && m_joinProblem.isEmpty();
    texts.insert(u"last.name"_s, showsLast ? visits.constFirst().name : QString());
    texts.insert(u"hint"_s, hint());
    texts.insert(u"hint.isnote"_s, flag(!m_note.text().isEmpty()));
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
