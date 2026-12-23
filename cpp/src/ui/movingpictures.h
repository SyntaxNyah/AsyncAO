#pragma once

#include "images/animation.h"

#include <QElapsedTimer>
#include <QHash>
#include <QImage>
#include <QObject>
#include <QTimer>

class QQuickItem;

namespace ao::ui {

// The pictures of one screen as they look now. It wakes the screen for new frames only while a moving picture is
// seen: each frame that is drawn asks for the next one.
class MovingPictures : public QObject
{
    Q_OBJECT

public:
    MovingPictures(const QHash<QString, QImage> &pictures, const QHash<QString, images::Animation> &moving,
                   QQuickItem &screen);

    // Every picture by name. The object stays the same, and moving pictures change in it.
    [[nodiscard]] const QHash<QString, QImage> &current() const { return m_current; }
    // Before a frame is drawn.
    void follow();

private:
    void showFrames();
    [[nodiscard]] images::Time now() const;

    QHash<QString, QImage> m_current;
    const QHash<QString, images::Animation> &m_moving;
    QQuickItem &m_screen;
    QElapsedTimer m_clock;
    QTimer m_timer{this};
};

} // namespace ao::ui
