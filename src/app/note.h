// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QObject>
#include <QString>
#include <QTimer>

namespace ao::app {

// A message for the player that goes away by itself.
class Note : public QObject
{
    Q_OBJECT

public:
    explicit Note(QObject *parent);

    void say(const QString &text);
    void clear();
    [[nodiscard]] const QString &text() const { return m_text; }

Q_SIGNALS:
    // Its time is over.
    void ended();

private:
    QString m_text;
    QTimer m_timer;
};

} // namespace ao::app
