// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/positionpart.h"

#include "ui/flag.h"

#include <algorithm>
#include <iterator>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

PositionPart::PositionPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page)
{
    connect(&m_list, &OpenState::changed, this, [this] {
        if (m_list.isOpen()) {
            m_courtroom.positions().find();
        }
        Q_EMIT changed();
    });
    // Without a name, the usual one of the character.
    m_handlers.onAction(u"position.pick"_s, {{u"position.list"_s, u"name"_s}}, [this](const QString &name) {
        m_list.close();
        m_courtroom.moveTo(name);
        Q_EMIT changed();
        goOnWriting();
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
        m_list.close();
        m_wantsNext = false;
    });
    connect(&courtroom.positions(), &Positions::changed, this, [this] {
        // The background's file can come meanwhile, and then it all starts again.
        if (m_list.isOpen() || m_wantsNext) {
            m_courtroom.positions().find();
        }
        moveOn();
        Q_EMIT changed();
    });
}

void PositionPart::moveOn()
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

void PositionPart::addTo(ui::Model &model) const
{
    const QString current = m_courtroom.position();
    const QString usual = m_courtroom.usualPosition();
    model.texts.insert({{u"position"_s, current},
                        {u"position.usual"_s, usual},
                        {u"position.changed"_s, flag(current != usual)},
                        {u"position.off"_s, flag(!m_courtroom.room().character())},
                        {u"position.searching"_s, flag(!m_courtroom.positions().isComplete())}});
    QList<ui::Model::Entry> list;
    if (m_list.isOpen()) {
        const QList<Position> positions = m_courtroom.positions().list();
        for (const Position &position : positions) {
            list.append({{u"name"_s, position.name},
                         {u"picture"_s, position.picture},
                         {u"on"_s, flag(position.name == current)}});
        }
    }
    m_list.addTo(model);
    model.lists.insert(u"position.list"_s, list);
    model.texts.insert(u"position.any"_s, flag(!list.isEmpty()));
}

} // namespace ao::app

#include "moc_positionpart.cpp"
