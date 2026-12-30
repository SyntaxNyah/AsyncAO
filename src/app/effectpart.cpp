// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/effectpart.h"

#include "ui/flag.h"

#include <algorithm>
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

EffectPart::EffectPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    for (const auto &[name, part] : switches) {
        m_handlers.onValue(u"effects.%1"_s.arg(name), [this, part](const QString &isOn) {
            SceneExtras extras = m_courtroom.sceneExtras();
            extras.*part = ui::isTrue(isOn);
            m_courtroom.setSceneExtras(extras);
        });
    }
    connect(&m_list, &OpenState::changed, this, &EffectPart::changed);
    // The entries count from 1. The same one again takes it back.
    m_handlers.onNumber(u"effects.pick"_s, {{u"effects.list"_s}}, [this](int number) {
        const QString effect = m_courtroom.effects().value(number - 1);
        SceneExtras extras = m_courtroom.sceneExtras();
        extras.effect = extras.effect == effect ? QString() : effect;
        m_list.close();
        m_courtroom.setSceneExtras(extras);
        Q_EMIT changed();
        goOnWriting();
    });
    // The first one is none.
    onStep(u"effects"_s, [this](int step) {
        if (!m_courtroom.room().character()) {
            return;
        }
        const QStringList effects = QStringList{QString()} + m_courtroom.effects();
        SceneExtras extras = m_courtroom.sceneExtras();
        const qsizetype place = std::max<qsizetype>(effects.indexOf(extras.effect), 0);
        extras.effect = effects.at(stepFrom(place, step, effects.size()));
        m_courtroom.setSceneExtras(extras);
        Q_EMIT changed();
    });
}

void EffectPart::addTo(ui::Model &model) const
{
    const SceneExtras &extras = m_courtroom.sceneExtras();
    const courtroom::ServerFeatures &features = m_courtroom.room().features();
    for (const auto &[name, part] : switches) {
        model.texts.insert(u"effects.%1"_s.arg(name), flag(extras.*part));
    }
    model.texts.insert(u"effects.can.shake"_s, flag(features.has(courtroom::feature::loopingSounds)));
    model.texts.insert(u"effects.can.slide"_s, flag(features.has(courtroom::feature::customBlips)));
    model.texts.insert(u"effects.off"_s, flag(!m_courtroom.room().character()));
    m_list.addTo(model);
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

#include "moc_effectpart.cpp"
