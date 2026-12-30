// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/hotkeypage.h"

#include "ui/flag.h"

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

constexpr QLatin1StringView nameStart{"hotkey."};

// "2.5" is the step 5 of the hotkey 2, both counted from 0.
std::pair<qsizetype, qsizetype> stepIn(const QString &name)
{
    return {name.section(u'.', 0, 0).toLongLong(), name.section(u'.', 1, 1).toLongLong()};
}

} // namespace

HotkeyPage::HotkeyPage(ui::Screen &screen, Hotkeys &hotkeys) : QObject(&screen), m_screen(screen), m_hotkeys(hotkeys)
{
    m_handlers.onAction(u"hotkey.add"_s, [this](const QString &) { m_hotkeys.add(); });
    m_handlers.onNumber(u"hotkey.change"_s, {{u"hotkeys"_s}}, [this](int hotkey) { m_hotkeys.change(hotkey); });
    m_handlers.onNumber(u"hotkey.remove"_s, {{u"hotkeys"_s}}, [this](int hotkey) { m_hotkeys.remove(hotkey); });
    m_handlers.onNumber(u"hotkey.first-place"_s, {{u"hotkeys"_s}},
                        [this](int hotkey) { m_hotkeys.setPlace(hotkey, std::nullopt); });
    m_handlers.onNumber(u"hotkey.step.add"_s, {{u"hotkeys"_s}}, [this](int hotkey) { m_hotkeys.addStep(hotkey); });
    m_handlers.onAction(u"hotkey.step.remove"_s, {{u"hotkey."_s, u"place"_s}}, [this](const QString &name) {
        const auto [hotkey, step] = stepIn(name);
        m_hotkeys.removeStep(hotkey, step);
    });
    m_handlers.onAction(u"hotkey.step.up"_s, {{u"hotkey."_s, u"place"_s}}, [this](const QString &name) {
        const auto [hotkey, step] = stepIn(name);
        m_hotkeys.moveStepUp(hotkey, step);
    });
    m_handlers.onValues(nameStart, {{u"hotkey.actions"_s}}, [this](const QString &name, const QString &value) {
        const auto [hotkey, step] = stepIn(name);
        if (name.endsWith(u".do")) {
            // Only what it can be, so that no theme makes up a message for a key.
            const QList<Hotkeys::Action> actions = Hotkeys::actions(m_screen.theme().info.panels);
            if (!value.isEmpty() && !std::ranges::contains(actions, value, &Hotkeys::Action::id)) {
                return;
            }
            m_hotkeys.setAction(hotkey, step, value);
        } else if (name.endsWith(u".text")) {
            m_hotkeys.setText(hotkey, step, value);
        } else if (name.endsWith(u".name")) {
            m_hotkeys.setName(hotkey, value);
        }
    });
    connect(&m_hotkeys, &Hotkeys::changed, this, &HotkeyPage::show);
    show();
}

HotkeyPage::~HotkeyPage()
{
    // The screen is already half gone, and nobody sees any more that a key is asked for.
    disconnect(&m_hotkeys, nullptr, this, nullptr);
    m_hotkeys.stopChanging();
}

void HotkeyPage::show()
{
    ui::Model model = m_screen.model();
    const auto isOurs = [](const auto &entry) { return entry.key().startsWith(nameStart); };
    model.texts.removeIf(isOurs);
    model.fields.removeIf(isOurs);
    model.lists.removeIf(isOurs);

    const QList<Hotkeys::Action> actions = Hotkeys::actions(m_screen.theme().info.panels);
    QList<ui::Model::Entry> choices;
    for (const Hotkeys::Action &action : actions) {
        choices.append(ui::Model::Entry{{u"id"_s, action.id}, {u"title"_s, action.title}});
    }
    model.lists.insert(u"hotkey.actions"_s, choices);

    QList<ui::Model::Entry> entries;
    const QList<Hotkeys::Hotkey> hotkeys = m_hotkeys.list();
    for (const Hotkeys::Hotkey &hotkey : hotkeys) {
        const bool isWaiting = m_hotkeys.changing() == entries.size();
        const QString id = QString::number(entries.size());
        entries.append(ui::Model::Entry{{u"id"_s, id},
                                        {u"key"_s, Hotkeys::textOf(hotkey.keys)},
                                        {u"placed"_s, flag(hotkey.place.has_value())},
                                        {u"waiting"_s, flag(isWaiting)},
                                        {u"refused"_s, flag(isWaiting && m_hotkeys.wasRefused())}});
        model.fields.insert(nameStart + id + u".name"_s, hotkey.name);
        QList<ui::Model::Entry> steps;
        for (const Hotkeys::Step &step : hotkey.steps) {
            const QString number = QString::number(steps.size());
            const auto action = std::ranges::find(actions, step.action, &Hotkeys::Action::id);
            const QString name = nameStart + id + u'.' + number;
            model.texts.insert(name + u".do"_s, step.action);
            model.fields.insert(name + u".text"_s, step.text);
            steps.append(ui::Model::Entry{{u"id"_s, number},
                                          {u"place"_s, id + u'.' + number},
                                          {u"number"_s, QString::number(steps.size() + 1)},
                                          {u"first"_s, flag(steps.isEmpty())},
                                          {u"hint"_s, action != actions.end() ? action->hint : QString()}});
        }
        model.lists.insert(nameStart + id, steps);
    }
    model.lists.insert(u"hotkeys"_s, entries);
    model.texts.insert(u"hotkeys.any"_s, flag(!entries.isEmpty()));
    m_screen.setModel(model);
}

} // namespace ao::app

#include "moc_hotkeypage.cpp"
