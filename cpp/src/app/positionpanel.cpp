#include "app/positionpanel.h"

#include "ui/condition.h"

#include <algorithm>
#include <iterator>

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
    m_handlers.onAction(u"position.use"_s, [this](const QString &name) {
        if (m_courtroom.room().character()) {
            m_courtroom.moveTo(name.trimmed());
            Q_EMIT changed();
        }
    });
    m_handlers.onAction(u"position.next"_s, [this](const QString &) {
        if (m_courtroom.room().character()) {
            m_wantsNext = true;
            m_courtroom.positions().find();
            moveOn();
        }
    });
    // There are other places then.
    connect(&courtroom.room(), &Room::backgroundChanged, this, [this] {
        m_isListOpen = false;
        m_wantsNext = false;
    });
    connect(&courtroom.positions(), &Positions::changed, this, [this] {
        // The background's file can come meanwhile, and then it all starts again.
        if (m_isListOpen || m_wantsNext) {
            m_courtroom.positions().find();
        }
        moveOn();
        Q_EMIT changed();
    });
}

PositionPanel::~PositionPanel() = default;

void PositionPanel::moveOn()
{
    if (!m_wantsNext || !m_courtroom.positions().isComplete()) {
        return;
    }
    m_wantsNext = false;
    const QList<Position> positions = m_courtroom.positions().list();
    if (positions.isEmpty()) {
        return;
    }
    const auto current = std::ranges::find(positions, m_courtroom.position(), &Position::name);
    const bool isLast = current == positions.end() || std::next(current) == positions.end();
    m_courtroom.moveTo(isLast ? positions.constFirst().name : std::next(current)->name);
    Q_EMIT changed();
}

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
    QList<ui::Model::Entry> list;
    if (m_isListOpen) {
        const QList<Position> positions = m_courtroom.positions().list();
        for (const Position &position : positions) {
            list.append({{u"name"_s, position.name},
                         {u"picture"_s, position.picture},
                         {u"on"_s, flag(position.name == current)}});
        }
    }
    model.lists.insert(u"position.list"_s, list);
    model.texts.insert(u"position.any"_s, flag(!list.isEmpty()));
}

} // namespace ao::app

#include "moc_positionpanel.cpp"
