// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/page.h"
#include "ui/request.h"

#include <QObject>
#include <QRectF>

#include <optional>

namespace ao::ui {

class ClickCatcher;
class TextEditor;

[[nodiscard]] bool isControl(const Element &element);
[[nodiscard]] bool isOption(const Element &element);
// A slider.
[[nodiscard]] bool isRange(const Element &element);
[[nodiscard]] bool isTextArea(const Element &element);
// A <label> without a control inside is a text like any other.
[[nodiscard]] bool isLabel(const Element &element);
// The size that the control in this element has by itself. Not valid for other elements.
[[nodiscard]] QSizeF controlSizeOf(const Node &node);

// What the player does with the controls of a page: clicking, writing, picking from lists and moving sliders.
class PageControls : public QObject
{
    Q_OBJECT

public:
    explicit PageControls(Page &page) : m_page(page) { }

    // For every element. Those that are no control can still have an on-click.
    void add(Node &node);
    void addThumb(Node &slider, Node &thumb);

    void setValue(const QString &name, const QString &value);
    // Makes the control look like its value in the model.
    void showValue(Node &node);
    void showValues();
    // Without waiting for the next frame, as the player can go on typing before that.
    void showTexts();

    // In the <input> that is bound to this. Without a length, the cursor goes there.
    void selectText(const QString &name, qsizetype start, qsizetype length);

    // Puts the thumbs of sliders and the placeholders of fields where they belong.
    void placeParts();
    // The lists of controls, and the elements with next-to="…".
    void placeOverlays();
    void closeList();
    // For a key that the control with the keyboard uses; false for any other.
    [[nodiscard]] bool useKey(int key);

    // To be called before these are deleted.
    void forget(const NodeSet &gone);

Q_SIGNALS:
    // The text of an element's on-click, on-double-click, on-right-click or on-submit.
    void actionRequested(const Request &request);
    void soundWanted(const QString &name);
    // The mouse pulls at an element with resize="…". Without a value it is the theme's own again.
    void variableEdited(const QString &name, const QString &value);
    // The mouse takes an element with this drag= away.
    void pulledAway(const QString &name, QPointF start, QPointF pointer);
    // The player changed what a control is bound to.
    void valueEdited(const QString &name, const Argument &value);
    // The mouse has put an element with move="…" there.
    void moved(const ao::ui::Argument &name, QPointF percent);
    void textSelected(const QString &name, qsizetype start, qsizetype length);
    // Sent before the Tab key moves the focus to the next control.
    void tabPressed(QKeyEvent *event);

private:
    // Clicks the control inside, as in browsers.
    void clickLabel(const Node &label);
    void addEditor(Node &node, TextEditor &editor);
    void addTextField(Node &node, bool isPassword);
    void addTextArea(Node &node);
    void addSlider(Node &node);
    // What the player has typed.
    void write(const Node &editor);
    // With the other controls.
    void choose(const Node &control, const Argument &value);
    void pick(const Node &select, const Element &option);
    void edit(const Node &node, const Argument &value);
    void showColors(const Node &field) const;
    void showLabel(Node &select);
    void toggleList(Node &select);
    void pickOption(const Node &select, qsizetype index);
    [[nodiscard]] bool pickByKey(const Node &select, int key);
    [[nodiscard]] bool slideByKey(const Node &slider, int key);
    void addMovable(Node &node);
    void addGrip(Node &node);
    void slideTo(Node &slider, QPointF position);
    // Brings the picked option into view, at once for a list that was just opened.
    void revealPicked(const Node &select, bool atOnce);
    [[nodiscard]] Node *listOf(const Node &select) const;
    void placeList(const Node &list) const;
    void placeBesideElement(const Node &node) const;
    // Of the element that is shown with this id, on the screen.
    [[nodiscard]] std::optional<QRectF> areaOf(const QString &id) const;

    Page &m_page;
    // The one whose list is open.
    Node *m_openSelect = nullptr;
    ClickCatcher *m_catcher = nullptr;
    // A list was just opened and shows the picked option once it has its size.
    bool m_showsPicked = false;
};

} // namespace ao::ui
