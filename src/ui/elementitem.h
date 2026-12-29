// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "ui/layernode.h"
#include "ui/styleditem.h"

#include <QImage>

#include <optional>
#include <vector>

namespace ao::ui {

// How many lines the turned wheel scrolls, positive for right and down. Shift turns down into right.
[[nodiscard]] QPointF scrollLinesOf(const QWheelEvent &event);

// Gives one element its place on screen and its input. It draws nothing until it is told what, which can be many
// elements inside it at once.
class ElementItem : public StyledItem
{
    Q_OBJECT

public:
    explicit ElementItem(QQuickItem *parent = nullptr);

    // Drawn at this place in its parent.
    void show(const Box &box, const QRectF &drawn);
    // Draws only this one element, without its transform and opacity.
    void showOwnBox(const Box &box, QPointF position);
    // The letters of the element and of everything inside it, counted from its corner.
    void showLetters(const Box &box);
    // An inline element on several lines is only where its parts are.
    [[nodiscard]] bool contains(const QPointF &point) const override;

    // What to draw, from the farthest to the nearest.
    void setPainted(std::vector<Painted> elements, bool usesOwnLetters);
    // The picture of an <img>, by its name in the theme.
    void setImage(const QString &name, const QImage &image)
    {
        m_imageName = name;
        m_image = image;
    }
    [[nodiscard]] const QImage &image() const { return m_image; }
    // The theme's pictures by name, for backgrounds; they have to outlive the item.
    void setPictures(const QHash<QString, QImage> *pictures) { m_pictures = pictures; }
    [[nodiscard]] const QHash<QString, QImage> *pictures() const { return m_pictures; }
    // Takes the picture's frame of this moment.
    void updateMovingPicture(const QHash<QString, QImage> &pictures);
    // Draws again if it is seen and one of the moving pictures that it draws has another frame than last time.
    void redrawForNewFrames(const QHash<QString, images::Animation> &moving);
    // Out of view, neither it nor anything inside it is drawn.
    void setCulled(bool isCulled);
    void setInteractive(bool reactsToState, bool isClickable);
    // Whether the second of two quick clicks is a double click instead of a click.
    void setDoubleClickable(bool isDoubleClickable) { m_isDoubleClickable = isDoubleClickable; }
    void setRightClickable(bool isRightClickable);
    void setState(State state, bool isOn);
    // The mouse is on it, and not on an item inside it that reacts as well.
    [[nodiscard]] bool hasMouse() const { return m_hasMouse; }
    [[nodiscard]] bool reactsToState() const { return m_reactsToState; }
    // Tells where the mouse is, while a button is down on it.
    void setTracksPointer(bool tracks);
    // Its text can be marked, and the mouse does nothing else with it.
    [[nodiscard]] bool selectsText() const
    {
        return m_selectsText && m_takesPointer && !m_isClickable && !m_isDraggable && !m_isMovable && !m_tracksPointer;
    }
    // The left button is down on it.
    [[nodiscard]] bool isPressed() const { return m_states.testFlag(State::Active); }
    // Whether a click gives it the keyboard.
    void setTakesFocus(bool takes) { m_takesFocus = takes; }
    // The mouse can put it somewhere else. Then it is not clicked.
    void setMovable(bool isMovable);
    // Tells when the mouse takes it away.
    void setDraggable(bool isDraggable);
    // Does the same as a click with the mouse.
    void click();
    // Takes scrolling in these directions for itself instead of passing it on.
    void setTakesScrolling(Qt::Orientations directions) { m_scrolling = directions; }
    // The same for going through a list: tells the steps of the wheel instead.
    void setTakesSteps(bool takes) { m_takesSteps = takes; }
    // Both at once, for one change of states. Focus from the keyboard shows, focus from the mouse only on text.
    void setFocus(bool isOn, bool isVisible);

Q_SIGNALS:
    void statesChanged(ao::ui::States states);
    void underMouseChanged();
    // The mouse went away from it with the button down. Where it was pressed and where it is, both on the desktop.
    void pulledAway(QPointF start, QPointF pointer);
    // The mouse moves it: how far from where it was, on the screen. Then it lets go.
    void moved(QPointF distance);
    void moveEnded();
    void clicked();
    void doubleClicked();
    void rightClicked(QPointF scenePosition);
    // Both in the coordinates of the screen. The first is followed by the second.
    void pointerPressed(QPointF position);
    void pointerMoved(QPointF position);
    void textDoubleClicked(QPointF position);
    // As scrollLinesOf() counts them.
    void scrolled(QPointF lines);
    // How many steps down, less than 0 for up.
    void stepped(int steps);

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void hoverEnterEvent(QHoverEvent *event) override;
    void hoverLeaveEvent(QHoverEvent *event) override;
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void mouseDoubleClickEvent(QMouseEvent *event) override;
    void wheelEvent(QWheelEvent *event) override;
    void mouseUngrabEvent() override;
    void keyPressEvent(QKeyEvent *event) override;
    void itemChange(ItemChange change, const ItemChangeData &value) override;

private:
    [[nodiscard]] bool isSeen() const;
    [[nodiscard]] std::size_t framesOf(const QHash<QString, images::Animation> &moving) const;

    void applyPointer();
    [[nodiscard]] bool isInsideOfButton() const;
    void takeFocus();
    void setUnderMouse(bool isUnder);
    std::vector<Painted> m_painted;
    std::size_t m_drawnFrames = 0;
    QString m_imageName;
    int m_ownRevision = 0;
    QImage m_image;
    const QHash<QString, QImage> *m_pictures = nullptr;
    States m_states;
    // The system's letters have edges for one background, so captured or turned text is drawn without them.
    bool m_usesOwnLetters = false;
    bool m_tracksPointer = false;
    bool m_isDraggable = false;
    bool m_isMovable = false;
    bool m_isMoving = false;
    QPointF m_scenePressedAt;
    QPointF m_pressedAt;
    bool m_takesFocus = true;
    Qt::Orientations m_scrolling;
    bool m_takesSteps = false;
    // What a finer wheel or a touchpad has done of the next step.
    int m_partOfStep = 0;
    QList<QRectF> m_parts;
    bool m_isClickedOn = false;
    bool m_hasMouse = false;
    // What the element does, and what its style says about the pointer.
    bool m_reactsToState = false;
    bool m_isClickable = false;
    bool m_isDoubleClickable = false;
    bool m_isRightClickable = false;
    // The button is down for the second time.
    bool m_isSecondClick = false;
    bool m_takesPointer = true;
    std::optional<Qt::CursorShape> m_cursor;
    bool m_selectsText = false;
    bool m_hasText = false;
};

} // namespace ao::ui
