// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/clickcatcher.h"

namespace ao::ui {

ClickCatcher::ClickCatcher(QQuickItem *parent) : QQuickItem(parent)
{
    setAcceptedMouseButtons(Qt::AllButtons);
}

void ClickCatcher::mousePressEvent(QMouseEvent * /*event*/)
{
    Q_EMIT clicked();
}

void ClickCatcher::wheelEvent(QWheelEvent * /*event*/)
{
    Q_EMIT clicked();
}

} // namespace ao::ui

#include "moc_clickcatcher.cpp"
