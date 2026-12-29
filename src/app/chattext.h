// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/lettermotion.h"
#include "courtroom/messagetext.h"
#include "stage/stage.h"
#include "timing/timesource.h"
#include "ui/embeddeditem.h"

#include <QColor>
#include <QFont>
#include <QHash>
#include <QList>
#include <QQuickItem>
#include <QTextLayout>

#include <optional>

namespace ao::app {

// What the theme calls a color, empty for one that it does not decide on.
[[nodiscard]] QString variableOf(ao2::TextColor color);
// The color as a value for CSS: the theme's variable for it, or an exact one.
[[nodiscard]] QString colorInTheme(const courtroom::LetterColor &color);

// The names in the theme are those of the protocol. AO2-Client sends none after grey.
[[nodiscard]] QString nameOf(ao2::TextColor color);
[[nodiscard]] std::optional<ao2::TextColor> textColorNamed(const QString &name);

// The text inside a chatbox, as much of it as has appeared. Text that does not fit moves up.
class ChatText : public ui::EmbeddedItem
{
    Q_OBJECT

public:
    explicit ChatText(QQuickItem *parent = nullptr, timing::TimeSource &time = timing::TimeSource::ofComputer());

    void applyStyle(const ui::ComputedStyle &style) override;
    void show(const stage::ShownText &text);
    // The part of the text that has appeared so far.
    [[nodiscard]] QString text() const { return m_text.first(m_shown); }
    // Where a letter is, also one that has not appeared yet.
    [[nodiscard]] QPointF positionOf(qsizetype letter) const;

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void itemChange(ItemChange change, const ItemChangeData &data) override;

private:
    // It stands by itself, so that it can move without the others.
    struct MovingLetter
    {
        look::LetterEffect effect = look::LetterEffect::None;
        qsizetype number = 0;
        QPointF place;
        std::shared_ptr<QTextLayout> layout;
        std::shared_ptr<QTextLayout> shadowLayout;
    };

    [[nodiscard]] QColor colorOf(const courtroom::LetterColor &color) const;
    void breakLines();
    [[nodiscard]] std::shared_ptr<QTextLayout> makeLayout(bool hasColors) const;
    [[nodiscard]] QTextCharFormat formatOf(const courtroom::LetterStyle &style, bool hasColors) const;
    void collectMovingLetters();
    [[nodiscard]] LetterTime time() const;
    void moveLetters();
    void addText(QSGNode &node, QTextLayout *layout, QTextLayout *shadowLayout, QPointF place) const;

    ui::ComputedStyle m_style;
    // The whole message, so that a word starts on the line that has room for all of it.
    QString m_text;
    qsizetype m_shown = 0;
    QList<courtroom::StyledPart> m_styles;
    Qt::Alignment m_alignment = Qt::AlignLeft;
    // Never changed once the scene has them. The second is in one color, for shadows.
    std::shared_ptr<QTextLayout> m_layout;
    std::shared_ptr<QTextLayout> m_shadowLayout;
    QList<MovingLetter> m_moving;
    // Until the scene has the text as it is now.
    bool m_isNew = true;
    timing::TimeSource &m_time;
    timing::Clock::time_point m_start;
    timing::Alarm m_nextStep{m_time, this};
};

} // namespace ao::app
