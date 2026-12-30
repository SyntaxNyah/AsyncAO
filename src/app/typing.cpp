// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/typing.h"

namespace ao::app {

QString typedText(const QKeyEvent &event)
{
    const QString text = event.text();
    const bool isShortcut = (event.modifiers() & (Qt::ControlModifier | Qt::AltModifier | Qt::MetaModifier)) != 0;
    const bool writes = !text.trimmed().isEmpty() && text.front().isPrint();
    return writes && !isShortcut ? text : QString();
}

} // namespace ao::app
