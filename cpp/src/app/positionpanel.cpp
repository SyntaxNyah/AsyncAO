#include "app/positionpanel.h"

#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

PositionPanel::PositionPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"position.list"_s, [this](const QString &) {
        m_isListOpen = !m_isListOpen;
        if (m_isListOpen) {
            m_courtroom.positions().find();
        }
        Q_EMIT changed();
    });
    // Without a name, the usual one of the character.
    m_handlers.onAction(u"position.pick"_s, [this](const QString &name) {
        m_isListOpen = false;
        m_courtroom.moveTo(name);
        Q_EMIT changed();
        m_screen.focus(u"say"_s);
    });
    // There are other places then.
    connect(&courtroom.room(), &Room::backgroundChanged, this, [this] { m_isListOpen = false; });
    connect(&courtroom.positions(), &Positions::changed, this, [this] {
        // The background's file can come while the list is open.
        if (m_isListOpen) {
            m_courtroom.positions().find();
        }
        Q_EMIT changed();
    });
}

PositionPanel::~PositionPanel() = default;

void PositionPanel::addTo(ui::Model &model) const
{
    const QString current = m_courtroom.position();
    const QString usual = m_courtroom.usualPosition();
    model.texts.insert({{u"position"_s, current},
                        {u"position.usual"_s, usual},
                        {u"position.changed"_s, flag(current != usual)},
                        {u"position.off"_s, flag(!m_courtroom.room().character())},
                        {u"position.open"_s, flag(m_isListOpen)},
                        {u"position.searching"_s, flag(!m_courtroom.positions().isComplete())}});
    QList<ui::Model::Entry> &list = model.lists[u"position.list"_s];
    if (m_isListOpen) {
        const QList<Position> positions = m_courtroom.positions().list();
        for (const Position &position : positions) {
            list.append({{u"name"_s, position.name},
                         {u"picture"_s, position.picture},
                         {u"on"_s, flag(position.name == current)}});
        }
    }
    model.texts.insert(u"position.any"_s, flag(!list.isEmpty()));
}

} // namespace ao::app

#include "moc_positionpanel.cpp"
