// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QPoint>
#include <QPointF>
#include <QQuickItem>

namespace ao::app {

// Lies over a picture of the stage where the player pulls their character to another place, or moves it with the arrow
// keys.
class PlaceInput : public QQuickItem
{
    Q_OBJECT

public:
    explicit PlaceInput(QQuickItem *parent = nullptr);

Q_SIGNALS:
    void dragStarted();
    // How far from where it was taken, as shares of the stage.
    void dragged(QPointF distance);
    // One step to a side: right and down are positive.
    void nudged(QPoint step);

protected:
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    QPointF m_start;
};

} // namespace ao::app
