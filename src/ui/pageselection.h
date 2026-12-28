// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/page.h"

#include <QObject>

#include <optional>
#include <utility>
#include <vector>

namespace ao::ui {

// The text that the mouse marks on a page, where the style says "user-select: text". It stays inside the outermost
// element that says so.
class PageSelection : public QObject
{
    Q_OBJECT

public:
    explicit PageSelection(Page &page) : m_page(page) { }
    ~PageSelection() override = default;
    Q_DISABLE_COPY_MOVE(PageSelection)

    void connectNode(Node &node);
    // After elements or texts came or went.
    void update();
    // Scrolls while the mouse is held outside of what scrolls. True while it does.
    [[nodiscard]] bool advance(ScreenTime time);
    // The nodes whose text looks different since the last call.
    [[nodiscard]] std::vector<Node *> takeChanged() { return std::exchange(m_changed, {}); }

    [[nodiscard]] bool isEmpty() const;
    [[nodiscard]] QString text() const;
    void clear();

    // To be called before these are deleted.
    void forget(const NodeSet &gone);

protected:
    // A press anywhere in the window ends the selection.
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    struct TextPosition
    {
        // Only compared with the texts that are on the page.
        const Box *text = nullptr;
        qsizetype letter = 0;
    };
    struct Text
    {
        Node *node = nullptr;
        Box *box = nullptr;
    };

    void start(Node &node, QPointF pointer);
    void selectWord(Node &node, QPointF pointer);
    void extendTo(QPointF pointer);
    void select(const TextPosition &from, const TextPosition &to);
    // Everything in the element that can be selected, in the order of the markup.
    [[nodiscard]] std::vector<Text> textsIn(Node &scope) const;
    [[nodiscard]] std::optional<TextPosition> textPositionAt(QPointF pointer) const;
    [[nodiscard]] Node *scrollerAround(const Node &node) const;

    Page &m_page;
    // What the selection stays inside of; nothing without a selection.
    Node *m_scope = nullptr;
    TextPosition m_from;
    TextPosition m_to;
    std::vector<Node *> m_changed;
    // While the button is down: the element that was pressed, and where the mouse is in the window.
    Node *m_held = nullptr;
    QPointF m_pointer;
    ScreenTime m_scrolledAt{0};
};

} // namespace ao::ui
