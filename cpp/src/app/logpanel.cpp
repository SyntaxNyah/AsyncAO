#include "app/logpanel.h"

#include "app/chattext.h"
#include "app/links.h"
#include "config/settings.h"
#include "ui/condition.h"
#include "values/search.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// Each part of the text has a look of its own, and a web address can go through several of them.
QList<ui::Model::Entry> partsOf(const LogLine &line)
{
    QList<ui::Model::Entry> parts;
    const QList<TextPiece> pieces = findLinks(line.text);
    auto piece = pieces.cbegin();
    qsizetype pieceEnd = piece != pieces.cend() ? piece->text.size() : 0;
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : line.styles) {
        const qsizetype partEnd = start + part.length;
        while (start < partEnd && piece != pieces.cend()) {
            const qsizetype end = std::min(partEnd, pieceEnd);
            parts.append(ui::Model::Entry{{u"text"_s, line.text.sliced(start, end - start)},
                                          {u"link"_s, piece->page.toString(QUrl::FullyEncoded)},
                                          {u"color"_s, colorInTheme(part.style.color)},
                                          {u"bold"_s, flag(part.style.isBold)},
                                          {u"italic"_s, flag(part.style.isItalic)}});
            start = end;
            if (start == pieceEnd && ++piece != pieces.cend()) {
                pieceEnd += piece->text.size();
            }
        }
    }
    return parts;
}

ui::Model::Entry entryOf(const LogLine &line, const QString &timeFormat)
{
    return {{u"id"_s, QString::number(line.number)},
            {u"name"_s, line.name},
            {u"text"_s, line.text},
            {u"time"_s, timeFormat.isEmpty() ? QString() : line.time.toString(timeFormat)},
            {u"message"_s, flag(line.kind == LogLine::Kind::Message)},
            {u"shout"_s, flag(line.kind == LogLine::Kind::Shout)},
            {u"evidence"_s, flag(line.kind == LogLine::Kind::Evidence)},
            {u"song"_s, flag(line.kind == LogLine::Kind::Song)},
            {u"silence"_s, flag(line.kind == LogLine::Kind::Silence)},
            {u"own"_s, flag(line.isOwn)},
            {u"called"_s, flag(line.hasCallword)},
            {u"waiting"_s, flag(line.isWaiting)}};
}

} // namespace

LogPanel::LogPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleSearch(m_handlers, m_screen,
                 {.value = u"log.search"_s, .clear = u"log.search.clear"_s, .id = u"log-search"_s},
                 [this](const QString &text) {
                     m_search = text;
                     relist();
                 });
    m_handlers.onValue(u"log.filter"_s, [this](const QString &name) {
        m_filter = name;
        relist();
    });
    connect(&m_courtroom, &Courtroom::logChanged, this, &LogPanel::relist);
    connect(&m_courtroom.settings(), &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key.startsWith(u"log/")) {
            relist();
        }
    });
    list();
}

LogPanel::~LogPanel() = default;

void LogPanel::relist()
{
    list();
    Q_EMIT changed();
}

bool LogPanel::isWanted(const LogLine &line) const
{
    if (const values::Search search(m_search); !search.isEmpty() && !search.finds(line.name + u' ' + line.text)) {
        return false;
    }
    if (m_filter.isEmpty()) {
        return true;
    }
    if (m_filter == u"messages") {
        return line.kind == LogLine::Kind::Message || line.kind == LogLine::Kind::Shout;
    }
    if (m_filter == u"songs") {
        return line.kind == LogLine::Kind::Song || line.kind == LogLine::Kind::Silence;
    }
    if (m_filter == u"evidence") {
        return line.kind == LogLine::Kind::Evidence;
    }
    if (m_filter == u"called") {
        return line.hasCallword;
    }
    if (m_filter == u"own") {
        return line.isOwn;
    }
    const QString color = u"var(--chat-%1, inherit)"_s.arg(m_filter);
    return std::ranges::any_of(line.styles, [&color](const courtroom::StyledPart &part) {
        return part.length > 0 && colorInTheme(part.style.color) == color;
    });
}

void LogPanel::list()
{
    m_lists = {};
    const config::Settings &settings = m_courtroom.settings();
    const QString timeFormat = settings.logTimes() ? settings.logTimeFormat() : QString();
    const QList<LogLine> lines = m_courtroom.log();
    QList<ui::Model::Entry> entries;
    for (const LogLine &line : lines) {
        if (!isWanted(line)) {
            continue;
        }
        entries.append(entryOf(line, timeFormat));
        if (line.kind == LogLine::Kind::Message) {
            m_lists.lists.insert(u"log.%1"_s.arg(line.number), partsOf(line));
        }
    }
    const bool isNewestFirst = settings.logNewestFirst();
    if (isNewestFirst) {
        std::ranges::reverse(entries);
    }
    m_lists.texts = {{u"log.search"_s, m_search},
                     {u"log.filter"_s, m_filter},
                     {u"log.reversed"_s, flag(isNewestFirst)},
                     {u"log.unfound"_s, flag(entries.isEmpty() && !lines.isEmpty())}};
    m_lists.lists.insert(u"log"_s, entries);
}

void LogPanel::addTo(ui::Model &model) const
{
    model.texts.insert(m_lists.texts);
    model.lists.insert(m_lists.lists);
}

} // namespace ao::app

#include "moc_logpanel.cpp"
