#pragma once

#include "courtroom/messagetext.h"
#include "stage/stage.h"
#include "ui/screen.h"

#include <QColor>
#include <QFont>
#include <QHash>
#include <QList>
#include <QQuickItem>
#include <QTextLayout>

namespace ao::app {

// The text inside a chatbox, as much of it as has appeared. Text that does not fit moves up.
class ChatText : public QQuickItem
{
    Q_OBJECT

public:
    explicit ChatText(QQuickItem *parent = nullptr);

    // Writes as the theme says for this element.
    void followTheme(const ui::Screen &screen, const QString &id);
    void show(const stage::ShownText &text);
    [[nodiscard]] QString text() const { return m_text; }

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;

private:
    [[nodiscard]] QColor colorOf(const courtroom::LetterColor &color) const;
    void applyStyles();
    void breakLines();

    QFont m_font;
    QColor m_color;
    QHash<ao2::TextColor, QColor> m_colors;
    QString m_text;
    QList<courtroom::StyledPart> m_styles;
    QList<QTextLayout::FormatRange> m_formats;
    Qt::Alignment m_alignment = Qt::AlignLeft;
    // Never changed once the scene has it.
    std::shared_ptr<QTextLayout> m_layout;
};

} // namespace ao::app
