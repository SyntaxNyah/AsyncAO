#include "app/logspage.h"

#include "ui/condition.h"

#include <QClipboard>
#include <QGuiApplication>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// Each can take several lines on the screen, so all of them are laid out.
constexpr qsizetype linesOnPage = 300;

} // namespace

LogsPage::LogsPage(ui::Screen &screen, ChatLogs &logs) : QObject(&screen), m_screen(screen), m_logs(logs)
{
    m_handlers.onAction(u"logs.server"_s, [this](const QString &number) {
        const QString server = m_servers.value(number.toLongLong());
        m_server = server == m_server ? QString() : server;
        m_file.reset();
        read();
    });
    m_handlers.onAction(u"logs.visit"_s, [this](const QString &number) {
        const auto file = m_files.value(number.toLongLong());
        m_file = m_file == file || file.name.isEmpty() ? std::nullopt : std::optional(file);
        read();
    });
    handleSearch(m_handlers, m_screen,
                 {.value = u"logs.search"_s, .clear = u"logs.search.clear"_s, .id = u"logs-search"_s},
                 [this](const QString &text) {
                     const bool wasOpen = isOpen();
                     m_searchText = text;
                     if (isOpen() == wasOpen) {
                         listLines();
                         show();
                     } else {
                         read();
                     }
                 });
    m_handlers.onAction(u"logs.close"_s, [this](const QString &) {
        m_searchText.clear();
        m_file.reset();
        read();
    });
    m_handlers.onAction(u"logs.page.next"_s, [this](const QString &) {
        m_page = std::min(m_page + 1, pages() - 1);
        show();
    });
    m_handlers.onAction(u"logs.page.previous"_s, [this](const QString &) {
        m_page = std::max<qsizetype>(m_page - 1, 0);
        show();
    });
    m_handlers.onAction(u"logs.copy"_s, [this](const QString &number) {
        if (const qsizetype line = number.toLongLong(); line >= 0 && line < m_lines.size()) {
            QGuiApplication::clipboard()->setText(m_lines.at(line).text);
        }
    });
    m_handlers.onAction(u"logs.folder"_s, [this](const QString &) { Q_EMIT folderWanted(m_logs.folder()); });
    m_handlers.onAction(u"logs.demo.play"_s, [this](const QString &number) {
        if (const auto file = m_files.value(number.toLongLong()); file.hasDemo) {
            Q_EMIT demoWanted(m_logs.demoPath(file));
        }
    });
    m_handlers.onAction(u"logs.demo.open"_s, [this](const QString &) { m_demoDialog.open(m_screen.window()); });
    connect(&m_demoDialog, &PathDialog::chosen, this, &LogsPage::demoWanted);
    show();
    m_logs.files().then(this, [this](const QList<ChatLogFile> &files) {
        m_files = files;
        for (const ChatLogFile &file : files) {
            if (!m_servers.contains(file.server)) {
                m_servers.append(file.server);
            }
        }
        std::ranges::sort(m_servers,
                          [](const QString &a, const QString &b) { return a.compare(b, Qt::CaseInsensitive) < 0; });
        read();
    });
}

LogsPage::~LogsPage() = default;

QList<ChatLogFile> LogsPage::chosen() const
{
    if (m_file) {
        return {*m_file};
    }
    QList<ChatLogFile> files = m_files;
    if (!m_server.isEmpty()) {
        files.removeIf([this](const ChatLogFile &file) { return file.server != m_server; });
    }
    return files;
}

bool LogsPage::isOpen() const
{
    return m_file.has_value() || !m_searchText.isEmpty();
}

void LogsPage::read()
{
    if (!isOpen()) {
        ++m_request;
        m_isReading = false;
        m_lines.clear();
        listLines();
        show();
        return;
    }
    m_isReading = true;
    show();
    m_logs.read(chosen()).then(this, [this, request = ++m_request](const QList<SavedLine> &lines) {
        if (request == m_request) {
            m_isReading = false;
            m_lines = lines;
            listLines();
            show();
        }
    });
}

void LogsPage::listLines()
{
    m_page = 0;
    m_found.clear();
    const values::Search search(m_searchText);
    for (qsizetype i = 0; i < m_lines.size(); ++i) {
        if (search.finds(m_lines.at(i).text)) {
            m_found.append(i);
        }
    }
}

qsizetype LogsPage::pages() const
{
    return std::max<qsizetype>((m_found.size() + linesOnPage - 1) / linesOnPage, 1);
}

void LogsPage::show()
{
    ui::Model model;
    QList<ui::Model::Entry> servers;
    for (qsizetype i = 0; i < m_servers.size(); ++i) {
        const QString &name = m_servers.at(i);
        const auto isOfServer = [&name](const ChatLogFile &file) { return file.server == name; };
        // The newest come first.
        const auto last = std::ranges::find_if(m_files, isOfServer);
        servers.append({{u"id"_s, QString::number(i)},
                        {u"name"_s, name},
                        {u"last"_s, last != m_files.cend() ? last->when() : QString()},
                        {u"visits"_s, QString::number(std::ranges::count_if(m_files, isOfServer))},
                        {u"on"_s, flag(name == m_server)}});
    }
    model.lists.insert(u"logs.servers"_s, servers);
    QList<ui::Model::Entry> visits;
    for (qsizetype i = 0; i < m_files.size(); ++i) {
        const ChatLogFile &file = m_files.at(i);
        if (file.server == m_server) {
            visits.append({{u"id"_s, QString::number(i)},
                           {u"name"_s, file.when()},
                           {u"demo"_s, flag(file.hasDemo)},
                           {u"on"_s, flag(m_file == file)}});
        }
    }
    model.lists.insert(u"logs.visits"_s, visits);
    QList<ui::Model::Entry> lines;
    const qsizetype first = m_page * linesOnPage;
    const QList<qsizetype> places = m_found.sliced(first, std::min(m_found.size() - first, linesOnPage));
    for (const qsizetype place : places) {
        const SavedLine &line = m_lines.at(place);
        lines.append({{u"id"_s, QString::number(place)},
                      {u"text"_s, line.text},
                      {u"server"_s, line.server},
                      {u"ooc"_s, flag(line.text.startsWith(u"[OOC]"))}});
    }
    model.lists.insert(u"logs.lines"_s, lines);
    const QString title = m_file ? tr("%1, %2").arg(m_file->server, m_file->when())
        : m_server.isEmpty()     ? tr("All servers")
                                 : m_server;
    model.texts = {{u"logs.search"_s, m_searchText},
                   {u"logs.open"_s, flag(isOpen())},
                   {u"logs.title"_s, title},
                   {u"logs.demo.browsable"_s, flag(PathDialog::isAvailable())},
                   {u"logs.reading"_s, flag(m_isReading)},
                   {u"logs.count"_s, QString::number(m_found.size())},
                   {u"logs.page"_s, QString::number(m_page + 1)},
                   {u"logs.pages"_s, QString::number(pages())},
                   {u"logs.page.first"_s, flag(m_page == 0)},
                   {u"logs.page.last"_s, flag(m_page + 1 >= pages())},
                   {u"logs.none"_s, flag(!m_isReading && m_files.isEmpty())},
                   {u"logs.unfound"_s, flag(!m_isReading && isOpen() && m_found.isEmpty())},
                   // The oldest are missing.
                   {u"logs.cut"_s, flag(m_lines.size() >= ChatLogs::mostLines)}};
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_logspage.cpp"
