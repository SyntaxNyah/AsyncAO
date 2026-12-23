#pragma once

#include "ui/motion.h"

#include <QElapsedTimer>
#include <QHash>
#include <QImage>
#include <QList>
#include <QObject>
#include <QTimer>

#include <optional>

class QQuickItem;

namespace ao::ui {

// An animated picture: its frames, and when each one ends, counted from the start of a play.
struct MovingPicture
{
    QList<QImage> frames;
    QList<ScreenTime> ends;
    // How often it plays before it stays on its last frame; 0 is for ever.
    int plays = 0;

    [[nodiscard]] qsizetype frameAt(ScreenTime time) const;
    // Nothing once it has come to its end.
    [[nodiscard]] std::optional<ScreenTime> nextChangeAfter(ScreenTime time) const;
};

// The pictures of one screen as they look now. It wakes the screen for new frames only while a moving picture is
// seen: each frame that is drawn asks for the next one.
class MovingPictures : public QObject
{
    Q_OBJECT

public:
    MovingPictures(const QHash<QString, QImage> &pictures, const QHash<QString, MovingPicture> &moving,
                   QQuickItem &screen);

    // Every picture by name. The object stays the same, and moving pictures change in it.
    [[nodiscard]] const QHash<QString, QImage> &current() const { return m_current; }
    // Before a frame is drawn.
    void follow();

private:
    void showFrames();
    [[nodiscard]] ScreenTime now() const;

    QHash<QString, QImage> m_current;
    const QHash<QString, MovingPicture> &m_moving;
    QQuickItem &m_screen;
    QElapsedTimer m_clock;
    QTimer m_timer{this};
};

} // namespace ao::ui
