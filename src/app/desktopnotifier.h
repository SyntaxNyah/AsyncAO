// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QThreadPool>

namespace ao::app {

// Shows notifications the way the system does. Only on Windows so far; elsewhere nothing shows.
class DesktopNotifier
{
public:
    // The id is what Windows knows the program by, and the name is what it shows.
    DesktopNotifier(QString id, QString name);
    Q_DISABLE_COPY_MOVE(DesktopNotifier)
    ~DesktopNotifier();

    void show(const QString &title, const QString &text);

private:
    QString m_id;
    QString m_name;
    // Starting that part of Windows takes a while.
    QThreadPool m_thread;
};

} // namespace ao::app
