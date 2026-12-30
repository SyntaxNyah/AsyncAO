// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QObject>
#include <QThreadPool>
#include <QTimer>

#include <functional>

namespace ao::values {

// Saves something that can change many times in a row, such as while a slider moves, only once and on another thread.
// Declare it below everything that it saves, because it saves for the last time when it is destroyed.
class DelayedSaver : public QObject
{
    Q_OBJECT

public:
    // Runs on another thread, so it has a copy of all it writes.
    using Write = std::function<void()>;

    // The function is asked for the write when it is time for it. One that is empty saves nothing.
    explicit DelayedSaver(std::function<Write()> prepare, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(DelayedSaver)
    // Waits until everything is saved.
    ~DelayedSaver() override;

    void schedule() { m_timer.start(); }
    // Where it writes, for whoever reads the same file.
    [[nodiscard]] QThreadPool &thread() { return m_thread; }

private:
    void save();

    std::function<Write()> m_prepare;
    QTimer m_timer{this};
    // Only one thread, so that the last save is the last to be written.
    QThreadPool m_thread;
};

} // namespace ao::values
