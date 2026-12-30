// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/request.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QString>
#include <QStringList>

#include <memory>

// What the player and the theme do on a screen, without the mouse and the keyboard.

// A click on something with this in its on-click.
inline ao::ui::Request written(const QString &action)
{
    const QString attribute = QStringLiteral("on-click");
    ao::ui::Element source;
    source.attributes.insert(attribute, action);
    ao::ui::Element element;
    element.source = &source;
    return ao::ui::Request::writtenFor(element, attribute).value_or(ao::ui::Request());
}

// The same inside a <repeat>, where the action's argument is this value of an entry.
inline ao::ui::Request clickedIn(const QString &list, const QString &key, const QString &action, const QString &value)
{
    const QString attribute = QStringLiteral("on-click");
    ao::ui::Element source;
    source.attributes.insert(attribute, action + QStringLiteral("({e.") + key + QStringLiteral("})"));
    ao::ui::Element element;
    element.source = &source;
    element.entry = std::make_shared<ao::ui::RepeatEntry>(ao::ui::RepeatEntry{
        .repeat = nullptr, .prefix = QStringLiteral("e."), .list = list, .values = {{key, value}}, .around = {}});
    return ao::ui::Request::writtenFor(element, attribute).value_or(ao::ui::Request());
}

inline ao::ui::Argument typed(const QString &text)
{
    return ao::ui::Argument::ofPlayer(text);
}

inline QString shownIn(const ao::ui::Model &model, const QString &name)
{
    return model.valueOf(name);
}

inline const QString &typedMarker()
{
    static const QString marker = QStringLiteral("qzxj");
    return marker;
}

// As if the player wrote the marker into every field that the page has.
inline QStringList typeEverywhere(ao::ui::Screen &screen)
{
    const ao::ui::Model model = screen.model();
    const QStringList names = model.fields.keys() + model.searches.keys();
    for (const QString &name : names) {
        Q_EMIT screen.valueEdited(name, typed(typedMarker()));
    }
    return names;
}

// Every value that a theme can put anywhere and that has the marker in it.
inline QStringList readableIn(const ao::ui::Model &model)
{
    QStringList found;
    const auto look = [&found](const QString &name, const QString &value) {
        if (value.contains(typedMarker(), Qt::CaseInsensitive)) {
            found.append(name);
        }
    };
    for (const auto &[name, value] : model.texts.asKeyValueRange()) {
        look(name, value);
    }
    for (auto list = model.lists.cbegin(); list != model.lists.cend(); ++list) {
        look(list.key(), list.key());
        for (const ao::ui::Model::Entry &entry : *list) {
            for (const auto &[key, value] : entry.asKeyValueRange()) {
                look(list.key() + u'.' + key, value);
            }
        }
    }
    return found;
}
