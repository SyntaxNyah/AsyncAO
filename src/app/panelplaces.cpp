// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/panelplaces.h"

#include "app/handlers.h"
#include "ui/flag.h"

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

void PanelPlaces::setPanels(const QList<ui::PanelInfo> &panels)
{
    if (m_panels != panels) {
        m_panels = panels;
        Q_EMIT changed();
    }
}

ui::PanelInfo PanelPlaces::infoOf(const QString &panel) const
{
    const auto found = std::ranges::find(m_panels, panel, &ui::PanelInfo::name);
    return found != m_panels.end() ? *found : ui::PanelInfo{.name = panel};
}

PanelPlaces::Place PanelPlaces::of(const QString &panel) const
{
    const auto moved = m_places.constFind(panel);
    return moved != m_places.constEnd() ? *moved : infoOf(panel).start;
}

QStringList PanelPlaces::inWindows() const
{
    QStringList panels = m_places.keys(Place::Window);
    for (const ui::PanelInfo &panel : m_panels) {
        if (panel.start == Place::Window && !m_places.contains(panel.name)) {
            panels.append(panel.name);
        }
    }
    return panels;
}

void PanelPlaces::put(const QString &panel, Place place)
{
    if (of(panel) != place) {
        m_places.insert(panel, place);
        Q_EMIT changed();
    }
}

void PanelPlaces::close(const QString &panel)
{
    put(panel, infoOf(panel).start == Place::Tab ? Place::Tab : Place::Closed);
}

void PanelPlaces::toggle(const QString &panel, Place place)
{
    if (of(panel) == place) {
        close(panel);
    } else {
        put(panel, place);
    }
}

QString PanelPlaces::open() const
{
    const auto isThere = [this](const ui::PanelInfo &panel) { return of(panel.name) == Place::Tab; };
    if (!m_chosen.isEmpty() && of(m_chosen) == Place::Tab) {
        return m_chosen;
    }
    // The chosen one, or the first while there is none.
    const auto found = std::ranges::find(m_panels, m_chosen, &ui::PanelInfo::name);
    const auto chosen = found != m_panels.end() ? found : m_panels.begin();
    if (const auto after = std::find_if(chosen, m_panels.end(), isThere); after != m_panels.end()) {
        return after->name;
    }
    const auto before = std::find_if(std::make_reverse_iterator(chosen), m_panels.rend(), isThere);
    return before != m_panels.rend() ? before->name : QString();
}

void PanelPlaces::choose(const QString &tab)
{
    if (m_chosen != tab) {
        m_chosen = tab;
        Q_EMIT changed();
    }
}

void PanelPlaces::show(const QString &panel)
{
    if (of(panel) == Place::Closed) {
        put(panel, infoOf(panel).opens);
    } else if (of(panel) == Place::Tab) {
        choose(panel);
    }
}

void PanelPlaces::showFor(const QString &action)
{
    const QList<ui::PanelInfo> panels = m_panels;
    for (const ui::PanelInfo &panel : panels) {
        if (panel.shownBy.contains(action)) {
            show(panel.name);
        }
    }
}

void PanelPlaces::drag(const QString &panel, bool isOverPlace)
{
    if (m_dragged != panel || m_isOverPlace != isOverPlace) {
        m_dragged = panel;
        m_isOverPlace = isOverPlace;
        Q_EMIT changed();
    }
}

void PanelPlaces::handleActions(Handlers &handlers)
{
    handlers.onAction(u"panel"_s, [this](const QString &panel) { choose(panel); });
    handlers.onAction(u"window"_s, [this](const QString &panel) { toggle(panel, Place::Window); });
    handlers.onAction(u"over"_s, [this](const QString &panel) { toggle(panel, Place::Over); });
}

void PanelPlaces::addTo(ui::Model &model) const
{
    QStringList panels = m_places.keys();
    for (const ui::PanelInfo &panel : m_panels) {
        panels.append(panel.name);
    }
    for (const QString &panel : std::as_const(panels)) {
        const Place place = of(panel);
        model.texts.insert(u"closed.%1"_s.arg(panel), ui::flag(place == Place::Closed));
        model.texts.insert(u"window.%1"_s.arg(panel), ui::flag(place == Place::Window));
        model.texts.insert(u"over.%1"_s.arg(panel), ui::flag(place == Place::Over));
    }
    if (!m_dragged.isEmpty()) {
        model.texts.insert(u"dragged"_s, m_dragged);
        model.texts.insert(u"dragged.%1"_s.arg(m_dragged), ui::flag(true));
        model.texts.insert(u"dropping.%1"_s.arg(m_dragged), ui::flag(m_isOverPlace));
    }
}

} // namespace ao::app

#include "moc_panelplaces.cpp"
