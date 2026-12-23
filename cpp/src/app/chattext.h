#pragma once

#include "courtroom/messagetext.h"
#include "stage/stage.h"

#include <QFont>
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

    void setFont(const QFont &font);
    void show(const stage::ShownText &text);
    [[nodiscard]] QString text() const { return m_text; }

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;

private:
    void breakLines();

    QFont m_font;
    QString m_text;
    QList<QTextLayout::FormatRange> m_formats;
    Qt::Alignment m_alignment = Qt::AlignLeft;
    // Never changed once the scene has it.
    std::shared_ptr<QTextLayout> m_layout;
};

} // namespace ao::app
