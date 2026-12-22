#pragma once

#include "ui/layout.h"

#include <QImage>
#include <QQuickItem>

namespace ao::ui {

class MatrixTransform;

// Draws one element: its box, its picture and its text. Child elements are items of their own.
class ElementItem : public QQuickItem
{
    Q_OBJECT

public:
    explicit ElementItem(QQuickItem *parent = nullptr);

    // Takes over place, size and look; draws again only what looks different.
    void show(const Box &box, QPointF offset);
    void setImage(const QImage &image);
    void setInteractive(bool reactsToState, bool isClickable);

Q_SIGNALS:
    void statesChanged(ao::ui::States states);
    void clicked();

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void hoverEnterEvent(QHoverEvent *event) override;
    void hoverLeaveEvent(QHoverEvent *event) override;
    void mousePressEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void mouseUngrabEvent() override;

private:
    void setState(State state, bool isOn);

    const Box *m_box = nullptr;
    ComputedStyle m_drawnStyle;
    QImage m_image;
    MatrixTransform *m_transform = nullptr;
    States m_states;
    bool m_boxChanged = true;
    bool m_textChanged = true;
    bool m_imageChanged = false;
    bool m_isTurned = false;
};

} // namespace ao::ui
