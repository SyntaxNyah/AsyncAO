#include "ui/controls.h"

#include <QFontMetricsF>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QPalette>
#include <QStyleHints>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr double caretWidth = 1;
// As in browsers.
constexpr double fieldLetters = 20;
constexpr double areaRows = 2;
constexpr double linesPerNotch = 3;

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
                     [caret, &editor] { caret->follow(editor.cursorRectangle()); });
    caret->follow(editor.cursorRectangle());
    return caret;
}

template<class Editor> void applyStyle(Editor &editor, const Box &box, bool usesOwnLetters)
{
    editor.setFont(box.style.font);
    editor.setColor(box.style.color);
    editor.setRenderType(usesOwnLetters ? Editor::CurveRendering : Editor::NativeRendering);

    const QPalette palette = QGuiApplication::palette();
    const auto selection = readColor(box.style.variables.value(u"--selection-bg"_s));
    editor.setSelectionColor(selection.value_or(palette.color(QPalette::Highlight)));
    editor.setSelectedTextColor(selection ? box.style.color : palette.color(QPalette::HighlightedText));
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

void Caret::setColor(const QColor &color)
{
    m_box.style.background = color;
    redraw();
}

void Caret::follow(const QRectF &cursor)
{
    m_cursor = cursor;
    redraw();
    restartBlinking();
}

void Caret::redraw()
{
    m_box.rect = {0, 0, caretWidth, m_cursor.height()};
    showOwnBox(m_box, m_cursor.topLeft());
}

TextField::TextField(bool isPassword, QQuickItem *parent) : QQuickTextInput(parent)
{
    setEchoMode(isPassword ? Password : Normal);
    setSelectByMouse(true);
    setActiveFocusOnTab(true);
    // Long text scrolls inside the field and must not show outside of it.
    setClip(true);
    m_caret = replaceCursor(*this);
}

void TextField::show(const Box &box, bool usesOwnLetters)
{
    const QRectF area = contentAreaOf(box);
    applyStyle(*this, box, usesOwnLetters);
    // In the middle, with its letters on the same height as those of any other text.
    const double line = area.center().y() - (lineHeightOf(box.style) / 2);
    setPosition({area.left(), line + baselineOf(box.style) - baselineOffset()});
    setSize({area.width(), std::ceil(contentHeight())});
    m_caret->setColor(box.style.caretColor.value_or(box.style.color));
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
    connect(m_text, &QQuickTextEdit::cursorRectangleChanged, this, &TextArea::followCursor);
    connect(m_text, &QQuickTextEdit::contentSizeChanged, this, &TextArea::placeText);
}

void TextArea::show(const Box &box, bool usesOwnLetters)
{
    const QRectF area = contentAreaOf(box);
    applyStyle(*m_text, box, usesOwnLetters);
    setPosition(area.topLeft());
    setSize(area.size());
    m_text->setWidth(area.width());
    m_firstLine = baselineOf(box.style) - m_text->baselineOffset();
    placeText();
    m_caret->setColor(box.style.caretColor.value_or(box.style.color));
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
    m_text->setY(m_firstLine - m_scrolled);
}

void TextArea::followCursor()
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
    const double notches = event->angleDelta().y() / static_cast<double>(QWheelEvent::DefaultDeltasPerStep);
    const double before = m_scrolled;
    m_scrolled -= notches * linesPerNotch * QFontMetricsF(m_text->font()).lineSpacing();
    placeText();
    // At its end the page can have it.
    event->setAccepted(m_scrolled != before);
}

ClickCatcher::ClickCatcher(QQuickItem *parent) : QQuickItem(parent)
{
    setAcceptedMouseButtons(Qt::AllButtons);
}

void ClickCatcher::mousePressEvent(QMouseEvent * /*event*/)
{
    Q_EMIT clicked();
}

void ClickCatcher::wheelEvent(QWheelEvent * /*event*/)
{
    Q_EMIT clicked();
}

ScrollTrack::ScrollTrack(QQuickItem *parent) : QQuickItem(parent)
{
    setAcceptedMouseButtons(Qt::LeftButton);
    setAcceptHoverEvents(true);
    setCursor(Qt::ArrowCursor);
}

void ScrollTrack::use(bool isHovered, bool isHeld)
{
    const bool wasInUse = isInUse();
    m_isHovered = isHovered;
    m_isHeld = isHeld;
    if (isInUse() != wasInUse) {
        Q_EMIT inUseChanged();
    }
}

void ScrollTrack::hoverEnterEvent(QHoverEvent * /*event*/)
{
    use(true, m_isHeld);
}

void ScrollTrack::hoverLeaveEvent(QHoverEvent * /*event*/)
{
    use(false, m_isHeld);
}

void ScrollTrack::mousePressEvent(QMouseEvent *event)
{
    use(m_isHovered, true);
    Q_EMIT pressed(event->position().y());
}

void ScrollTrack::mouseMoveEvent(QMouseEvent *event)
{
    Q_EMIT dragged(event->position().y());
}

void ScrollTrack::mouseReleaseEvent(QMouseEvent * /*event*/)
{
    use(m_isHovered, false);
}

void ScrollTrack::mouseUngrabEvent()
{
    use(m_isHovered, false);
}

} // namespace ao::ui

#include "moc_controls.cpp"
