// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QPoint>
#include <QQuickItem>

namespace ao::app {

// Lies over the field where the player draws the way their character moves. The theme draws the way itself.
class PathInput : public QQuickItem
{
    Q_OBJECT

public:
    explicit PathInput(QQuickItem *parent = nullptr);

Q_SIGNALS:
    // Points around the middle, as a look has them; empty when it was only a click.
    void drawn(const QList<QPoint> &path);

protected:
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;

private:
    void add(QPointF position);

    // Every point the mouse went through, more than a look can have.
    QList<QPoint> m_points;
};

} // namespace ao::app
