#include "app/effectpanel.h"

#include "ui/condition.h"

#include <array>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// By their names in the theme.
constexpr std::array switches{std::pair{"flash"_L1, &SceneExtras::flashes}, std::pair{"shake"_L1, &SceneExtras::shakes},
                              std::pair{"slide"_L1, &SceneExtras::slides}};

} // namespace

EffectPanel::EffectPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    for (const auto &[name, part] : switches) {
        m_handlers.onValue(u"effects.%1"_s.arg(name), [this, part](const QString &isOn) {
            SceneExtras extras = m_courtroom.sceneExtras();
            extras.*part = ui::isTrue(isOn);
            m_courtroom.setSceneExtras(extras);
        });
    }
    m_handlers.onAction(u"effects.list"_s, [this](const QString &) {
        m_isOpen = !m_isOpen;
        Q_EMIT changed();
    });
    // The entries count from 1. The same one again takes it back.
    m_handlers.onAction(u"effects.pick"_s, [this](const QString &number) {
        const QString effect = m_courtroom.effects().value(number.toInt() - 1);
        SceneExtras extras = m_courtroom.sceneExtras();
        extras.effect = extras.effect == effect ? QString() : effect;
        m_isOpen = false;
        m_courtroom.setSceneExtras(extras);
        Q_EMIT changed();
        m_screen.focus(u"say"_s);
    });
}

EffectPanel::~EffectPanel() = default;

void EffectPanel::addTo(ui::Model &model) const
{
    const SceneExtras &extras = m_courtroom.sceneExtras();
    const courtroom::ServerFeatures &features = m_courtroom.room().features();
    for (const auto &[name, part] : switches) {
        model.texts.insert(u"effects.%1"_s.arg(name), flag(extras.*part));
    }
    model.texts.insert(u"effects.can.shake"_s, flag(features.has(courtroom::feature::loopingSounds)));
    model.texts.insert(u"effects.can.slide"_s, flag(features.has(courtroom::feature::customBlips)));
    model.texts.insert(u"effects.off"_s, flag(!m_courtroom.room().character()));
    model.texts.insert(u"effects.open"_s, flag(m_isOpen));
    model.texts.insert(u"effects.chosen"_s, extras.effect);
    model.texts.insert(u"effects.any"_s, flag(extras != SceneExtras()));
    QList<ui::Model::Entry> list;
    const QStringList effects = m_courtroom.effects();
    for (const QString &effect : effects) {
        list.append({{u"id"_s, QString::number(list.size() + 1)},
                     {u"name"_s, effect},
                     {u"on"_s, flag(effect == extras.effect)}});
    }
    model.lists.insert(u"effects.list"_s, list);
}

} // namespace ao::app

#include "moc_effectpanel.cpp"
