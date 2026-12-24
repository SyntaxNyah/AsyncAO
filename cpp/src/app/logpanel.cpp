#include "app/logpanel.h"

#include "app/chattext.h"
#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// Each part of the text has a look of its own.
QList<ui::Model::Entry> partsOf(const LogLine &line)
{
    QList<ui::Model::Entry> parts;
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : line.styles) {
        parts.append({{u"text"_s, line.text.sliced(start, part.length)},
                      {u"color"_s, colorInTheme(part.style.color)},
                      {u"bold"_s, flag(part.style.isBold)},
                      {u"italic"_s, flag(part.style.isItalic)}});
        start += part.length;
    }
    return parts;
}

ui::Model::Entry entryOf(const LogLine &line)
{
    return {{u"id"_s, QString::number(line.number)},
            {u"name"_s, line.name},
            {u"text"_s, line.text},
            {u"message"_s, flag(line.kind == LogLine::Kind::Message)},
            {u"shout"_s, flag(line.kind == LogLine::Kind::Shout)},
            {u"evidence"_s, flag(line.kind == LogLine::Kind::Evidence)},
            {u"song"_s, flag(line.kind == LogLine::Kind::Song)},
            {u"silence"_s, flag(line.kind == LogLine::Kind::Silence)},
            {u"own"_s, flag(line.isOwn)},
            {u"waiting"_s, flag(line.isWaiting)}};
}

} // namespace

LogPanel::LogPanel(Courtroom &courtroom, QObject *page) : QObject(page), m_courtroom(courtroom)
{
    connect(&m_courtroom, &Courtroom::logChanged, this, [this] {
        list();
        Q_EMIT changed();
    });
    list();
}

LogPanel::~LogPanel() = default;

void LogPanel::list()
{
    m_lists = {};
    const QList<LogLine> lines = m_courtroom.log();
    QList<ui::Model::Entry> entries;
    for (const LogLine &line : lines) {
        entries.append(entryOf(line));
        if (line.kind == LogLine::Kind::Message) {
            m_lists.lists.insert(u"log.%1"_s.arg(line.number), partsOf(line));
        }
    }
    m_lists.lists.insert(u"log"_s, entries);
}

void LogPanel::addTo(ui::Model &model) const
{
    model.lists.insert(m_lists.lists);
}

} // namespace ao::app

#include "moc_logpanel.cpp"
