// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "timing/timesource.h"

#include <QHash>
#include <QImage>
#include <QObject>

class QQuickItem;

namespace ao::ui {

// The pictures of one screen as they look now. It wakes the screen for new frames only while a moving picture is
// seen: each frame that is drawn asks for the next one.
class MovingPictures : public QObject
{
    Q_OBJECT

public:
    MovingPictures(const QHash<QString, QImage> &pictures, const QHash<QString, images::Animation> &moving,
                   QQuickItem &screen, timing::TimeSource &time);

    // Every picture by name. The object stays the same, and moving pictures change in it.
    [[nodiscard]] const QHash<QString, QImage> &current() const { return m_current; }
    // To be called before each frame is drawn.
    void updateFrames();

private:
    void showFrames();
    [[nodiscard]] images::Time now() const;

    QHash<QString, QImage> m_current;
    const QHash<QString, images::Animation> &m_moving;
    QQuickItem &m_screen;
    timing::TimeSource &m_time;
    timing::Clock::time_point m_start;
    timing::Alarm m_nextFrame{m_time, this};
};

} // namespace ao::ui
