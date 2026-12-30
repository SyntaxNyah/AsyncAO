// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/areapart.h"

#include "app/entries.h"
#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// What the server says can be anything; only letters and digits are safe in the name of a class.
QString className(const QString &value)
{
    QString name = value.toLower();
    name.removeIf([](QChar letter) { return !letter.isLetterOrNumber(); });
    return name;
}

} // namespace

AreaPart::AreaPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    m_handlers.onAction(u"areas.go"_s, {{u"areas"_s}}, [this](const QString &id) { goToArea(id); });
    connect(&m_search, &SearchText::changed, this, &AreaPart::changed);
    connect(&m_courtroom.room(), &Room::areasChanged, this, &AreaPart::changed);
}

void AreaPart::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    QList<ui::Model::Entry> entries;
    for (qsizetype i = 0; i < room.areas().size(); ++i) {
        const courtroom::Area &area = room.areas().at(i);
        if (!m_search.finds(area.name)) {
            continue;
        }
        // Servers say "FREE" for an area without a case manager.
        const QString manager = area.caseManager == u"FREE" ? QString() : area.caseManager;
        entries.append({{u"id"_s, entryId(room.areaList(), i)},
                        {u"name"_s, area.name},
                        {u"players"_s, area.playerCount ? QString::number(*area.playerCount) : QString()},
                        {u"status"_s, area.status},
                        {u"status.class"_s, className(area.status)},
                        {u"manager"_s, manager},
                        {u"lock"_s, area.lock},
                        {u"lock.class"_s, className(area.lock)}});
    }
    model.lists.insert(u"areas"_s, entries);
    m_search.addTo(model);
    model.texts.insert(u"areas.none"_s, flag(room.areas().isEmpty()));
    model.texts.insert(u"areas.unfound"_s, flag(!room.areas().isEmpty() && entries.isEmpty()));
}

void AreaPart::goToArea(const QString &id)
{
    const Room &room = m_courtroom.room();
    const std::optional<int> index = entryIndex(id, room.areaList());
    if (index && *index >= 0 && *index < room.areas().size()) {
        m_courtroom.goToArea(room.areas().at(*index).name);
    }
}

} // namespace ao::app

#include "moc_areapart.cpp"
