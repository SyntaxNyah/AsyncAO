// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtview.h"

#include "app/courtsides.h"
#include "courtroom/serverstate.h"
#include "stage/scaling.h"
#include "ui/flag.h"

#include <cstdlib>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

QString percent(int health)
{
    constexpr int fullPercent = 100;
    return QString::number(health * fullPercent / courtroom::highestHealth);
}

} // namespace

CourtView::CourtView(ui::Screen &screen, const Announcements &announcements, const stage::Stage &stage, QObject *page)
    : QObject(page), m_announcements(announcements), m_stage(stage)
{
    screen.embed(u"announcement-picture"_s, m_announcement);
    screen.embed(u"testimony-picture"_s, m_testimony);
    connect(&m_announcements, &Announcements::changed, this, &CourtView::showPictures);
    showPictures();
}

CourtView::~CourtView() = default;

void CourtView::showPictures()
{
    const auto showIn = [this](viewport::Viewport &viewport, const stage::SpritePointer &sprite, int plays) {
        QList<viewport::Layer> layers;
        if (sprite != nullptr) {
            layers.append({.picture = sprite->picture.playing(plays),
                           .start = viewport.now(),
                           .scaling = stage::scalingOf(m_announcements.scaling(), m_stage.usualScaling())});
        }
        viewport.setLayers(layers);
    };
    const auto &current = m_announcements.current();
    if (const int number = current ? current->number : 0; number != m_shownNumber) {
        m_shownNumber = number;
        showIn(m_announcement, current ? current->picture : nullptr, 1);
    }
    if (const auto testimony = m_announcements.testimony(); testimony != m_shownTestimony) {
        m_shownTestimony = testimony;
        showIn(m_testimony, testimony, 0);
    }
}

void CourtView::addTo(ui::Model &model, const CourtState &state) const
{
    model.texts.insert(u"testimony"_s, flag(state.recordsTestimony));
    for (const auto &[name, side] : courtSides) {
        const std::optional<int> &health = state.health.at(static_cast<std::size_t>(side));
        model.texts.insert(u"health.%1.known"_s.arg(name), flag(health.has_value()));
        const int left = health.value_or(courtroom::highestHealth);
        model.texts.insert(u"health.%1"_s.arg(name), percent(left));
        model.texts.insert(u"health.%1.empty"_s.arg(name), flag(left == 0));
        if (const auto &change = state.changes.at(static_cast<std::size_t>(side))) {
            const QString kind = change->before > left ? u"lost"_s : u"gained"_s;
            model.texts.insert(u"health.%1.%2"_s.arg(name, kind), percent(std::abs(change->before - left)));
            model.texts.insert(u"health.%1.change"_s.arg(name), QString::number(change->number));
        }
    }
    model.texts.insert(u"testimony.picture"_s, flag(m_announcements.testimony() != nullptr));
    if (const auto &shown = m_announcements.current()) {
        model.texts.insert(u"announced"_s, QString::number(shown->number));
        for (const auto &[name, animation] : namedAnnouncements) {
            model.texts.insert(u"announced.%1"_s.arg(name), flag(shown->animation == animation));
        }
        // One that only this server has.
        model.texts.insert(u"announced.other"_s, shown->name);
        // What the background brings, so that the theme does not need to.
        model.texts.insert(u"announced.picture"_s, flag(shown->picture != nullptr));
        model.texts.insert(u"announced.sound"_s, flag(shown->hasSound));
    }
}

} // namespace ao::app

#include "moc_courtview.cpp"
