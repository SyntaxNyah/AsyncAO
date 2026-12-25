#include "app/shoutpanel.h"

#include "ui/condition.h"

#include <algorithm>
#include <array>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// The shouts that have a button, by their names in the theme.
constexpr std::array buttons{
    std::pair{"holdit"_L1, ao2::ShoutModifier::hold_it}, std::pair{"objection"_L1, ao2::ShoutModifier::objection},
    std::pair{"takethat"_L1, ao2::ShoutModifier::take_that}, std::pair{"custom"_L1, ao2::ShoutModifier::custom}};

ao2::ShoutModifier shoutNamed(const QString &name)
{
    const auto *button = std::ranges::find(buttons, name, [](const auto &entry) { return QString(entry.first); });
    return button != buttons.end() ? button->second : ao2::ShoutModifier::none;
}

} // namespace

ShoutPanel::ShoutPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"shouts.choose"_s, [this](const QString &name) {
        if (const ao2::ShoutModifier shout = shoutNamed(name); shout != ao2::ShoutModifier::none) {
            m_isListOpen = false;
            m_courtroom.chooseShout(shout);
            Q_EMIT changed();
            m_screen.focus(u"say"_s);
        }
    });
    // The same one again stays, and any other name takes it away.
    m_handlers.onAction(u"shouts.use"_s, [this](const QString &name) {
        const ao2::ShoutModifier now = m_courtroom.shout();
        const ao2::ShoutModifier wanted = shoutNamed(name);
        if (now != wanted) {
            m_courtroom.chooseShout(wanted == ao2::ShoutModifier::none ? now : wanted);
        }
    });
    m_handlers.onAction(u"shouts.list"_s, [this](const QString &) {
        m_isListOpen = !m_isListOpen;
        Q_EMIT changed();
    });
    // The entries count from 1.
    m_handlers.onAction(u"shouts.pick"_s, [this](const QString &number) {
        m_isListOpen = false;
        m_courtroom.chooseCustomShout(number.toInt() - 1);
        Q_EMIT changed();
        m_screen.focus(u"say"_s);
    });
}

ShoutPanel::~ShoutPanel() = default;

void ShoutPanel::addTo(ui::Model &model) const
{
    for (const auto &[name, shout] : buttons) {
        model.texts.insert(u"shouts.%1"_s.arg(name), flag(m_courtroom.shout() == shout));
    }
    const QList<courtroom::CustomShout> shouts = m_courtroom.customShouts();
    const qsizetype chosen = m_courtroom.customShout();
    model.texts.insert(u"shouts.off"_s, flag(!m_courtroom.room().character()));
    model.texts.insert(u"shouts.any"_s, flag(!shouts.isEmpty()));
    model.texts.insert(u"shouts.several"_s, flag(shouts.size() > 1));
    model.texts.insert(u"shouts.name"_s, shouts.value(chosen).name);
    model.texts.insert(u"shouts.open"_s, flag(m_isListOpen && shouts.size() > 1));
    QList<ui::Model::Entry> list;
    qsizetype number = 0;
    for (const courtroom::CustomShout &shout : shouts) {
        const bool isOn = m_courtroom.shout() == ao2::ShoutModifier::custom && number == chosen;
        list.append({{u"id"_s, QString::number(++number)}, {u"name"_s, shout.name}, {u"on"_s, flag(isOn)}});
    }
    model.lists.insert(u"shouts.list"_s, list);
}

} // namespace ao::app

#include "moc_shoutpanel.cpp"
