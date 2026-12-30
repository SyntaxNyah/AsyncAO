// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"

#include <QQuickItem>
#include <QTimer>

#include <optional>
#include <private/qquicktextedit_p.h>
#include <private/qquicktextinput_p.h>

namespace ao::ui {

// A stretch of the text in a field. The color is a value for CSS.
struct ColoredText
{
    qsizetype length = 0;
    QString color;
    bool operator==(const ColoredText &) const = default;
};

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
    virtual void deselectText() = 0;
    // Without a length, the cursor goes there.
    virtual void selectText(qsizetype /*start*/, qsizetype /*length*/) { }
    // Puts the cursor there, unless that is inside of the selection.
    virtual void goTo(QPointF /*scenePosition*/) { }
    // Where the selected letters are that can be seen, or else the cursor, in the coordinates of its item.
    [[nodiscard]] virtual std::optional<QRectF> selectionArea() const { return std::nullopt; }
    // Follows the look and the size of the element around it.
    virtual void show(const Box &box, bool usesOwnLetters) = 0;
    // Whether the letters are drawn from their curves, as last shown.
    [[nodiscard]] virtual bool usesOwnLetters() const = 0;
    // From the start of the text on. What is not covered has the color of the element.
    virtual void setColors(const QList<ColoredText> & /*colors*/) { }
};

// The cursor, drawn as the style asks for instead of in the colour of the text. It shows while its editor has
// the focus, and blinks as the system says.
class Caret : public ElementItem
{
    Q_OBJECT

public:
    explicit Caret(QQuickItem *parent);

    // Its color, and its width from --caret-width.
    void applyStyle(const ComputedStyle &style);
    void setFocused(bool isFocused);
    // To the rectangle that Qt gives the cursor; it stays on while it moves.
    void moveTo(const QRectF &cursor);

private:
    void redraw();
    void restartBlinking();

    Box m_box;
    QRectF m_cursor;
    double m_width = 0;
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
    void setContent(const QString &text) override
    {
        setText(text);
        if (isReadOnly()) {
            // Too long a text shows its beginning.
            setCursorPosition(0);
        }
    }
    void deselectText() override { deselect(); }
    void selectText(qsizetype start, qsizetype length) override;
    void goTo(QPointF scenePosition) override;
    [[nodiscard]] std::optional<QRectF> selectionArea() const override;
    void show(const Box &box, bool usesOwnLetters) override;
    [[nodiscard]] bool usesOwnLetters() const override { return renderType() == CurveRendering; }
    void setColors(const QList<ColoredText> &colors) override;
    // How large it wants to be, whatever is written in it.
    [[nodiscard]] static QSizeF preferredSize(const ComputedStyle &style);

Q_SIGNALS:
    // It goes to the next control unless somebody accepts it here.
    void tabPressed(QKeyEvent *event);
    // Another part is selected, or the cursor has moved. With the mouse, once the button is up again.
    void textSelected(qsizetype start, qsizetype length);

protected:
    void mousePressEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void mouseUngrabEvent() override;
    void inputMethodEvent(QInputMethodEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    void colorLetters();
    void tellSelection();

    Caret *m_caret = nullptr;
    // The mouse is selecting.
    bool m_isPressed = false;
    QList<ColoredText> m_colors;
    // The CSS variables of the element, which give the colors.
    QHash<QString, QString> m_variables;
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
    void deselectText() override { m_text->deselect(); }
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
    void scrollToCursor();
    void placeText();

    LinesEditor *m_text = nullptr;
    Caret *m_caret = nullptr;
    // Where the first line stands, as in any other text of the same style.
    double m_firstLine = 0;
    double m_scrolled = 0;
};

} // namespace ao::ui
