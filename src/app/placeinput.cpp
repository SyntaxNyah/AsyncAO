// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/placeinput.h"

#include <QKeyEvent>
#include <QMouseEvent>

namespace ao::app {

PlaceInput::PlaceInput(QQuickItem *parent) : QQuickItem(parent)
{
    setAcceptedMouseButtons(Qt::LeftButton);
}

void PlaceInput::mousePressEvent(QMouseEvent *event)
{
    // Otherwise the page around it would scroll or be dragged.
    setKeepMouseGrab(true);
    forceActiveFocus(Qt::MouseFocusReason);
    m_start = event->position();
    Q_EMIT dragStarted();
}

void PlaceInput::mouseMoveEvent(QMouseEvent *event)
{
    if (!size().isEmpty()) {
        const QPointF distance = event->position() - m_start;
        Q_EMIT dragged({distance.x() / width(), distance.y() / height()});
    }
}

void PlaceInput::keyPressEvent(QKeyEvent *event)
{
    switch (event->key()) {
    case Qt::Key_Left:
        Q_EMIT nudged({-1, 0});
        break;
    case Qt::Key_Right:
        Q_EMIT nudged({1, 0});
        break;
    case Qt::Key_Up:
        Q_EMIT nudged({0, -1});
        break;
    case Qt::Key_Down:
        Q_EMIT nudged({0, 1});
        break;
    default:
        event->ignore();
    }
}

} // namespace ao::app

#include "moc_placeinput.cpp"
