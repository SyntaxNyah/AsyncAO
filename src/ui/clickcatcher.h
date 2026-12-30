// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QQuickItem>

namespace ao::ui {

// Takes the clicks and the scrolling meant for what is below it, such as the page while a list is open.
class ClickCatcher : public QQuickItem
{
    Q_OBJECT

public:
    explicit ClickCatcher(QQuickItem *parent);

Q_SIGNALS:
    void clicked();

protected:
    void mousePressEvent(QMouseEvent *event) override;
    void wheelEvent(QWheelEvent *event) override;
};

} // namespace ao::ui
