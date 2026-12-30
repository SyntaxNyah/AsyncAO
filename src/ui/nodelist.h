// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"
#include "ui/motion.h"
#include "ui/sharedstyles.h"

#include <QBitArray>
#include <QPointer>
#include <QQuickItem>

#include <memory>
#include <optional>
#include <unordered_map>
#include <unordered_set>
#include <vector>

namespace ao::ui {

class EffectLayer;
class Scroller;
class TextEditor;

// Everything that belongs to one element on screen.
struct Node
{
    Node();
    ~Node();
    Q_DISABLE_COPY_MOVE(Node)

    Element *element = nullptr;
    Box *box = nullptr;
    ElementItem *item = nullptr;
    // Only for an <input> with text and for a <textarea>. It belongs to the item.
    TextEditor *editor = nullptr;
    // An item of the program that is shown inside the element.
    QPointer<QQuickItem> embedded;
    // The list of a <select> and an element with next-to="…" lie above everything else, wherever they stand in the
    // page.
    bool isOverlay = false;
    // Draws the element in its place when its style needs that.
    EffectLayer *layer = nullptr;
    // Whether it needs such a layer once it is in view.
    bool hasEffects = false;
    // Whether it is drawn into a picture first, for itself or for an element around it.
    bool isCaptured = false;
    std::shared_ptr<const SharedStyle> style;
    Motion motion;
    // Only for a generated box; an element has its own.
    States generatedStates;
    bool isMoving = false;
    // What its item shows is older than its box.
    bool isOutdated = true;
    QRectF shownRect;
    std::size_t shownText = 0;
    // What every :has() of the theme said about it, and for a container the size that its rules were chosen for.
    QBitArray answersInside;
    // Something in it or about it is different since then.
    bool hasChangedInside = false;
    // An element inside came or went while the page follows its model.
    bool hasOtherChildren = false;
    QSizeF containerSize;
    // Set while restyling, for the elements inside.
    bool changedForChildren = false;

    // Whether an element that shows what lies under it lies on this one, which then has to be captured on its own.
    bool isSeenThrough = false;

    // What it paints itself, and what everything inside it paints as well, in its own coordinates.
    QRectF paintedByItself;
    QRectF painted;
    // For culling: the part of it that is in view, if there are limits.
    std::optional<QRectF> visiblePart;
    // How far its filters reach around it, as painted already says.
    double effectReach = 0;
    bool isAlwaysDrawn = false;
    bool isCulled = false;

    // For layers: whether its item draws elements, and how often its look has changed.
    bool isLayer = false;
    int revision = 0;
    // Only for an element that scrolls. The item that everything inside it belongs to is scrolledContent.
    std::unique_ptr<Scroller> scroller;
    ElementItem *scrolledContent = nullptr;

    // It belongs to what scrolls, and does not scroll with it.
    [[nodiscard]] bool isScrollbar() const { return box->generatedBox.startsWith(scrollbarBox); }
    [[nodiscard]] bool hasNewText() const { return shownText != textStampOf(*box); }
};

// The nodes of a screen, parents before their children.
class NodeList
{
public:
    Node &add(Element &element, Box &box, ElementItem &item);

    // Forgets these nodes. Their items have to be gone by then.
    void remove(const std::unordered_set<const Node *> &removed);

    // Nothing for a paragraph, which has no node of its own.
    [[nodiscard]] Node *find(const Box *box) const;
    [[nodiscard]] Node *findId(const QString &id) const;
    [[nodiscard]] bool isEmpty() const { return m_nodes.empty(); }
    [[nodiscard]] Node &root() const { return *m_nodes.front(); }

    [[nodiscard]] auto begin() const { return m_nodes.begin(); }
    [[nodiscard]] auto end() const { return m_nodes.end(); }

private:
    std::vector<std::unique_ptr<Node>> m_nodes;
    std::unordered_map<const Box *, Node *> m_ofBox;
};

// Finds the elements whose style needs an effect layer, and what these layers capture.
[[nodiscard]] std::vector<Node *> findEffects(const NodeList &nodes);
// Gives them a layer, unless they are out of view, and brings all layers up to date.
void showEffects(const NodeList &nodes, const std::vector<Node *> &withEffects);

} // namespace ao::ui
