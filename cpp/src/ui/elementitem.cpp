#include "ui/elementitem.h"

#include "ui/picturenode.h"

#include <QWheelEvent>

#include <private/qquickitem_p.h>
#include <utility>

namespace ao::ui {

namespace {

// Made on the GUI thread, because the render thread can only look for it.
void prepareTextures(QQuickWindow *window)
{
    if (window != nullptr) {
        PictureTextures::of(*window);
    }
}

} // namespace

ElementItem::ElementItem(QQuickItem *parent) : StyledItem(parent)
{
    setFlag(ItemHasContents);
    // An item made with a parent gets no scene change for the window that it is in from the start.
    prepareTextures(window());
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
    setPainted({{.box = &box, .image = &m_image, .place = {}, .revision = ++m_ownRevision, .pictures = m_pictures}},
               true);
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
    setActiveFocusOnTab(isClickable);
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

void ElementItem::mousePressEvent(QMouseEvent *event)
{
    forceActiveFocus(Qt::MouseFocusReason);
    setState(State::Active, true);
    if (m_tracksPointer) {
        Q_EMIT pointerMoved(event->scenePosition());
    }
}

void ElementItem::mouseMoveEvent(QMouseEvent *event)
{
    if (m_tracksPointer) {
        Q_EMIT pointerMoved(event->scenePosition());
    }
}

void ElementItem::wheelEvent(QWheelEvent *event)
{
    if (!m_takesScrolling) {
        event->ignore();
        return;
    }
    Q_EMIT scrolled(-event->angleDelta().y() / static_cast<double>(QWheelEvent::DefaultDeltasPerStep));
    event->accept();
}

void ElementItem::mouseReleaseEvent(QMouseEvent *event)
{
    setState(State::Active, false);
    if (contains(event->position())) {
        Q_EMIT clicked();
    }
}

// What a mouse can click, the keyboard can as well.
void ElementItem::keyPressEvent(QKeyEvent *event)
{
    const bool isClick
        = event->key() == Qt::Key_Space || event->key() == Qt::Key_Return || event->key() == Qt::Key_Enter;
    if (!isClick || !activeFocusOnTab()) {
        event->ignore();
    } else if (!event->isAutoRepeat()) {
        Q_EMIT clicked();
    }
}

void ElementItem::itemChange(ItemChange change, const ItemChangeData &value)
{
    if (change == ItemSceneChange) {
        prepareTextures(window());
    }
    if (change == ItemActiveFocusHasChanged && activeFocusOnTab()) {
        setState(State::Focus, hasActiveFocus());
    }
    StyledItem::itemChange(change, value);
}

void ElementItem::mouseUngrabEvent()
{
    setState(State::Active, false);
}

} // namespace ao::ui

#include "moc_elementitem.cpp"
