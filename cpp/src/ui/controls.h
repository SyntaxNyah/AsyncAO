#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"

#include <QQuickItem>
#include <QTimer>

#include <private/qquicktextedit_p.h>
#include <private/qquicktextinput_p.h>

namespace ao::ui {

// What the screen needs from a place where the player writes text.
class TextEditor
{
public:
    TextEditor() = default;
    virtual ~TextEditor() = default;
    Q_DISABLE_COPY_MOVE(TextEditor)

    [[nodiscard]] virtual QQuickItem &item() = 0;
    [[nodiscard]] virtual QString content() const = 0;
    virtual void setContent(const QString &text) = 0;
    // Follows the look and the size of the element around it.
    virtual void show(const Box &box, bool usesOwnLetters) = 0;
    // Whether the letters are drawn from their curves, as last shown.
    [[nodiscard]] virtual bool usesOwnLetters() const = 0;
};

// The cursor, drawn in the colour the style asks for instead of the colour of the text. It shows while its editor has
// the focus, and blinks as the system says.
class Caret : public ElementItem
{
    Q_OBJECT

public:
    explicit Caret(QQuickItem *parent);

    void setColor(const QColor &color);
    void setFocused(bool isFocused);
    // To the rectangle that Qt gives the cursor; it stays on while it moves.
    void follow(const QRectF &cursor);

private:
    void redraw();
    void restartBlinking();

    Box m_box;
    QRectF m_cursor;
    QTimer *m_blink = nullptr;
    bool m_isFocused = false;
};

// The text inside an <input>. Qt does the editing: cursor, selection, undo, clipboard and input methods.
class TextField : public QQuickTextInput, public TextEditor
{
    Q_OBJECT

public:
    TextField(bool isPassword, QQuickItem *parent);

    [[nodiscard]] QQuickItem &item() override { return *this; }
    [[nodiscard]] QString content() const override { return text(); }
    void setContent(const QString &text) override { setText(text); }
    void show(const Box &box, bool usesOwnLetters) override;
    [[nodiscard]] bool usesOwnLetters() const override { return renderType() == CurveRendering; }
    // How large it wants to be, whatever is written in it.
    [[nodiscard]] static QSizeF preferredSize(const ComputedStyle &style);

private:
    Caret *m_caret = nullptr;
};

// Qt's multi-line editor, except that Tab goes to the next control as in browsers.
class LinesEditor : public QQuickTextEdit
{
    Q_OBJECT

public:
    using QQuickTextEdit::QQuickTextEdit;

protected:
    void keyPressEvent(QKeyEvent *event) override;
};

// The text inside a <textarea>: lines that wrap, and that scroll inside when there are more than fit.
class TextArea : public QQuickItem, public TextEditor
{
    Q_OBJECT

public:
    explicit TextArea(QQuickItem *parent);

    [[nodiscard]] QQuickItem &item() override { return *this; }
    [[nodiscard]] QString content() const override { return m_text->text(); }
    void setContent(const QString &text) override { m_text->setText(text); }
    void show(const Box &box, bool usesOwnLetters) override;
    [[nodiscard]] bool usesOwnLetters() const override
    {
        return m_text->renderType() == QQuickTextEdit::CurveRendering;
    }
    [[nodiscard]] static QSizeF preferredSize(const ComputedStyle &style);

Q_SIGNALS:
    void textChanged();

protected:
    void wheelEvent(QWheelEvent *event) override;

private:
    // Moves the text so that the cursor is inside.
    void followCursor();
    void placeText();

    LinesEditor *m_text = nullptr;
    Caret *m_caret = nullptr;
    // Where the first line stands, as in any other text of the same style.
    double m_firstLine = 0;
    double m_scrolled = 0;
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

// Lies along the edge of what scrolls, a little wider than the scrollbar that is drawn, and takes the mouse for it.
// It leaves the keyboard where it is.
class ScrollTrack : public QQuickItem
{
    Q_OBJECT

public:
    explicit ScrollTrack(QQuickItem *parent);

    // The mouse is on it, or holds it.
    [[nodiscard]] bool isInUse() const { return m_isHovered || m_isHeld; }

Q_SIGNALS:
    // Both with the distance from its top.
    void pressed(double place);
    void dragged(double place);
    void inUseChanged();

protected:
    void hoverEnterEvent(QHoverEvent *event) override;
    void hoverLeaveEvent(QHoverEvent *event) override;
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void mouseUngrabEvent() override;

private:
    void use(bool isHovered, bool isHeld);

    bool m_isHovered = false;
    bool m_isHeld = false;
};

} // namespace ao::ui
