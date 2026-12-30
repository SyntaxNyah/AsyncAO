// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/layers.h"

#include <algorithm>
#include <utility>
#include <vector>

namespace ao::ui {

namespace {

struct Layer
{
    ElementItem *item = nullptr;
    bool usesOwnLetters = false;
    std::vector<Painted> elements;
    // Where other layers lie on this one; what comes later must not end up under them.
    std::vector<QRectF> covered;
};

bool isLayer(const Node &node)
{
    const ComputedStyle &style = node.box->style;
    return node.layer != nullptr || node.isSeenThrough || node.item->isDistorted() || style.opacity < 1
        || style.position == Position::Sticky || style.position == Position::Fixed || node.item->clip();
}

class Painting
{
public:
    explicit Painting(const NodeList &nodes) : m_nodes(&nodes) { }

    // The place is where the element's own coordinates start in those of the layer's item.
    static void paint(Node &node, Layer &layer, QPointF place)
    {
        layer.elements.push_back({.box = node.box,
                                  .image = &node.item->image(),
                                  .place = place,
                                  .size = node.item->size(),
                                  .revision = node.revision,
                                  .pictures = node.item->pictures()});
    }

    void paintAsLayer(Node &node, bool usesOwnLetters)
    {
        Layer layer{.item = node.item,
                    .usesOwnLetters = usesOwnLetters || node.isCaptured || node.item->isDistorted(),
                    .elements = {},
                    .covered = {}};
        node.isLayer = true;
        paintWithChildren(node, layer, {});
        finish(std::move(layer));
    }

private:
    void paintWithChildren(Node &node, Layer &layer, QPointF place)
    {
        std::vector<Node *> children;
        children.reserve(node.box->children.size());
        for (const auto &child : node.box->children) {
            children.push_back(m_nodes->find(child.get()));
        }
        std::erase_if(children, [](const Node *child) {
            return child == nullptr || !child->item->isVisible() || child->isCulled;
        });
        std::ranges::stable_sort(children, {}, [](const Node *child) { return child->item->z(); });
        const auto firstAbove = std::ranges::find_if(children, [](const Node *child) { return child->item->z() >= 0; });

        for (auto child = children.begin(); child != firstAbove; ++child) {
            paintChild(**child, layer, place);
        }
        paint(node, layer, place);
        if (node.scrolledContent != nullptr) {
            Layer content{
                .item = node.scrolledContent, .usesOwnLetters = layer.usesOwnLetters, .elements = {}, .covered = {}};
            for (auto child = firstAbove; child != children.end(); ++child) {
                if (!(*child)->isScrollbar()) {
                    paintChild(**child, content, {});
                }
            }
            finish(std::move(content));
            for (auto child = firstAbove; child != children.end(); ++child) {
                if ((*child)->isScrollbar()) {
                    paintAsLayer(**child, layer.usesOwnLetters);
                }
            }
            return;
        }
        for (auto child = firstAbove; child != children.end(); ++child) {
            paintChild(**child, layer, place);
        }
    }

    void paintChild(Node &node, Layer &layer, QPointF parentPlace)
    {
        if (node.isOverlay) {
            paintAsLayer(node, false);
            return;
        }
        const QPointF position = parentPlace + node.item->position();
        const QRectF ownArea = node.item->matrix().mapRect(node.paintedByItself).translated(position);
        const bool liesOnLayer
            = std::ranges::any_of(layer.covered, [&ownArea](const QRectF &area) { return area.intersects(ownArea); });
        if (isLayer(node) || liesOnLayer) {
            layer.covered.push_back(node.item->matrix().mapRect(node.painted).translated(position));
            paintAsLayer(node, layer.usesOwnLetters);
            return;
        }
        if (std::exchange(node.isLayer, false)) {
            node.item->setPainted({}, false);
        }
        paintWithChildren(node, layer, position + node.item->matrix().map(QPointF()));
        if (node.editor != nullptr) {
            // Its text is an item of its own above this layer.
            layer.covered.push_back(ownArea);
        }
        if (node.embedded != nullptr) {
            const QRectF inside(node.embedded->position(), node.embedded->size());
            layer.covered.push_back(node.item->matrix().mapRect(inside).translated(position));
        }
    }

    static void finish(Layer layer) { layer.item->setPainted(std::move(layer.elements), layer.usesOwnLetters); }

    const NodeList *m_nodes = nullptr;
};

} // namespace

void updateLayers(const NodeList &nodes)
{
    Painting(nodes).paintAsLayer(nodes.root(), false);
}

} // namespace ao::ui
