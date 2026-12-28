// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/culling.h"

#include "ui/effectlayer.h"
#include "ui/scroller.h"
#include "ui/textpicture.h"
#include "ui/tiling.h"

#include <algorithm>
#include <cmath>
#include <ranges>

namespace ao::ui {

namespace {

// What an element paints itself, in its own coordinates.
QRectF paintedBy(const Box &box)
{
    const QRectF own({0, 0}, box.rect.size());
    QRectF painted = own;
    for (const Shadow &shadow : box.style.shadows) {
        const double reach = shadow.isInset ? 0 : shadow.blur + shadow.spread;
        painted |= own.translated(shadow.isInset ? QPointF() : shadow.offset).adjusted(-reach, -reach, reach, reach);
    }
    painted |= borderImageAreaOf(box.style, own.size());
    const double outline = box.style.outlineWidth + box.style.outlineOffset;
    if (box.style.outlineWidth > 0 && outline > 0) {
        painted |= own.adjusted(-outline, -outline, outline, outline);
    }
    return painted | textAreaOf(box);
}

// Fixed elements do not scroll along, and a perspective can put it anywhere.
bool isAnywhere(const Node &node)
{
    return node.box->style.position == Position::Fixed || !node.item->matrix().isAffine();
}

// Where the element is painted in its parent. A sticky one can be anywhere between its place and the parent's end.
QRectF paintedInParent(const Node &node)
{
    const QRectF &place = node.box->rect;
    QRectF painted = node.item->matrix().mapRect(node.painted).translated(place.topLeft());
    if (node.box->style.position == Position::Sticky && node.box->parent != nullptr) {
        painted |= painted.translated(0, std::max(0.0, node.box->parent->rect.height() - place.bottom()));
    }
    return painted;
}

// Makes room for what its filters paint around it.
void addEffects(Node &node)
{
    const double reach = EffectLayer::isNeededFor(*node.box) ? EffectLayer::reachOf(node.box->style) : 0;
    const double more = reach - node.effectReach;
    if (more > 0) {
        node.painted.adjust(-more, -more, more, more);
        node.effectReach = reach;
    }
}

// An item takes along what is inside it, so only the outermost one is told.
void cull(Node &node, bool isCulled, bool isAroundCulled)
{
    node.isCulled = isCulled;
    node.item->setCulled(isCulled && !isAroundCulled);
}

// Finds out for every element which area it paints.
void measurePainted(const NodeList &nodes)
{
    for (const auto &node : nodes) {
        node->effectReach = 0;
        node->paintedByItself = paintedBy(*node->box);
        node->painted = node->paintedByItself;
        node->isAlwaysDrawn = isAnywhere(*node);
    }
    // Children come after their parents, so going backwards collects what is inside each element.
    for (const auto &node : std::views::reverse(nodes)) {
        addEffects(*node);
        // What is cut off at the edge of an element does not count.
        if (Node *parent = nodes.find(node->box->parent);
            parent != nullptr && !node->isOverlay && !parent->item->clip()) {
            parent->painted |= paintedInParent(*node);
            parent->isAlwaysDrawn = parent->isAlwaysDrawn || node->isAlwaysDrawn;
        }
    }
}

// What of the element's inside is in view, in the coordinates that what is inside has.
QRectF visibleInside(Node &node)
{
    const QRectF visible = node.visiblePart.value_or(node.painted);
    if (node.scroller != nullptr) {
        return node.scroller->startCulling(visible);
    }
    return node.item->clip() ? visible & QRectF({0, 0}, node.box->rect.size()) : visible;
}

// Elements out of view stay so without a look at what is inside them, unless everything is asked for.
void cullChildren(const NodeList &nodes, Node &around, bool isEverything)
{
    const QRectF visible = visibleInside(around);
    for (const auto &child : around.box->children) {
        Node *node = nodes.find(child.get());
        if (node == nullptr) {
            continue;
        }
        const bool wasCulled = node->isCulled;
        if (node->isOverlay || node->isScrollbar()) {
            cull(*node, node->isOverlay ? false : around.isCulled, around.isCulled);
            node->visiblePart.reset();
        } else if (around.isCaptured) {
            // The picture of an element is made as a whole.
            cull(*node, around.isCulled, around.isCulled);
            node->visiblePart.reset();
        } else {
            // Where it is now, which for a sticky one is not where the layout put it.
            const QPointF place = node->item->position();
            const QMatrix4x4 &matrix = node->item->matrix();
            const bool isOutside = !matrix.mapRect(node->painted).translated(place).intersects(visible);
            cull(*node, around.isCulled || (isOutside && !node->isAlwaysDrawn), around.isCulled);
            bool isInvertible = false;
            const QMatrix4x4 inverse = matrix.inverted(&isInvertible);
            // Without an inverse nothing is known, so everything inside is drawn.
            node->visiblePart = isInvertible && matrix.isAffine()
                ? std::optional(inverse.mapRect(visible.translated(-place)))
                : std::nullopt;
        }
        if (!wasCulled || !node->isCulled || isEverything) {
            cullChildren(nodes, *node, isEverything);
        }
    }
}

void cullPage(const NodeList &nodes, bool isEverything)
{
    Node &page = nodes.root();
    page.visiblePart = QRectF({0, 0}, page.box->rect.size());
    cullChildren(nodes, page, isEverything);
}

} // namespace

void cullAll(const NodeList &nodes)
{
    measurePainted(nodes);
    cullPage(nodes, true);
}

void cullLooks(const NodeList &nodes)
{
    cullPage(nodes, false);
}

void cullInside(const NodeList &nodes, Node &area)
{
    if (!area.isCulled) {
        cullChildren(nodes, area, false);
    }
}

bool measurePaintedAgain(const NodeList &nodes, Node &node)
{
    const QRectF before = node.painted;
    const bool wasAlwaysDrawn = node.isAlwaysDrawn;
    node.paintedByItself = paintedBy(*node.box);
    const double reach = node.effectReach;
    node.painted |= node.paintedByItself.adjusted(-reach, -reach, reach, reach);
    addEffects(node);
    node.isAlwaysDrawn = node.isAlwaysDrawn || isAnywhere(node);
    const Node *inner = &node;
    for (Node *parent = nodes.find(node.box->parent); parent != nullptr && !inner->isOverlay && !parent->item->clip();
         parent = nodes.find(parent->box->parent)) {
        parent->painted |= paintedInParent(*inner);
        parent->isAlwaysDrawn = parent->isAlwaysDrawn || inner->isAlwaysDrawn;
        inner = parent;
    }
    // A transform moves it without a change of what it paints.
    return node.painted != before || node.isAlwaysDrawn != wasAlwaysDrawn || !node.item->matrix().isIdentity();
}

} // namespace ao::ui
