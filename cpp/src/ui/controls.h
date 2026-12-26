#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"

#include <QQuickItem>
#include <QTimer>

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
    void followStyle(const ComputedStyle &style);
    void setFocused(bool isFocused);
    // To the rectangle that Qt gives the cursor; it stays on while it moves.
    void follow(const QRectF &cursor);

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
    void setContent(const QString &text) override { setText(text); }
    void deselectText() override { deselect(); }
    void show(const Box &box, bool usesOwnLetters) override;
    [[nodiscard]] bool usesOwnLetters() const override { return renderType() == CurveRendering; }
    void setColors(const QList<ColoredText> &colors) override;
    // How large it wants to be, whatever is written in it.
    [[nodiscard]] static QSizeF preferredSize(const ComputedStyle &style);

Q_SIGNALS:
    // It goes to the next control unless somebody accepts it here.
    void tabPressed(QKeyEvent *event);

protected:
    void inputMethodEvent(QInputMethodEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    void colorLetters();

    Caret *m_caret = nullptr;
    QList<ColoredText> m_colors;
    // Of the element, for the colors.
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

} // namespace ao::ui
