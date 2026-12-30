// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

#include <functional>

namespace ao::app {

// The base of the parts that CourtroomParts makes for a screen of the courtroom. What only helps one of them is no
// CourtroomPart.
class CourtroomPart : public QObject
{
    Q_OBJECT

public:
    Q_DISABLE_COPY_MOVE(CourtroomPart)
    ~CourtroomPart() override;

    virtual void addTo(ui::Model &model) const = 0;

Q_SIGNALS:
    // addTo() adds something else now.
    void changed();

protected:
    // The screen and the courtroom outlive it.
    CourtroomPart(ui::Screen &screen, Courtroom &courtroom, QObject *parent);

    // After a choice, the player can go on with their message at once.
    void goOnWriting() { m_screen.focus(QStringLiteral("say")); }

    // The actions "color.next" and "color.previous" for "color", by a hotkey or by scrolling over an element with
    // scroll-through="color". Gets 1 or -1.
    void onStep(const QString &of, const std::function<void(int)> &go);
    // The place in a list after such a step. It begins again behind its end.
    [[nodiscard]] static qsizetype stepFrom(qsizetype place, int step, qsizetype count)
    {
        return (place + step + count) % count;
    }

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
};

} // namespace ao::app
