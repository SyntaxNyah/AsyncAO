#pragma once

#include "ui/layernode.h"
#include "ui/styleditem.h"

#include <QImage>

#include <vector>

namespace ao::ui {

// Gives one element its place on screen and its input. It draws nothing until it is told what, which can be many
// elements inside it at once.
class ElementItem : public StyledItem
{
    Q_OBJECT

public:
    explicit ElementItem(QQuickItem *parent = nullptr);

    void show(const Box &box, QPointF position);
    // Draws only this one element, without its transform and opacity.
    void showOwnBox(const Box &box, QPointF position);

    // What to draw, from the farthest to the nearest.
    void setPainted(std::vector<Painted> elements, bool usesOwnLetters);
    void setImage(const QImage &image) { m_image = image; }
    [[nodiscard]] const QImage &image() const { return m_image; }
    // Out of view, neither it nor anything inside it is drawn.
    void setCulled(bool isCulled);
    void setInteractive(bool reactsToState, bool isClickable);
    void setState(State state, bool isOn);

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
    void keyPressEvent(QKeyEvent *event) override;
    void itemChange(ItemChange change, const ItemChangeData &value) override;

private:
    std::vector<Painted> m_painted;
    int m_ownRevision = 0;
    QImage m_image;
    States m_states;
    // The system's letters have edges for one background, so captured or turned text is drawn without them.
    bool m_usesOwnLetters = false;
};

} // namespace ao::ui
