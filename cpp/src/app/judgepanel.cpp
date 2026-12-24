#include "app/judgepanel.h"

#include "stage/scaling.h"
#include "ui/condition.h"

#include <array>
#include <cstdlib>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// By their names in the theme.
constexpr std::array announcements{std::pair{"testimony"_L1, ao2::RTAnimation::witness_testimony},
                                   std::pair{"examination"_L1, ao2::RTAnimation::cross_examination},
                                   std::pair{"guilty"_L1, ao2::RTAnimation::guilty},
                                   std::pair{"notguilty"_L1, ao2::RTAnimation::not_guilty}};
constexpr std::array sides{std::pair{"defense"_L1, ao2::PenaltyBar::defense},
                           std::pair{"prosecution"_L1, ao2::PenaltyBar::prosecution}};

QString percent(int health)
{
    constexpr int all = 100;
    return QString::number(health * all / courtroom::highestHealth);
}

} // namespace

JudgePanel::JudgePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    for (const auto &[name, animation] : announcements) {
        m_handlers.onAction(u"judge.%1"_s.arg(name), [this, animation](const QString &) {
            m_courtroom.announce(animation);
            m_screen.focus(u"say"_s);
        });
    }
    for (const auto &[name, side] : sides) {
        m_handlers.onAction(u"judge.%1"_s.arg(name), [this, side](const QString &change) {
            m_courtroom.changeHealth(side, change.toInt());
            m_screen.focus(u"say"_s);
        });
    }
    m_screen.embed(u"announcement-picture"_s, m_announcement);
    m_screen.embed(u"testimony-picture"_s, m_testimony);
    connect(&m_courtroom.announcements(), &Announcements::changed, this, &JudgePanel::showPictures);
    showPictures();
}

JudgePanel::~JudgePanel() = default;

void JudgePanel::showPictures()
{
    const Announcements &shown = m_courtroom.announcements();
    const courtroom::PictureScaling usualScaling = m_courtroom.stage().usualScaling();
    const auto showIn
        = [&shown, usualScaling](viewport::Viewport &viewport, const stage::SpritePointer &sprite, int plays) {
              QList<viewport::Layer> layers;
              if (sprite != nullptr) {
                  layers.append({.picture = sprite->picture.playing(plays),
                                 .start = viewport.now(),
                                 .scaling = stage::scalingOf(shown.scaling(), usualScaling)});
              }
              viewport.setLayers(layers);
          };
    const auto &current = shown.current();
    if (const int number = current ? current->number : 0; number != m_shownNumber) {
        m_shownNumber = number;
        showIn(m_announcement, current ? current->picture : nullptr, 1);
    }
    if (const auto testimony = shown.testimony(); testimony != m_shownTestimony) {
        m_shownTestimony = testimony;
        showIn(m_testimony, testimony, 0);
    }
}

void JudgePanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    model.texts.insert(u"judge"_s, flag(m_courtroom.isJudge()));
    model.texts.insert(u"testimony"_s, flag(room.recordsTestimony()));
    for (const auto &[name, side] : sides) {
        const std::optional<int> health = room.health(side);
        model.texts.insert(u"health.%1.known"_s.arg(name), flag(health.has_value()));
        const int left = health.value_or(courtroom::highestHealth);
        model.texts.insert(u"health.%1"_s.arg(name), percent(left));
        model.texts.insert(u"health.%1.empty"_s.arg(name), flag(left == 0));
        if (const auto &change = m_courtroom.healthChange(side)) {
            const QString kind = change->before > left ? u"lost"_s : u"gained"_s;
            model.texts.insert(u"health.%1.%2"_s.arg(name, kind), percent(std::abs(change->before - left)));
            model.texts.insert(u"health.%1.change"_s.arg(name), QString::number(change->number));
        }
    }
    model.texts.insert(u"testimony.picture"_s, flag(m_courtroom.announcements().testimony() != nullptr));
    if (const auto &shown = m_courtroom.announcements().current()) {
        model.texts.insert(u"announced"_s, QString::number(shown->number));
        for (const auto &[name, animation] : announcements) {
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

#include "moc_judgepanel.cpp"
