#include "app/chattext.h"

#include <QQuickWindow>
#include <QSGTextNode>

#include <algorithm>
#include <utility>

namespace ao::app {

namespace {

// Those of AO2's default theme.
constexpr QColor green(0, 247, 0);
constexpr QColor red(247, 0, 57);
constexpr QColor orange(247, 115, 57);
constexpr QColor blue(107, 198, 247);
constexpr QColor yellow(247, 247, 0);
constexpr QColor pink(247, 115, 247);
constexpr QColor cyan(128, 247, 247);
constexpr QColor grey(160, 181, 205);
constexpr QColor white(247, 247, 247);

QColor colorOf(const courtroom::LetterColor &color)
{
    if (const auto *exact = std::get_if<QColor>(&color)) {
        return *exact;
    }
    switch (std::get<ao2::TextColor>(color)) {
    case ao2::TextColor::green:
        return green;
    case ao2::TextColor::red:
        return red;
    case ao2::TextColor::orange:
        return orange;
    case ao2::TextColor::blue:
        return blue;
    case ao2::TextColor::yellow:
        return yellow;
    case ao2::TextColor::pink:
        return pink;
    case ao2::TextColor::cyan:
        return cyan;
    case ao2::TextColor::grey:
        return grey;
    case ao2::TextColor::white:
    case ao2::TextColor::rainbow:
        break;
    }
    return white;
}

} // namespace

ChatText::ChatText(QQuickItem *parent) : QQuickItem(parent)
{
    setFlag(ItemHasContents);
    setClip(true);
}

void ChatText::setFont(const QFont &font)
{
    if (m_font != font) {
        m_font = font;
        breakLines();
    }
}

void ChatText::show(const stage::ShownText &text)
{
    const QString shown = text.isVisible ? text.before.text + text.text.text.first(text.shown) : QString();
    if (shown == m_text) {
        return;
    }
    m_text = shown;
    m_alignment = text.text.alignment;
    m_formats.clear();
    const QList<courtroom::StyledPart> styles = text.before.styles + text.text.styles;
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : styles) {
        QTextCharFormat format;
        format.setForeground(colorOf(part.style.color));
        format.setFontWeight(part.style.isBold ? QFont::Bold : m_font.weight());
        format.setFontItalic(part.style.isItalic);
        m_formats.append({.start = static_cast<int>(start), .length = static_cast<int>(part.length), .format = format});
        start += part.length;
    }
    breakLines();
}

void ChatText::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    QQuickItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        breakLines();
    }
}

void ChatText::breakLines()
{
    const auto layout = std::make_shared<QTextLayout>(m_text, m_font);
    QTextOption option(m_alignment);
    option.setWrapMode(QTextOption::WrapAtWordBoundaryOrAnywhere);
    layout->setTextOption(option);
    layout->setFormats(m_formats);
    layout->beginLayout();
    double y = 0;
    for (QTextLine line = layout->createLine(); line.isValid(); line = layout->createLine()) {
        line.setLineWidth(width());
        line.setPosition({0, y});
        y += line.height();
    }
    layout->endLayout();
    layout->setPosition({0, std::min(0.0, height() - y)});
    m_layout = layout;
    update();
}

QSGNode *ChatText::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    auto *node = static_cast<QSGTextNode *>(oldNode);
    if (node == nullptr) {
        node = window()->createTextNode();
        node->setRenderType(QSGTextNode::NativeRendering);
    }
    node->clear();
    if (m_layout != nullptr) {
        node->addTextLayout(m_layout->position(), m_layout.get());
    }
    return node;
}

} // namespace ao::app

#include "moc_chattext.cpp"
