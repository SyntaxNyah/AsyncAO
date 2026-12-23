#include "app/chattext.h"

#include <QQuickWindow>
#include <QSGTextNode>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::app {

namespace {

// What the theme calls them. White is the color of the element, and so is every color that the theme leaves out.
constexpr std::array<std::pair<ao2::TextColor, QStringView>, 8> colorNames{{
    {ao2::TextColor::green, u"--chat-green"},
    {ao2::TextColor::red, u"--chat-red"},
    {ao2::TextColor::orange, u"--chat-orange"},
    {ao2::TextColor::blue, u"--chat-blue"},
    {ao2::TextColor::yellow, u"--chat-yellow"},
    {ao2::TextColor::pink, u"--chat-pink"},
    {ao2::TextColor::cyan, u"--chat-cyan"},
    {ao2::TextColor::grey, u"--chat-grey"},
}};

} // namespace

ChatText::ChatText(QQuickItem *parent) : QQuickItem(parent)
{
    setFlag(ItemHasContents);
    setClip(true);
}

void ChatText::followTheme(const ui::Screen &screen, const QString &id)
{
    const QFont font = screen.fontOf(id);
    const QColor color = screen.colorOf(id);
    QHash<ao2::TextColor, QColor> colors;
    for (const auto &[name, variable] : colorNames) {
        colors.insert(name, screen.colorOf(id, variable.toString()));
    }
    if (m_font != font || m_color != color || m_colors != colors) {
        m_font = font;
        m_color = color;
        m_colors = colors;
        applyStyles();
    }
}

QColor ChatText::colorOf(const courtroom::LetterColor &color) const
{
    const auto *exact = std::get_if<QColor>(&color);
    return exact != nullptr ? *exact : m_colors.value(std::get<ao2::TextColor>(color), m_color);
}

void ChatText::show(const stage::ShownText &text)
{
    const QString shown = text.isVisible ? text.before.text + text.text.text.first(text.shown) : QString();
    if (shown == m_text) {
        return;
    }
    m_text = shown;
    m_alignment = text.text.alignment;
    m_styles = text.before.styles + text.text.styles;
    applyStyles();
}

void ChatText::applyStyles()
{
    m_formats.clear();
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : std::as_const(m_styles)) {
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
