// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/theme.h"

#include <QRegularExpression>
#include <QString>

// The model with a value for everything that this markup binds, as if the program had asked for it. A text field can
// only be typed into when its text is one of the fields.
inline ao::ui::Model withFields(const QString &markup, ao::ui::Model model)
{
    static const QRegularExpression control(QStringLiteral("<(input|textarea|select)\\b([^>]*)"));
    static const QRegularExpression bind(QStringLiteral("\\bbind=\"([^\"]+)\""));
    static const QRegularExpression choice(QStringLiteral("type=\"(checkbox|range)\""));
    for (const auto &match : control.globalMatch(markup)) {
        const QString name = bind.match(match.captured(2)).captured(1);
        const bool isChoice = match.captured(1) == u"select" || choice.match(match.captured(2)).hasMatch();
        if (name.isEmpty() || model.has(name)) {
            if (!isChoice && model.texts.contains(name)) {
                model.fields.insert(name, model.texts.take(name));
            }
            continue;
        }
        (isChoice ? model.texts : model.fields).insert(name, QString());
    }
    return model;
}
