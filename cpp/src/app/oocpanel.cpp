#include "app/oocpanel.h"

#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;

OocPanel::OocPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"ooc-say"_s, [this](const QString &) {
        m_screen.focus(m_courtroom.sayOoc() ? u"ooc-text"_s : u"ooc-name"_s);
    });
    m_handlers.onValue(u"ooc.text"_s, [this](const QString &text) { m_courtroom.writeOoc(text); });
    m_handlers.onValue(u"ooc.name"_s, [this](const QString &name) { m_courtroom.setOocName(name); });
    connect(&m_courtroom, &Courtroom::oocChanged, this, &OocPanel::changed);
}

OocPanel::~OocPanel() = default;

void OocPanel::addTo(ui::Model &model) const
{
    model.texts.insert(u"ooc.name"_s, m_courtroom.oocName());
    model.texts.insert(u"ooc.text"_s, m_courtroom.oocText());
    QList<ui::Model::Entry> &lines = model.lists[u"ooc"_s];
    for (const OocLine &line : m_courtroom.oocLines()) {
        lines.append({{u"id"_s, QString::number(line.number)},
                      {u"name"_s, line.name},
                      {u"text"_s, line.text},
                      {u"server"_s, ui::flag(line.isFromServer)}});
    }
}

} // namespace ao::app

#include "moc_oocpanel.cpp"
