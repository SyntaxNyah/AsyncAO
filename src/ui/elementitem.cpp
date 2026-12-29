// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/elementitem.h"

#include "ui/picturenode.h"

#include <QGuiApplication>
#include <QStyleHints>
#include <QWheelEvent>

#include <algorithm>
#include <private/qquickitem_p.h>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Made on the GUI thread, because the render thread can only look for it.
void prepareTextures(QQuickWindow *window)
{
    if (window != nullptr) {
        PictureTextures::of(*window);
    }
}

} // namespace

QPointF scrollLinesOf(const QWheelEvent &event)
{
    // Windows has a negative number for a whole page.
    constexpr int usualLines = 3;
    const int wanted = QGuiApplication::styleHints()->wheelScrollLines();
    const int linesPerStep = wanted < 0 ? usualLines : wanted;
    const QPointF lines
        = -QPointF(event.angleDelta()) * linesPerStep / static_cast<double>(QWheelEvent::DefaultDeltasPerStep);
    const bool isTurned = event.modifiers().testFlag(Qt::ShiftModifier) && lines.x() == 0;
    return isTurned ? lines.transposed() : lines;
}

ElementItem::ElementItem(QQuickItem *parent) : StyledItem(parent)
{
    setFlag(ItemHasContents);
    // An item made with a parent gets no scene change for the window that it is in from the start.
    prepareTextures(window());
}

void ElementItem::show(const Box &box, const QRectF &drawn)
{
    place(box, drawn);
    setClip(box.cutsOff);
    m_parts = box.fragments;
    const bool selectsText = box.style.selectsText && box.generatedBox.isEmpty();
    const bool hasText
        = selectsText && std::ranges::any_of(box.children, [](const auto &child) { return child->text != nullptr; });
    if (m_takesPointer != box.style.takesPointer || m_cursor != box.style.cursor || m_selectsText != selectsText
        || m_hasText != hasText) {
        m_takesPointer = box.style.takesPointer;
        m_cursor = box.style.cursor;
        m_selectsText = selectsText;
        m_hasText = hasText;
        applyPointer();
    }
}

bool ElementItem::contains(const QPointF &point) const
{
    const auto isThere = [&point](const QRectF &part) { return part.contains(point); };
    return m_parts.isEmpty() ? QQuickItem::contains(point) : std::ranges::any_of(m_parts, isThere);
}

void ElementItem::showOwnBox(const Box &box, QPointF position)
{
    setPosition(position);
    setSize(box.rect.size());
    setPainted({{.box = &box,
                 .image = &m_image,
                 .place = {},
                 .size = box.rect.size(),
                 .revision = ++m_ownRevision,
                 .pictures = m_pictures}},
               true);
}

void ElementItem::showLetters(const Box &box)
{
    std::vector<Painted> elements;
    const auto add = [&elements](const auto &addInside, const Box &of, QPointF place) -> void {
        elements.push_back({.box = &of,
                            .place = place,
                            .size = of.rect.size(),
                            .revision = 0,
                            .pictures = nullptr,
                            .isTextOnly = true});
        for (const auto &child : of.children) {
            if (!child->text) {
                addInside(addInside, *child, place + child->rect.topLeft());
            }
        }
    };
    add(add, box, {});
    setSize(box.rect.size());
    m_painted.clear();
    setPainted(std::move(elements), true);
}

void ElementItem::setPainted(std::vector<Painted> elements, bool usesOwnLetters)
{
    if (usesOwnLetters != m_usesOwnLetters || elements != m_painted) {
        m_painted = std::move(elements);
        m_usesOwnLetters = usesOwnLetters;
        update();
    }
}

void ElementItem::updateMovingPicture(const QHash<QString, QImage> &pictures)
{
    if (!m_imageName.isEmpty()) {
        m_image = pictures.value(m_imageName);
    }
}

bool ElementItem::isSeen() const
{
    for (const QQuickItem *item = this; item != nullptr; item = item->parentItem()) {
        // NOLINTNEXTLINE(cppcoreguidelines-pro-type-const-cast): the private data has no const form.
        if (item->opacity() <= 0 || QQuickItemPrivate::get(const_cast<QQuickItem *>(item))->culled) {
            return false;
        }
    }
    return isVisible();
}

// Changes with every frame of a moving picture that is drawn here; 0 when there is none.
std::size_t ElementItem::framesOf(const QHash<QString, images::Animation> &moving) const
{
    std::size_t frames = 0;
    const auto add = [&](const QString &name) {
        if (moving.contains(name)) {
            frames = qHashMulti(frames, m_pictures->value(name).cacheKey());
        }
    };
    for (const Painted &element : m_painted) {
        const ComputedStyle &style = element.box->style;
        if (!style.isVisible || m_pictures == nullptr) {
            continue;
        }
        if (element.box->element != nullptr) {
            const QString source = element.box->element->attributes.value(u"src"_s);
            if (moving.contains(source) && element.image != nullptr) {
                frames = qHashMulti(frames, element.image->cacheKey());
            }
        }
        for (const BackgroundImage &image : style.backgroundLayers.images + style.mask.images) {
            add(image.picture);
        }
        add(style.borderImage.picture);
    }
    return frames;
}

void ElementItem::redrawForNewFrames(const QHash<QString, images::Animation> &moving)
{
    const std::size_t frames = framesOf(moving);
    if (frames != m_drawnFrames && isSeen()) {
        m_drawnFrames = frames;
        update();
    }
}

void ElementItem::setCulled(bool isCulled)
{
    if (QQuickItemPrivate::get(this)->culled != isCulled) {
        QQuickItemPrivate::get(this)->setCulled(isCulled);
    }
}

void ElementItem::setInteractive(bool reactsToState, bool isClickable)
{
    m_reactsToState = reactsToState;
    m_isClickable = isClickable;
    setActiveFocusOnTab(isClickable);
    applyPointer();
}

void ElementItem::setRightClickable(bool isRightClickable)
{
    if (m_isRightClickable != isRightClickable) {
        m_isRightClickable = isRightClickable;
        applyPointer();
    }
}

void ElementItem::setDraggable(bool isDraggable)
{
    if (m_isDraggable != isDraggable) {
        m_isDraggable = isDraggable;
        applyPointer();
    }
}

void ElementItem::setMovable(bool isMovable)
{
    m_isMovable = isMovable;
    applyPointer();
}

void ElementItem::setTracksPointer(bool tracks)
{
    m_tracksPointer = tracks;
    applyPointer();
}

void ElementItem::applyPointer()
{
    const bool isPressable
        = m_takesPointer && (m_isClickable || m_isDraggable || m_isMovable || m_tracksPointer || m_selectsText);
    setAcceptHoverEvents(m_takesPointer && m_reactsToState);
    Qt::MouseButtons buttons;
    buttons.setFlag(Qt::LeftButton, isPressable);
    buttons.setFlag(Qt::RightButton, m_takesPointer && m_isRightClickable);
    setAcceptedMouseButtons(buttons);
    if (!m_takesPointer) {
        setUnderMouse(false);
    }
    if (m_takesPointer && m_cursor) {
        setCursor(*m_cursor);
    } else if (selectsText() && m_hasText) {
        setCursor(Qt::IBeamCursor);
    } else {
        unsetCursor();
    }
}

// A link or a button around the text takes the mouse, not the text.
bool ElementItem::isInsideOfButton() const
{
    for (const QQuickItem *item = parentItem(); item != nullptr; item = item->parentItem()) {
        const auto *around = qobject_cast<const ElementItem *>(item);
        if (around == nullptr || !around->m_selectsText) {
            return false;
        }
        if (!around->selectsText()) {
            return true;
        }
    }
    return false;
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

void ElementItem::setFocus(bool isOn, bool isVisible)
{
    const States wanted
        = isOn ? (isVisible ? States(State::Focus | State::FocusVisible) : States(State::Focus)) : States();
    const States others = m_states & ~States(State::Focus | State::FocusVisible);
    if (m_states != (others | wanted)) {
        m_states = others | wanted;
        Q_EMIT statesChanged(m_states);
    }
}

void ElementItem::hoverEnterEvent(QHoverEvent * /*event*/)
{
    setUnderMouse(true);
}

void ElementItem::hoverLeaveEvent(QHoverEvent * /*event*/)
{
    setUnderMouse(false);
}

void ElementItem::setUnderMouse(bool isUnder)
{
    if (std::exchange(m_hasMouse, isUnder) != isUnder) {
        Q_EMIT underMouseChanged();
    }
}

void ElementItem::takeFocus()
{
    if (m_takesFocus) {
        m_isClickedOn = true;
        forceActiveFocus(Qt::MouseFocusReason);
        m_isClickedOn = false;
    }
}

void ElementItem::click()
{
    if (isEnabled()) {
        takeFocus();
        Q_EMIT clicked();
    }
}

void ElementItem::mousePressEvent(QMouseEvent *event)
{
    if (event->button() == Qt::RightButton) {
        return;
    }
    if (selectsText() && isInsideOfButton()) {
        event->ignore();
        return;
    }
    m_isSecondClick = false;
    m_pressedAt = event->globalPosition();
    m_scenePressedAt = event->scenePosition();
    if (m_isClickable) {
        takeFocus();
    }
    setState(State::Active, true);
    if (m_tracksPointer || selectsText()) {
        Q_EMIT pointerPressed(event->scenePosition());
        Q_EMIT pointerMoved(event->scenePosition());
    }
}

void ElementItem::mouseMoveEvent(QMouseEvent *event)
{
    if (!event->buttons().testFlag(Qt::LeftButton)) {
        return;
    }
    if (m_isMovable) {
        const QPointF distance = event->scenePosition() - m_scenePressedAt;
        m_isMoving = m_isMoving || distance.manhattanLength() >= QGuiApplication::styleHints()->startDragDistance();
        if (m_isMoving) {
            Q_EMIT moved(distance);
        }
        return;
    }
    // Further than a hand slips while it clicks.
    constexpr double pullDistance = 16;
    const QRectF near = boundingRect().adjusted(-pullDistance, -pullDistance, pullDistance, pullDistance);
    if (m_isDraggable && !near.contains(event->position())) {
        Q_EMIT pulledAway(m_pressedAt, event->globalPosition());
        return;
    }
    if (m_tracksPointer || selectsText()) {
        Q_EMIT pointerMoved(event->scenePosition());
    }
}

void ElementItem::wheelEvent(QWheelEvent *event)
{
    if (const int turned = -event->angleDelta().y(); m_takesSteps && turned != 0) {
        const bool turnsBack = (turned > 0) != (m_partOfStep > 0);
        m_partOfStep = turnsBack ? turned : m_partOfStep + turned;
        if (const int steps = m_partOfStep / QWheelEvent::DefaultDeltasPerStep; steps != 0) {
            m_partOfStep %= QWheelEvent::DefaultDeltasPerStep;
            Q_EMIT stepped(steps);
        }
        return;
    }
    const QPointF lines = scrollLinesOf(*event);
    const bool isUsed = (lines.y() != 0 && m_scrolling.testFlag(Qt::Vertical))
        || (lines.x() != 0 && m_scrolling.testFlag(Qt::Horizontal));
    event->setAccepted(isUsed);
    if (isUsed) {
        Q_EMIT scrolled(lines);
    }
}

void ElementItem::mouseReleaseEvent(QMouseEvent *event)
{
    if (event->button() == Qt::RightButton) {
        if (contains(event->position())) {
            Q_EMIT rightClicked(event->scenePosition());
        }
        return;
    }
    setState(State::Active, false);
    if (std::exchange(m_isMoving, false)) {
        Q_EMIT moveEnded();
        return;
    }
    if (!contains(event->position())) {
        return;
    }
    if (std::exchange(m_isSecondClick, false) && m_isDoubleClickable) {
        Q_EMIT doubleClicked();
    } else {
        Q_EMIT clicked();
    }
}

// Comes after the second press.
void ElementItem::mouseDoubleClickEvent(QMouseEvent *event)
{
    m_isSecondClick = event->button() == Qt::LeftButton;
    if (m_isSecondClick && selectsText()) {
        Q_EMIT textDoubleClicked(event->scenePosition());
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
        setFocus(hasActiveFocus(), !m_isClickedOn);
    }
    StyledItem::itemChange(change, value);
}

void ElementItem::mouseUngrabEvent()
{
    setState(State::Active, false);
    if (std::exchange(m_isMoving, false)) {
        Q_EMIT moveEnded();
    }
}

} // namespace ao::ui

#include "moc_elementitem.cpp"
