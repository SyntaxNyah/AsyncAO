// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/hotkeybuttons.h"

#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

const ui::AllowedList buttons{u"hotkeys.buttons"_s};

} // namespace

HotkeyButtons::HotkeyButtons(ui::Screen &screen, Hotkeys &hotkeys, QObject *page)
    : QObject(page), m_hotkeys(hotkeys), m_handlers(screen, this)
{
    m_handlers.onNumber(u"hotkey.run"_s, {buttons}, [this, &screen](int hotkey) {
        screen.focus(u"say"_s);
        m_hotkeys.run(hotkey);
    });
    connect(&screen, &ui::Screen::moved, this, [this](const ui::Argument &name, QPointF percent) {
        if (const auto hotkey = name.entryOf({buttons})) {
            m_hotkeys.setPlace(hotkey->toInt(), percent);
        }
    });
    connect(&m_hotkeys, &Hotkeys::changed, this, &HotkeyButtons::changed);
}

void HotkeyButtons::addTo(ui::Model &model) const
{
    QList<ui::Model::Entry> list;
    const QList<Hotkeys::Hotkey> hotkeys = m_hotkeys.list();
    qsizetype number = 0;
    for (const Hotkeys::Hotkey &hotkey : hotkeys) {
        const QString id = QString::number(number++);
        if (const QString name = hotkey.name.trimmed(); !name.isEmpty()) {
            const QPointF place = hotkey.place.value_or(QPointF());
            list.append({{u"id"_s, id},
                         {u"name"_s, name},
                         {u"key"_s, Hotkeys::textOf(hotkey.keys)},
                         {u"left"_s, QString::number(place.x())},
                         {u"top"_s, QString::number(place.y())},
                         {u"placed"_s, flag(hotkey.place.has_value())}});
        }
    }
    model.texts.insert(u"hotkeys.buttons.any"_s, flag(!list.isEmpty()));
    model.lists.insert(u"hotkeys.buttons"_s, list);
}

} // namespace ao::app

#include "moc_hotkeybuttons.cpp"
