#pragma once

#include <QQuickWindow>
#include <QSignalSpy>
#include <QTest>

// QQuickWindow::grabWindow() needs a window that was drawn before. On macOS it crashes without, and a window can be
// active earlier than that.
inline bool waitForFrame(QQuickWindow &window)
{
    const QSignalSpy frames(&window, &QQuickWindow::frameSwapped);
    window.update();
    return QTest::qWaitFor([&frames] { return !frames.isEmpty(); });
}
