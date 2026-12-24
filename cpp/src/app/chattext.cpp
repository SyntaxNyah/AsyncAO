#include "app/chattext.h"

#include "ui/layout.h"

#include <QQuickWindow>
#include <QSGTextNode>

#include <algorithm>
#include <array>
#include <ranges>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// What the theme calls them. White is the color of the element, and so is every color that the theme leaves out.
struct ColorName
{
    ao2::TextColor color = ao2::TextColor::white;
    QStringView variable;
};
constexpr std::array colorNames{
    ColorName{.color = ao2::TextColor::green, .variable = u"--chat-green"},
    ColorName{.color = ao2::TextColor::red, .variable = u"--chat-red"},
    ColorName{.color = ao2::TextColor::orange, .variable = u"--chat-orange"},
    ColorName{.color = ao2::TextColor::blue, .variable = u"--chat-blue"},
    ColorName{.color = ao2::TextColor::yellow, .variable = u"--chat-yellow"},
    ColorName{.color = ao2::TextColor::pink, .variable = u"--chat-pink"},
    ColorName{.color = ao2::TextColor::cyan, .variable = u"--chat-cyan"},
    ColorName{.color = ao2::TextColor::grey, .variable = u"--chat-grey"},
};

QString variableOf(ao2::TextColor color)
{
    const auto name = std::ranges::find(colorNames, color, &ColorName::color);
    return name != colorNames.end() ? name->variable.toString() : QString();
}

} // namespace

QString colorInTheme(const courtroom::LetterColor &color)
{
    if (const auto *exact = std::get_if<QColor>(&color)) {
        return exact->name();
    }
    const QString variable = variableOf(std::get<ao2::TextColor>(color));
    return variable.isEmpty() ? u"inherit"_s : u"var(%1, inherit)"_s.arg(variable);
}

ChatText::ChatText(QQuickItem *parent) : EmbeddedItem(parent)
{
    setFlag(ItemHasContents);
}

void ChatText::followStyle(const ui::ComputedStyle &style)
{
    m_style = style;
    setClip(style.overflowX != ui::Overflow::Visible);
    breakLines();
}

QColor ChatText::colorOf(const courtroom::LetterColor &color) const
{
    if (const auto *exact = std::get_if<QColor>(&color)) {
        return *exact;
    }
    const QString variable = variableOf(std::get<ao2::TextColor>(color));
    return ui::readColor(m_style.variables.value(variable)).value_or(m_style.color);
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
    breakLines();
}

void ChatText::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    EmbeddedItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        breakLines();
    }
}

std::shared_ptr<QTextLayout> ChatText::makeLayout(bool hasColors) const
{
    QList<QTextLayout::FormatRange> formats;
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : m_styles) {
        QTextCharFormat format;
        if (hasColors) {
            format.setForeground(colorOf(part.style.color));
        }
        if (part.style.isBold) {
            format.setFontWeight(QFont::Bold);
        }
        if (part.style.isItalic) {
            format.setFontItalic(true);
        }
        formats.append({.start = static_cast<int>(start), .length = static_cast<int>(part.length), .format = format});
        start += part.length;
    }
    auto layout = std::make_shared<QTextLayout>(m_text, m_style.font);
    QTextOption option = ui::textOption(m_style);
    // The message says so with "~~"; otherwise it is up to the theme.
    if (m_alignment != Qt::AlignLeft) {
        option.setAlignment(m_alignment);
    }
    layout->setTextOption(option);
    layout->setFormats(formats);
    layout->beginLayout();
    double y = 0;
    for (QTextLine line = layout->createLine(); line.isValid(); line = layout->createLine()) {
        line.setLineWidth(width());
        line.setPosition({0, y + ui::baselineOf(m_style) - line.ascent()});
        y += ui::lineHeightOf(m_style);
    }
    layout->endLayout();
    layout->setPosition({0, std::min(0.0, height() - y)});
    return layout;
}

void ChatText::breakLines()
{
    m_layout = makeLayout(true);
    m_shadowLayout = m_style.textShadows.isEmpty() ? nullptr : makeLayout(false);
    update();
}

QSGNode *ChatText::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    // The new node owns those that are added to it.
    delete oldNode;
    auto *node = new QSGNode;
    const auto add = [this, node](QTextLayout &layout, const QColor &color, QPointF offset) {
        QSGTextNode *text = window()->createTextNode();
        text->setRenderType(QSGTextNode::NativeRendering);
        text->setColor(color);
        text->addTextLayout(layout.position() + offset, &layout);
        node->appendChildNode(text);
    };
    if (m_shadowLayout != nullptr) {
        // The first shadow in the list lies on top of the others.
        for (const ui::Shadow &shadow : m_style.textShadows | std::views::reverse) {
            add(*m_shadowLayout, shadow.color, shadow.offset);
        }
    }
    if (m_layout != nullptr) {
        add(*m_layout, m_style.color, {});
    }
    return node;
}

} // namespace ao::app

#include "moc_chattext.cpp"
