#pragma once

#include "ui/layout.h"

#include <QQuickItem>

#include <private/qquicktextinput_p.h>

namespace ao::ui {

// The text inside an <input>. Qt does the editing: cursor, selection, undo, clipboard and input methods.
class TextField : public QQuickTextInput
{
    Q_OBJECT

public:
    TextField(bool isPassword, QQuickItem *parent);

    // Follows the look and the size of the element around it.
    void show(const Box &box, bool usesOwnLetters);
    // How large it wants to be, whatever is written in it.
    [[nodiscard]] static QSizeF preferredSize(const ComputedStyle &style);
};

// Lies over the whole screen while a list is open, so that a click anywhere else closes the list.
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
