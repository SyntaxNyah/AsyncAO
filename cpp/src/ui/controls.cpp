#include "ui/controls.h"

#include <QFontMetricsF>
#include <QGuiApplication>
#include <QPalette>

namespace ao::ui {

using namespace Qt::StringLiterals;

TextField::TextField(bool isPassword, QQuickItem *parent) : QQuickTextInput(parent)
{
    setEchoMode(isPassword ? Password : Normal);
    setVAlign(AlignVCenter);
    setSelectByMouse(true);
    setActiveFocusOnTab(true);
    // Long text scrolls inside the field and must not show outside of it.
    setClip(true);
}

void TextField::show(const Box &box, bool usesOwnLetters)
{
    const QRectF area = contentAreaOf(box);
    setPosition(area.topLeft());
    setSize(area.size());
    setFont(box.style.font);
    setColor(box.style.color);
    setRenderType(usesOwnLetters ? CurveRendering : NativeRendering);

    const QPalette palette = QGuiApplication::palette();
    const auto selection = readColor(box.style.variables.value(u"--selection-bg"_s));
    setSelectionColor(selection.value_or(palette.color(QPalette::Highlight)));
    setSelectedTextColor(selection ? box.style.color : palette.color(QPalette::HighlightedText));
}

QSizeF TextField::preferredSize(const ComputedStyle &style)
{
    // As in browsers.
    constexpr double letters = 20;
    const QFontMetricsF metrics(style.font);
    const double height = style.lineHeight > 0 ? style.lineHeight : metrics.lineSpacing();
    return {letters * metrics.averageCharWidth(), height};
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

} // namespace ao::ui

#include "moc_controls.cpp"
