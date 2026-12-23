#include "ui/culling.h"

#include "ui/tiling.h"

#include <algorithm>
#include <cmath>
#include <ranges>

namespace ao::ui {

namespace {

// How much is drawn around the visible part, in heights of the area, so that not every step changes what is drawn.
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
    for (const auto &child : box.children) {
        if (child->text) {
            painted |= child->rect;
            for (const Shadow &shadow : box.style.textShadows) {
                painted |= child->rect.translated(shadow.offset);
            }
        }
    }
    return painted;
}

// Sticky elements move within their parent, filters paint around their element, and a perspective can put it anywhere.
bool isAnywhere(const Node &node)
{
    return node.isCaptured || node.box->style.position == Position::Sticky || !node.item->matrix().isAffine();
}

void cull(Node &node, bool isCulled)
{
    if (node.isCulled != isCulled) {
        node.isCulled = isCulled;
        node.item->setCulled(isCulled);
    }
}

} // namespace

void measurePainted(const NodeList &nodes)
{
    for (const auto &node : nodes) {
        node->paintedByItself = paintedBy(*node->box);
        node->painted = node->paintedByItself;
        node->visiblePart.reset();
        node->isAlwaysDrawn = isAnywhere(*node);
    }
    // Children come after their parents, so going backwards collects what is inside each element.
    for (const auto &node : std::views::reverse(nodes)) {
        if (Node *parent = nodes.find(node->box->parent); parent != nullptr && !node->isOverlay) {
            const QRectF inParent = node->item->matrix().mapRect(node->painted).translated(node->box->rect.topLeft());
            parent->painted |= inParent;
            parent->isAlwaysDrawn = parent->isAlwaysDrawn || node->isAlwaysDrawn;
        }
    }
}

void Culling::update(const NodeList &nodes, double position)
{
    m_position = position;
    measurePainted(nodes);
    for (const auto &node : nodes) {
        const Node *parent = nodes.find(node->box->parent);
        if (node->box == m_area) {
            const QSizeF size = m_area->rect.size();
            const double extra = size.height() * margin;
            node->visiblePart = QRectF({0, position}, size).adjusted(-extra, -extra, extra, extra);
            continue;
        }
        if (parent == nullptr || node->isOverlay || !parent->visiblePart) {
            cull(*node, false);
            continue;
        }
        const QPointF place = node->box->rect.topLeft();
        const QMatrix4x4 &matrix = node->item->matrix();
        const bool isOutside = !matrix.mapRect(node->painted).translated(place).intersects(*parent->visiblePart);
        cull(*node, isOutside && !node->isAlwaysDrawn);
        bool isInvertible = false;
        const QMatrix4x4 inverse = matrix.inverted(&isInvertible);
        if (isInvertible && matrix.isAffine()) {
            node->visiblePart = inverse.mapRect(parent->visiblePart->translated(-place));
        }
    }
}

bool Culling::follow(const NodeList &nodes, double position)
{
    if (std::abs(position - m_position) <= m_area->rect.height() * longestStep) {
        return false;
    }
    update(nodes, position);
    return true;
}

} // namespace ao::ui
