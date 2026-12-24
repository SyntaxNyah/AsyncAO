#include "app/oocpanel.h"

#include "app/links.h"
#include "ui/condition.h"

#include <QDesktopServices>

namespace ao::app {

using namespace Qt::StringLiterals;

OocPanel::OocPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"ooc-say"_s, [this](const QString &text) {
        if (!text.isEmpty() && m_courtroom.sayOoc(text)) {
            return;
        }
        m_screen.focus(m_courtroom.sayOoc() ? u"ooc-text"_s : u"ooc-name"_s);
    });
    m_handlers.onValue(u"ooc.text"_s, [this](const QString &text) { m_courtroom.writeOoc(text); });
    m_handlers.onValue(u"ooc.name"_s, [this](const QString &name) { m_courtroom.setOocName(name); });
    m_handlers.onAction(u"link.open"_s, [](const QString &address) {
        if (const QUrl page(address); isWebPage(page)) {
            QDesktopServices::openUrl(page);
        }
    });
    connect(&m_courtroom, &Courtroom::oocChanged, this, [this] {
        list();
        Q_EMIT changed();
    });
    list();
}

OocPanel::~OocPanel() = default;

void OocPanel::list()
{
    m_lists.clear();
    QList<ui::Model::Entry> lines;
    for (const OocLine &line : m_courtroom.oocLines()) {
        const QString id = QString::number(line.number);
        lines.append({{u"id"_s, id}, {u"name"_s, line.name}, {u"server"_s, ui::flag(line.isFromServer)}});
        QList<ui::Model::Entry> &pieces = m_lists[u"ooc.%1"_s.arg(id)];
        for (const TextPiece &piece : findLinks(line.text)) {
            pieces.append({{u"text"_s, piece.text}, {u"link"_s, piece.page.toString(QUrl::FullyEncoded)}});
        }
    }
    m_lists.insert(u"ooc"_s, lines);
}

void OocPanel::addTo(ui::Model &model) const
{
    model.texts.insert(u"ooc.name"_s, m_courtroom.oocName());
    model.texts.insert(u"ooc.text"_s, m_courtroom.oocText());
    model.lists.insert(m_lists);
}

} // namespace ao::app

#include "moc_oocpanel.cpp"
