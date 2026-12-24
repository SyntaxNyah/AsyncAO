#include "app/panelplaces.h"

#include "app/handlers.h"
#include "ui/condition.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

QStringList PanelPlaces::inWindows() const
{
    return m_places.keys(Place::Window);
}

void PanelPlaces::put(const QString &panel, Place place)
{
    const Place before = of(panel);
    if (before != place) {
        if (before == Place::Closed) {
            m_opened.append(panel);
        }
        m_places.insert(panel, place);
        Q_EMIT changed();
    }
}

void PanelPlaces::close(const QString &panel)
{
    put(panel, m_opened.removeAll(panel) > 0 ? Place::Closed : Place::Tab);
}

void PanelPlaces::toggle(const QString &panel, Place place)
{
    if (of(panel) == place) {
        close(panel);
    } else {
        put(panel, place);
    }
}

QString PanelPlaces::open(const QStringList &tabs) const
{
    const auto isThere = [this](const QString &tab) { return of(tab) == Place::Tab; };
    if (isThere(m_chosen)) {
        return m_chosen;
    }
    const auto chosen = std::ranges::find(tabs, m_chosen);
    if (const auto after = std::find_if(chosen, tabs.end(), isThere); after != tabs.end()) {
        return *after;
    }
    const auto before = std::find_if(std::make_reverse_iterator(chosen), tabs.rend(), isThere);
    return before != tabs.rend() ? *before : QString();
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
        put(panel, Place::Over);
    } else if (of(panel) == Place::Tab) {
        choose(panel);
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
    for (const auto &[panel, place] : m_places.asKeyValueRange()) {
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
