#include "app/areapanel.h"

#include "ui/condition.h"
#include "values/search.h"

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

AreaPanel::AreaPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"areas.go"_s, [this](const QString &id) { go(id); });
    m_handlers.onAction(u"areas.clear"_s, [this](const QString &) {
        m_search.clear();
        m_screen.focus(u"areas-search"_s);
        Q_EMIT changed();
    });
    m_handlers.onValue(u"areas.search"_s, [this](const QString &text) {
        m_search = text;
        Q_EMIT changed();
    });
    connect(&m_courtroom.room(), &Room::areasChanged, this, &AreaPanel::changed);
}

AreaPanel::~AreaPanel() = default;

void AreaPanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const values::Search search(m_search);
    QList<ui::Model::Entry> entries;
    for (qsizetype i = 0; i < room.areas().size(); ++i) {
        const courtroom::Area &area = room.areas().at(i);
        if (!search.finds(area.name)) {
            continue;
        }
        // Servers say "FREE" for an area without a case manager.
        const QString manager = area.caseManager == u"FREE" ? QString() : area.caseManager;
        entries.append({{u"id"_s, u"%1-%2"_s.arg(room.areaList()).arg(i)},
                        {u"name"_s, area.name},
                        {u"players"_s, area.playerCount ? QString::number(*area.playerCount) : QString()},
                        {u"status"_s, area.status},
                        {u"status.class"_s, className(area.status)},
                        {u"manager"_s, manager},
                        {u"lock"_s, area.lock},
                        {u"lock.class"_s, className(area.lock)}});
    }
    model.lists.insert(u"areas"_s, entries);
    model.texts.insert(u"areas.search"_s, m_search);
    model.texts.insert(u"areas.none"_s, flag(room.areas().isEmpty()));
    model.texts.insert(u"areas.unfound"_s, flag(!room.areas().isEmpty() && entries.isEmpty()));
}

void AreaPanel::go(const QString &id)
{
    const Room &room = m_courtroom.room();
    // A click can come from a page that still shows an older list.
    const QString start = u"%1-"_s.arg(room.areaList());
    if (!id.startsWith(start)) {
        return;
    }
    bool isNumber = false;
    const qsizetype index = QStringView(id).sliced(start.size()).toLongLong(&isNumber);
    if (isNumber && index >= 0 && index < room.areas().size()) {
        m_courtroom.goToArea(room.areas().at(index).name);
    }
}

} // namespace ao::app

#include "moc_areapanel.cpp"
