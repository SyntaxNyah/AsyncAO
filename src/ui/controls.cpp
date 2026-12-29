// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/controls.h"

#include <QFontMetricsF>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QStyleHints>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>
#include <private/qquicktextinput_p_p.h>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// As in browsers.
constexpr double fieldLetters = 20;
constexpr double areaRows = 2;

// Qt draws its own cursor in the colour of the text, so that one is kept off and a caret of ours takes its place.
template<class Editor> Caret *replaceCursor(Editor &editor)
{
    auto *caret = new Caret(&editor);
    QObject::connect(&editor, &Editor::cursorVisibleChanged, &editor, [&editor](bool isVisible) {
        if (isVisible) {
            editor.setCursorVisible(false);
        }
    });
    editor.setCursorVisible(false);
    QObject::connect(&editor, &QQuickItem::activeFocusChanged, caret, &Caret::setFocused);
    QObject::connect(&editor, &Editor::cursorRectangleChanged, caret,
                     [caret, &editor] { caret->moveTo(editor.cursorRectangle()); });
    caret->moveTo(editor.cursorRectangle());
    return caret;
}

template<class Editor> void applyStyle(Editor &editor, const Box &box, bool usesOwnLetters)
{
    editor.setFont(box.style.font);
    editor.setColor(box.style.color);
    editor.setRenderType(usesOwnLetters ? Editor::CurveRendering : Editor::NativeRendering);

    const SelectionColors selection = selectionColorsOf(box.style);
    editor.setSelectionColor(selection.background);
    editor.setSelectedTextColor(selection.letters);
}

} // namespace

Caret::Caret(QQuickItem *parent) : ElementItem(parent), m_blink(new QTimer(this))
{
    setVisible(false);
    // Half of the flash time is on, and half off.
    constexpr int halves = 2;
    m_blink->setInterval(QGuiApplication::styleHints()->cursorFlashTime() / halves);
    connect(m_blink, &QTimer::timeout, this, [this] { setVisible(!isVisible()); });
}

void Caret::setFocused(bool isFocused)
{
    m_isFocused = isFocused;
    restartBlinking();
}

void Caret::restartBlinking()
{
    m_blink->stop();
    setVisible(m_isFocused);
    if (m_isFocused && m_blink->interval() > 0) {
        m_blink->start();
    }
}

void Caret::applyStyle(const ComputedStyle &style)
{
    m_box.style.background = style.caretColor.value_or(style.color);
    const auto width = readLength(style.variables.value(u"--caret-width"_s),
                                  {.fontSize = static_cast<double>(style.font.pixelSize()),
                                   .rootFontSize = 0,
                                   .viewport = {},
                                   .font = &style.font,
                                   .isDark = false});
    m_width = width ? width->resolveOrZero(0) : 0;
    redraw();
}

void Caret::moveTo(const QRectF &cursor)
{
    m_cursor = cursor;
    redraw();
    restartBlinking();
}

void Caret::redraw()
{
    m_box.rect = {0, 0, m_width, m_cursor.height()};
    showOwnBox(m_box, m_cursor.topLeft());
}

TextField::TextField(bool isPassword, QQuickItem *parent) : QQuickTextInput(parent)
{
    setEchoMode(isPassword ? Password : Normal);
    setSelectByMouse(true);
    // As in browsers, also while another control has the keyboard.
    setPersistentSelection(true);
    setActiveFocusOnTab(true);
    // Long text scrolls inside the field and must not show outside of it.
    setClip(true);
    m_caret = replaceCursor(*this);
    connect(this, &TextField::selectionStartChanged, this, &TextField::tellSelection);
    connect(this, &TextField::selectionEndChanged, this, &TextField::tellSelection);
    // Also when the text moves inside the field.
    connect(this, &TextField::cursorRectangleChanged, this, &TextField::tellSelection);
}

void TextField::selectText(qsizetype start, qsizetype length)
{
    select(static_cast<int>(start), static_cast<int>(start + length));
}

void TextField::goTo(QPointF scenePosition)
{
    const double wanted = mapFromScene(scenePosition).x();
    const auto distanceTo = [this, wanted](int place) { return std::abs(positionToRectangle(place).left() - wanted); };
    int nearest = 0;
    for (int place = 1; place <= length(); ++place) {
        if (distanceTo(place) < distanceTo(nearest)) {
            nearest = place;
        }
    }
    forceActiveFocus(Qt::MouseFocusReason);
    if (selectionStart() == selectionEnd() || nearest < selectionStart() || nearest > selectionEnd()) {
        select(nearest, nearest);
    }
}

std::optional<QRectF> TextField::selectionArea() const
{
    const bool hasSelection = selectionStart() != selectionEnd();
    const double left = positionToRectangle(hasSelection ? selectionStart() : cursorPosition()).left();
    const double right = positionToRectangle(hasSelection ? selectionEnd() : cursorPosition()).left();
    const auto inside = [this](double x) { return std::clamp(x, 0.0, width()); };
    return QRectF(QPointF(inside(std::min(left, right)), 0), QPointF(inside(std::max(left, right)), height()));
}

void TextField::tellSelection()
{
    if (!m_isPressed) {
        const bool hasSelection = selectionStart() != selectionEnd();
        Q_EMIT textSelected(hasSelection ? selectionStart() : cursorPosition(), selectionEnd() - selectionStart());
    }
}

void TextField::mousePressEvent(QMouseEvent *event)
{
    QQuickTextInput::mousePressEvent(event);
    m_isPressed = event->button() == Qt::LeftButton;
}

void TextField::mouseReleaseEvent(QMouseEvent *event)
{
    QQuickTextInput::mouseReleaseEvent(event);
    m_isPressed = false;
    tellSelection();
}

void TextField::mouseUngrabEvent()
{
    QQuickTextInput::mouseUngrabEvent();
    m_isPressed = false;
    tellSelection();
}

void TextField::show(const Box &box, bool usesOwnLetters)
{
    const QRectF area = contentAreaOf(box);
    applyStyle(*this, box, usesOwnLetters);
    // In the middle, with its letters on the same height as those of any other text.
    const double line = area.center().y() - (lineHeightOf(box.style) / 2);
    const QPointF letters(area.left(), line + baselineOf(box.style));
    setPosition(onPixels(letters, pixelRatioOf(*this)) - QPointF(0, baselineOffset()));
    setSize({area.width(), std::ceil(contentHeight())});
    m_caret->applyStyle(box.style);
    m_variables = box.style.variables;
    colorLetters();
}

void TextField::inputMethodEvent(QInputMethodEvent *event)
{
    QQuickTextInput::inputMethodEvent(event);
    // It has colors of its own while it writes, and leaves none behind.
    colorLetters();
}

void TextField::keyPressEvent(QKeyEvent *event)
{
    if (event->key() == Qt::Key_Tab || event->key() == Qt::Key_Backtab) {
        event->ignore();
        Q_EMIT tabPressed(event);
        return;
    }
    if (event->matches(QKeySequence::Copy) && selectedText().isEmpty()) {
        // The page can have a selection.
        event->ignore();
        return;
    }
    QQuickTextInput::keyPressEvent(event);
}

void TextField::setColors(const QList<ColoredText> &colors)
{
    m_colors = colors;
    colorLetters();
}

void TextField::colorLetters()
{
    auto *field = static_cast<QQuickTextInputPrivate *>(QQuickTextInputPrivate::get(this));
    if (field->composeMode() || echoMode() != Normal) {
        return;
    }
    QList<QTextLayout::FormatRange> formats;
    qsizetype start = 0;
    for (const ColoredText &part : std::as_const(m_colors)) {
        const qsizetype length = std::min(part.length, text().size() - start);
        if (const auto color = readColor(withVariables(part.color, m_variables)); color && length > 0) {
            QTextCharFormat format;
            format.setForeground(*color);
            formats.append({.start = static_cast<int>(start), .length = static_cast<int>(length), .format = format});
        }
        start += std::max<qsizetype>(length, 0);
    }
    if (field->m_textLayout.formats() != formats) {
        field->m_textLayout.setFormats(formats);
        field->updateLayout();
    }
}

QSizeF TextField::preferredSize(const ComputedStyle &style)
{
    return {fieldLetters * QFontMetricsF(style.font).averageCharWidth(), lineHeightOf(style)};
}

void LinesEditor::keyPressEvent(QKeyEvent *event)
{
    if (event->key() == Qt::Key_Tab || event->key() == Qt::Key_Backtab) {
        event->ignore();
        return;
    }
    if (event->matches(QKeySequence::Copy) && selectedText().isEmpty()) {
        // The page can have a selection.
        event->ignore();
        return;
    }
    QQuickTextEdit::keyPressEvent(event);
}

TextArea::TextArea(QQuickItem *parent) : QQuickItem(parent)
{
    // It must be one before it has anything inside.
    setFlag(ItemIsFocusScope);
    m_text = new LinesEditor(this);
    setActiveFocusOnTab(true);
    setClip(true);
    m_text->setFocus(true);
    m_text->setTextFormat(QQuickTextEdit::PlainText);
    m_text->setWrapMode(QQuickTextEdit::WrapAtWordBoundaryOrAnywhere);
    m_text->setSelectByMouse(true);
    m_caret = replaceCursor(*m_text);
    connect(m_text, &QQuickTextEdit::textChanged, this, &TextArea::textChanged);
    connect(m_text, &QQuickTextEdit::cursorRectangleChanged, this, &TextArea::scrollToCursor);
    connect(m_text, &QQuickTextEdit::contentSizeChanged, this, &TextArea::placeText);
}

void TextArea::show(const Box &box, bool usesOwnLetters)
{
    const QRectF area = contentAreaOf(box);
    applyStyle(*m_text, box, usesOwnLetters);
    setPosition(onPixels(area.topLeft(), pixelRatioOf(*this)));
    setSize(area.size());
    m_text->setWidth(area.width());
    m_firstLine = onPixels(baselineOf(box.style), pixelRatioOf(*this)) - m_text->baselineOffset();
    placeText();
    m_caret->applyStyle(box.style);
}

QSizeF TextArea::preferredSize(const ComputedStyle &style)
{
    return {fieldLetters * QFontMetricsF(style.font).averageCharWidth(), areaRows * lineHeightOf(style)};
}

// The text is as tall as its lines, and is shown from where the player scrolled to.
void TextArea::placeText()
{
    const double shown = height();
    const double whole = m_firstLine + m_text->contentHeight();
    m_scrolled = std::clamp(m_scrolled, 0.0, std::max(0.0, whole - shown));
    m_text->setHeight(std::max(m_text->contentHeight(), shown - m_firstLine));
    m_text->setY(m_firstLine - onPixels(m_scrolled, pixelRatioOf(*this)));
}

void TextArea::scrollToCursor()
{
    const QRectF cursor = m_text->cursorRectangle().translated(0, m_firstLine);
    if (cursor.top() < m_scrolled) {
        m_scrolled = cursor.top();
    } else if (cursor.bottom() > m_scrolled + height()) {
        m_scrolled = cursor.bottom() - height();
    }
    placeText();
}

void TextArea::wheelEvent(QWheelEvent *event)
{
    const double before = m_scrolled;
    m_scrolled += scrollLinesOf(*event).y() * QFontMetricsF(m_text->font()).lineSpacing();
    placeText();
    // At its end the page can have it.
    event->setAccepted(m_scrolled != before);
}

} // namespace ao::ui

#include "moc_controls.cpp"
