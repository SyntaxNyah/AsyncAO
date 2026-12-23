#include "ui/culling.h"

#include "ui/textpicture.h"
#include "ui/tiling.h"

#include <algorithm>
#include <cmath>
#include <ranges>

namespace ao::ui {

namespace {

// How much is drawn around the visible part, in sizes of the area, so that not every step changes what is drawn.
constexpr double margin = 0.5;
constexpr double longestStep = margin / 2;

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

// Sticky and fixed elements do not scroll along, filters paint around their element, and a perspective can put it
// anywhere.
bool isAnywhere(const Node &node)
{
    const Position position = node.box->style.position;
    return node.isCaptured || position == Position::Sticky || position == Position::Fixed
        || !node.item->matrix().isAffine();
}

// An item takes along what is inside it, so only the outermost one is told.
void cull(Node &node, bool isCulled, bool isAroundCulled)
{
    node.isCulled = isCulled;
    node.item->setCulled(isCulled && !isAroundCulled);
}

} // namespace

void measurePainted(const NodeList &nodes)
{
    for (const auto &node : nodes) {
        node->paintedByItself = paintedBy(*node->box);
        node->painted = node->paintedByItself;
        node->isAlwaysDrawn = isAnywhere(*node);
    }
    // Children come after their parents, so going backwards collects what is inside each element.
    for (const auto &node : std::views::reverse(nodes)) {
        // What is cut off at the edge of an element does not count.
        if (Node *parent = nodes.find(node->box->parent);
            parent != nullptr && !node->isOverlay && !parent->item->clip()) {
            const QRectF inParent = node->item->matrix().mapRect(node->painted).translated(node->box->rect.topLeft());
            parent->painted |= inParent;
            parent->isAlwaysDrawn = parent->isAlwaysDrawn || node->isAlwaysDrawn;
        }
    }
}

bool measurePaintedAgain(const NodeList &nodes, Node &node)
{
    const QRectF before = node.painted;
    const bool wasAlwaysDrawn = node.isAlwaysDrawn;
    node.paintedByItself = paintedBy(*node.box);
    node.painted |= node.paintedByItself;
    node.isAlwaysDrawn = node.isAlwaysDrawn || isAnywhere(node);
    const Node *inner = &node;
    for (Node *parent = nodes.find(node.box->parent); parent != nullptr && !inner->isOverlay && !parent->item->clip();
         parent = nodes.find(parent->box->parent)) {
        parent->painted |= inner->item->matrix().mapRect(inner->painted).translated(inner->box->rect.topLeft());
        parent->isAlwaysDrawn = parent->isAlwaysDrawn || inner->isAlwaysDrawn;
        inner = parent;
    }
    // A transform moves it without a change of what it paints.
    return node.painted != before || node.isAlwaysDrawn != wasAlwaysDrawn || !node.item->matrix().isIdentity();
}

QRectF Culling::visibleArea() const
{
    const QSizeF size = m_area->rect.size();
    const double across = size.width() * margin;
    const double down = size.height() * margin;
    return QRectF(m_position, size).adjusted(-across, -down, across, down);
}

void Culling::update(const NodeList &nodes, QPointF position)
{
    m_position = position;
    measurePainted(nodes);
    for (const auto &node : nodes) {
        node->visiblePart.reset();
        if (node->isOverlay) {
            cull(*node, false, false);
        }
    }
    cullInside(nodes, *m_area, true);
}

void Culling::cullInside(const NodeList &nodes, const Box &box, bool isEverything)
{
    Node *around = nodes.find(&box);
    if (&box == m_area) {
        around->visiblePart = visibleArea();
    }
    for (const auto &child : box.children) {
        Node *node = nodes.find(child.get());
        if (node == nullptr || node->isOverlay || (&box == m_area && node->isScrollbar())) {
            continue;
        }
        const QPointF place = node->box->rect.topLeft();
        const QMatrix4x4 &matrix = node->item->matrix();
        const bool isOutside
            = !matrix.mapRect(node->painted).translated(place).intersects(around->visiblePart.value_or(QRectF()));
        const bool wasCulled = node->isCulled;
        cull(*node, around->isCulled || (isOutside && !node->isAlwaysDrawn), around->isCulled);
        if (wasCulled && node->isCulled && !isEverything) {
            continue;
        }
        bool isInvertible = false;
        const QMatrix4x4 inverse = matrix.inverted(&isInvertible);
        // Without an inverse nothing is known, so everything inside is drawn.
        node->visiblePart = isInvertible && matrix.isAffine()
            ? inverse.mapRect(around->visiblePart.value_or(QRectF()).translated(-place))
            : node->painted;
        cullInside(nodes, *child, isEverything);
    }
}

bool Culling::follow(const NodeList &nodes, QPointF position)
{
    const QPointF moved = position - m_position;
    const QSizeF longest = m_area->rect.size() * longestStep;
    if (std::abs(moved.x()) <= longest.width() && std::abs(moved.y()) <= longest.height()) {
        return false;
    }
    m_position = position;
    cullInside(nodes, *m_area, false);
    return true;
}

} // namespace ao::ui
