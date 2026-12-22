#pragma once

#include "ui/styleditem.h"

#include <QImage>

namespace ao::ui {

// Draws one element: its box, its picture and its text. Child elements are items of their own.
class ElementItem : public StyledItem
{
    Q_OBJECT

public:
    explicit ElementItem(QQuickItem *parent = nullptr);

    // Takes over place, size and look; draws again only what looks different.
    void show(const Box &box, QPointF position);
    // Draws the element's box and text as they are without its transform and opacity.
    void showOwnBox(const Box &box, QPointF position);
    void setImage(const QImage &image);
    // The system's letters have edges for one background, so captured text is drawn without them.
    void setCaptured(bool isCaptured);
    // Out of view, neither it nor anything inside it is drawn, and its changes wait until it is back.
    void setCulled(bool isCulled);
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
    void updateLook(const Box &box);
    void setState(State state, bool isOn);

    const Box *m_box = nullptr;
    ComputedStyle m_drawnStyle;
    QSizeF m_drawnSize;
    std::size_t m_drawnText = 0;
    QImage m_image;
    States m_states;
    bool m_boxChanged = true;
    bool m_textChanged = true;
    bool m_imageChanged = false;
    bool m_isCaptured = false;
    bool m_isCulled = false;
    bool m_usesOwnLetters = false;
};

} // namespace ao::ui
