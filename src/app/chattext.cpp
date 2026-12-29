// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chattext.h"

#include "ui/layout.h"

#include <QAccessibilityHints>
#include <QGuiApplication>
#include <QMatrix4x4>
#include <QMetaEnum>
#include <QQuickWindow>
#include <QSGTextNode>
#include <QStyleHints>

#include <algorithm>
#include <array>
#include <ranges>
#include <utility>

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

// How often letters move.
constexpr std::chrono::milliseconds letterStep{16};

// Keeps the nodes that move the letters, in their order.
class TextNode : public QSGNode
{
public:
    QList<QSGTransformNode *> letters;
};

bool isMotionReduced()
{
    return QGuiApplication::styleHints()->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion;
}

} // namespace

QString variableOf(ao2::TextColor color)
{
    const auto name = std::ranges::find(colorNames, color, &ColorName::color);
    return name != colorNames.end() ? name->variable.toString() : QString();
}

QString colorInTheme(const courtroom::LetterColor &color)
{
    if (const auto *exact = std::get_if<QColor>(&color)) {
        return exact->name();
    }
    const QString variable = variableOf(std::get<ao2::TextColor>(color));
    return variable.isEmpty() ? u"inherit"_s : u"var(%1, inherit)"_s.arg(variable);
}

QString nameOf(ao2::TextColor color)
{
    return QString::fromLatin1(QMetaEnum::fromType<ao2::TextColor>().valueToKey(static_cast<quint64>(color)));
}

std::optional<ao2::TextColor> textColorNamed(const QString &name)
{
    const QByteArray wanted = name.trimmed().toLower().toLatin1();
    const auto color = QMetaEnum::fromType<ao2::TextColor>().keyToValue(wanted.constData());
    return color >= 0 && color <= static_cast<int>(ao2::TextColor::grey)
        ? std::optional(static_cast<ao2::TextColor>(color))
        : std::nullopt;
}

ChatText::ChatText(QQuickItem *parent, timing::TimeSource &time)
    : EmbeddedItem(parent), m_time(time), m_start(time.now())
{
    setFlag(ItemHasContents);
    connect(&m_nextStep, &timing::Alarm::rang, this, &ChatText::moveLetters);
}

void ChatText::applyStyle(const ui::ComputedStyle &style)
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
    const QString whole = text.isVisible ? text.before.text + text.text.text : QString();
    const qsizetype shown = text.isVisible ? text.before.text.size() + text.shown : 0;
    const QList<courtroom::StyledPart> styles = text.before.styles + text.text.styles;
    if (whole == m_text && shown == m_shown && styles == m_styles && text.text.alignment == m_alignment) {
        return;
    }
    m_text = whole;
    m_shown = shown;
    m_alignment = text.text.alignment;
    m_styles = styles;
    breakLines();
}

void ChatText::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    EmbeddedItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        breakLines();
    }
}

void ChatText::itemChange(ItemChange change, const ItemChangeData &data)
{
    if (change == ItemDevicePixelRatioHasChanged) {
        m_isNew = true;
        update();
    }
    EmbeddedItem::itemChange(change, data);
}

LetterTime ChatText::time() const
{
    return isMotionReduced() ? LetterTime(0) : std::chrono::duration_cast<LetterTime>(m_time.now() - m_start);
}

void ChatText::moveLetters()
{
    m_nextStep.start(letterStep);
    const bool hasColors = std::ranges::any_of(m_styles, [](const courtroom::StyledPart &part) {
        return changesInTime(part.style.effect) && !movesLetters(part.style.effect);
    });
    if (hasColors) {
        breakLines();
    } else {
        update();
    }
}

QTextCharFormat ChatText::formatOf(const courtroom::LetterStyle &style, bool hasColors) const
{
    QTextCharFormat format;
    if (hasColors) {
        format.setForeground(colorOf(style.color));
    }
    if (style.isBold) {
        format.setFontWeight(QFont::Bold);
    }
    if (style.isItalic) {
        format.setFontItalic(true);
    }
    return format;
}

std::shared_ptr<QTextLayout> ChatText::makeLayout(bool hasColors) const
{
    const LetterTime now = time();
    // They must not overlap: the scene graph then draws the wrong letters.
    QList<QTextLayout::FormatRange> formats;
    const auto add = [&formats](qsizetype from, qsizetype to, const QTextCharFormat &format) {
        if (from < to) {
            formats.append({.start = static_cast<int>(from), .length = static_cast<int>(to - from), .format = format});
        }
    };
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : m_styles) {
        const qsizetype end = start + part.length;
        const qsizetype shownEnd = std::clamp(m_shown, start, end);
        const QTextCharFormat format = formatOf(part.style, hasColors);
        QTextCharFormat hidden = format;
        hidden.setForeground(Qt::transparent);
        const look::LetterEffect effect = part.style.effect;
        if (movesLetters(effect)) {
            // They only keep their place here.
            add(start, shownEnd, hidden);
        } else if (effect != look::LetterEffect::None && hasColors) {
            const QColor usual = colorOf(part.style.color);
            for (qsizetype i = start; i < shownEnd; ++i) {
                QTextCharFormat letterFormat = format;
                letterFormat.setForeground(letterColor(effect, usual, now, i));
                add(i, i + 1, letterFormat);
            }
        } else {
            add(start, shownEnd, format);
        }
        add(shownEnd, end, hidden);
        start = end;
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
    double shownHeight = 0;
    for (QTextLine line = layout->createLine(); line.isValid(); line = layout->createLine()) {
        line.setLineWidth(width());
        line.setPosition({0, y + ui::baselineOf(m_style) - line.ascent()});
        y += ui::lineHeightOf(m_style);
        if (line.textStart() < m_shown) {
            shownHeight = y;
        }
    }
    layout->endLayout();
    layout->setPosition({0, std::min(0.0, height() - shownHeight)});
    return layout;
}

QPointF ChatText::positionOf(qsizetype letter) const
{
    const QTextLine line = m_layout != nullptr ? m_layout->lineForTextPosition(static_cast<int>(letter)) : QTextLine();
    return line.isValid() ? m_layout->position() + QPointF(line.cursorToX(static_cast<int>(letter)), line.y())
                          : QPointF();
}

void ChatText::breakLines()
{
    m_layout = makeLayout(true);
    m_shadowLayout = m_style.textShadows.isEmpty() ? nullptr : makeLayout(false);
    collectMovingLetters();
    m_isNew = true;
    update();
    const bool changes = !m_text.isEmpty() && !isMotionReduced()
        && std::ranges::any_of(m_styles,
                               [](const courtroom::StyledPart &part) { return changesInTime(part.style.effect); });
    if (!changes) {
        m_nextStep.stop();
    } else if (!m_nextStep.isActive()) {
        m_nextStep.start(letterStep);
    }
}

void ChatText::collectMovingLetters()
{
    m_moving.clear();
    qsizetype start = 0;
    for (const courtroom::StyledPart &part : std::as_const(m_styles)) {
        const qsizetype end = std::min(start + part.length, m_shown);
        for (qsizetype i = start; movesLetters(part.style.effect) && i < end;) {
            const qsizetype next = m_layout->nextCursorPosition(static_cast<int>(i));
            const QString letter = m_text.sliced(i, next - i);
            const QTextLine line = m_layout->lineForTextPosition(static_cast<int>(i));
            if (!letter.trimmed().isEmpty() && line.isValid()) {
                const auto single = [&](bool hasColors) {
                    auto layout = std::make_shared<QTextLayout>(letter, m_style.font);
                    layout->setFormats({{.start = 0,
                                         .length = static_cast<int>(letter.size()),
                                         .format = formatOf(part.style, hasColors)}});
                    layout->beginLayout();
                    QTextLine letterLine = layout->createLine();
                    // It has no height before this.
                    letterLine.setLineWidth(width());
                    letterLine.setPosition({0, line.ascent() - letterLine.ascent()});
                    layout->endLayout();
                    return layout;
                };
                m_moving.append({.effect = part.style.effect,
                                 .number = i,
                                 .place = positionOf(i),
                                 .layout = single(true),
                                 .shadowLayout = m_shadowLayout != nullptr ? single(false) : nullptr});
            }
            i = next;
        }
        start += part.length;
    }
}

QSGNode *ChatText::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    auto *node = static_cast<TextNode *>(oldNode); // NOLINT(cppcoreguidelines-pro-type-static-cast-downcast)
    if (node == nullptr || m_isNew) {
        delete node;
        // It owns those that are added to it.
        node = new TextNode;
        addText(*node, m_layout.get(), m_shadowLayout.get(), m_layout != nullptr ? m_layout->position() : QPointF());
        for (const MovingLetter &letter : std::as_const(m_moving)) {
            auto *place = new QSGTransformNode;
            addText(*place, letter.layout.get(), letter.shadowLayout.get(), {});
            node->appendChildNode(place);
            node->letters.append(place);
        }
        m_isNew = false;
    }
    const LetterTime now = time();
    for (qsizetype i = 0; i < m_moving.size(); ++i) {
        const MovingLetter &letter = m_moving.at(i);
        const QPointF place
            = letter.place + (isMotionReduced() ? QPointF() : letterOffset(letter.effect, now, letter.number));
        QMatrix4x4 matrix;
        matrix.translate(static_cast<float>(place.x()), static_cast<float>(place.y()));
        node->letters.at(i)->setMatrix(matrix);
    }
    return node;
}

void ChatText::addText(QSGNode &node, QTextLayout *layout, QTextLayout *shadowLayout, QPointF place) const
{
    const auto add = [this, &node, place](QTextLayout &added, const QColor &color, QPointF offset) {
        QSGTextNode *text = window()->createTextNode();
        text->setRenderType(QSGTextNode::NativeRendering);
        text->setColor(color);
        text->addTextLayout(place + offset, &added);
        node.appendChildNode(text);
    };
    if (shadowLayout != nullptr) {
        // The first shadow in the list lies on top of the others.
        for (const ui::Shadow &shadow : m_style.textShadows | std::views::reverse) {
            add(*shadowLayout, shadow.color, shadow.offset);
        }
    }
    if (layout != nullptr) {
        add(*layout, m_style.color, {});
    }
}

} // namespace ao::app

#include "moc_chattext.cpp"
