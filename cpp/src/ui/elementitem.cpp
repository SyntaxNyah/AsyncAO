#include "ui/elementitem.h"

#include <private/qquickitem_p.h>
#include <utility>

namespace ao::ui {

ElementItem::ElementItem(QQuickItem *parent) : StyledItem(parent)
{
    setFlag(ItemHasContents);
}

void ElementItem::show(const Box &box, QPointF position)
{
    place(box, position);
    setClip(box.style.overflow == Overflow::Scroll);
}

void ElementItem::showOwnBox(const Box &box, QPointF position)
{
    setPosition(position);
    setSize(box.rect.size());
    setPainted({{.box = &box, .image = &m_image, .place = {}, .revision = ++m_ownRevision}}, true);
}

void ElementItem::setPainted(std::vector<Painted> elements, bool usesOwnLetters)
{
    if (usesOwnLetters != m_usesOwnLetters || elements != m_painted) {
        m_painted = std::move(elements);
        m_usesOwnLetters = usesOwnLetters;
        update();
    }
}

void ElementItem::setCulled(bool isCulled)
{
    QQuickItemPrivate::get(this)->setCulled(isCulled);
}

void ElementItem::setInteractive(bool reactsToState, bool isClickable)
{
    setAcceptHoverEvents(reactsToState);
    setAcceptedMouseButtons(isClickable ? Qt::LeftButton : Qt::NoButton);
    if (isClickable) {
        setCursor(Qt::PointingHandCursor);
    }
}

QSGNode *ElementItem::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    // Only this function makes nodes for this item, so the old one is always a LayerNode.
    auto *node = static_cast<LayerNode *>(oldNode);
    if (m_painted.empty()) {
        delete node;
        return nullptr;
    }
    if (node == nullptr) {
        node = new LayerNode;
    }
    node->show(*window(), m_painted, m_usesOwnLetters);
    return node;
}

void ElementItem::setState(State state, bool isOn)
{
    if (m_states.testFlag(state) != isOn) {
        m_states.setFlag(state, isOn);
        Q_EMIT statesChanged(m_states);
    }
}

void ElementItem::hoverEnterEvent(QHoverEvent * /*event*/)
{
    setState(State::Hover, true);
}

void ElementItem::hoverLeaveEvent(QHoverEvent * /*event*/)
{
    setState(State::Hover, false);
}

void ElementItem::mousePressEvent(QMouseEvent * /*event*/)
{
    setState(State::Active, true);
}

void ElementItem::mouseReleaseEvent(QMouseEvent *event)
{
    setState(State::Active, false);
    if (contains(event->position())) {
        Q_EMIT clicked();
    }
}

void ElementItem::mouseUngrabEvent()
{
    setState(State::Active, false);
}

} // namespace ao::ui

#include "moc_elementitem.cpp"
