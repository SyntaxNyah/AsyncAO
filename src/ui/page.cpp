// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/page.h"

#include <QAccessibilityHints>
#include <QGuiApplication>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QStyleHints>
#include <QTextOption>

#include <algorithm>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

Page::Page(QQuickItem &item, std::shared_ptr<const Theme> usedTheme, Model values, timing::TimeSource &usedTime)
    : screen(item), theme(std::move(usedTheme)), time(usedTime), pictures(theme->images, theme->moving, item, usedTime),
      model(std::move(values)), rootBox(std::make_unique<Box>())
{
}

void Page::requestFrame() const
{
    if (screen.window() != nullptr) {
        screen.window()->update();
    }
}

Units Page::units() const
{
    return {.fontSize = usualFontSize * zoom,
            .rootFontSize = usualFontSize * zoom,
            .viewport = screen.size(),
            .zoom = zoom,
            .isDark = environment().isDark};
}

MediaEnvironment Page::environment() const
{
    const QStyleHints *hints = QGuiApplication::styleHints();
    return {.viewport = screen.size() / zoom,
            .isDark = hints->colorScheme() == Qt::ColorScheme::Dark,
            .prefersReducedMotion = hints->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion};
}

QString Page::valueOf(const Node &control) const
{
    return model.valueOf(control.element->attributes.value(u"bind"_s));
}

Node *Page::partOf(const Node &node, QStringView generatedBox) const
{
    const auto part
        = std::ranges::find(node.box->children, generatedBox, [](const auto &child) { return child->generatedBox; });
    return part != node.box->children.end() ? nodes.find(part->get()) : nullptr;
}

void Page::setText(Box &paragraph, const QString &text)
{
    if (paragraph.fullText == text) {
        return;
    }
    paragraph.fullText = text;
    paragraph.text->setText(text);
    forgetLayout(paragraph);
    needsLayout = true;
    screen.polish();
}

QString shownText(const Element &text, const ComputedStyle &style)
{
    if (style.spaces == Spaces::Collapse) {
        return text.text;
    }
    // A text layout only breaks at this character.
    QString written = QString(text.asWritten).remove(u'\r');
    if (style.spaces == Spaces::PreserveLines) {
        static const QRegularExpression aroundBreak(u"[ \t\f]*\n[ \t\f]*"_s);
        static const QRegularExpression spaces(u"[ \t\f]+"_s);
        written.replace(aroundBreak, u"\n"_s).replace(spaces, u" "_s);
    }
    return written.replace(u'\n', QChar::LineSeparator);
}

std::unique_ptr<Box> makeTextBox(const QString &text, const ComputedStyle &style)
{
    auto box = std::make_unique<Box>();
    box->fullText = text;
    box->text = std::make_unique<QTextLayout>(text, style.font);
    box->text->setTextOption(textOption(style));
    // Without this, Qt shapes the letters again for drawing.
    box->text->setCacheEnabled(true);
    return box;
}

QString generatedTextOf(const Node &node)
{
    if (node.box->generatedBox == placeholderBox) {
        return node.element->attributes.value(u"placeholder"_s);
    }
    return node.box->style.content.value_or(QString());
}

} // namespace ao::ui
