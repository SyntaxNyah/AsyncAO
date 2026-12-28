// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/pathinput.h"

#include "look/look.h"

#include <QMouseEvent>

#include <algorithm>

namespace ao::app {

namespace {

// So that a mouse that never rests does not fill the memory.
constexpr qsizetype mostDrawn = 2048;

// As many as a look can have, evenly along the way, with the first and the last.
QList<QPoint> thinned(const QList<QPoint> &points)
{
    if (points.size() <= look::mostPathPoints) {
        return points;
    }
    QList<QPoint> path;
    for (qsizetype i = 0; i < look::mostPathPoints; ++i) {
        path.append(points.at(i * (points.size() - 1) / (look::mostPathPoints - 1)));
    }
    return path;
}

} // namespace

PathInput::PathInput(QQuickItem *parent) : QQuickItem(parent)
{
    setAcceptedMouseButtons(Qt::LeftButton);
}

void PathInput::mousePressEvent(QMouseEvent *event)
{
    // Otherwise the page around it would scroll or be dragged.
    setKeepMouseGrab(true);
    m_points.clear();
    add(event->position());
    Q_EMIT drawn({});
}

void PathInput::mouseMoveEvent(QMouseEvent *event)
{
    add(event->position());
}

void PathInput::add(QPointF position)
{
    if (size().isEmpty() || m_points.size() >= mostDrawn) {
        return;
    }
    const auto onGrid = [](double share) {
        return std::clamp(qRound((share - (1.0 / 2)) * look::pathGrid), -look::pathGrid / 2, (look::pathGrid / 2) - 1);
    };
    const QPoint point(onGrid(position.x() / width()), onGrid(position.y() / height()));
    if (m_points.isEmpty() || m_points.constLast() != point) {
        m_points.append(point);
        if (m_points.size() > 1) {
            Q_EMIT drawn(thinned(m_points));
        }
    }
}

} // namespace ao::app

#include "moc_pathinput.cpp"
