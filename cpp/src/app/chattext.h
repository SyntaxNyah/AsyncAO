#pragma once

#include "courtroom/messagetext.h"
#include "stage/stage.h"
#include "ui/embeddeditem.h"

#include <QColor>
#include <QFont>
#include <QHash>
#include <QList>
#include <QQuickItem>
#include <QTextLayout>

namespace ao::app {

// The color as a value for CSS: the theme's variable for it, or an exact one.
[[nodiscard]] QString colorInTheme(const courtroom::LetterColor &color);

// The text inside a chatbox, as much of it as has appeared. Text that does not fit moves up.
class ChatText : public ui::EmbeddedItem
{
    Q_OBJECT

public:
    explicit ChatText(QQuickItem *parent = nullptr);

    void followStyle(const ui::ComputedStyle &style) override;
    void show(const stage::ShownText &text);
    [[nodiscard]] QString text() const { return m_text; }

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;

private:
    [[nodiscard]] QColor colorOf(const courtroom::LetterColor &color) const;
    void breakLines();
    [[nodiscard]] std::shared_ptr<QTextLayout> makeLayout(bool hasColors) const;

    ui::ComputedStyle m_style;
    QString m_text;
    QList<courtroom::StyledPart> m_styles;
    Qt::Alignment m_alignment = Qt::AlignLeft;
    // Never changed once the scene has them. The second is in one color, for shadows.
    std::shared_ptr<QTextLayout> m_layout;
    std::shared_ptr<QTextLayout> m_shadowLayout;
};

} // namespace ao::app
