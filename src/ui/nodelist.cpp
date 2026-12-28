// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/nodelist.h"

#include "ui/controls.h"
#include "ui/effectlayer.h"
#include "ui/scroller.h"

#include <algorithm>
#include <utility>

namespace ao::ui {

Node::Node() = default;
Node::~Node() = default;

namespace {

// Goes outwards from the element, up to the ancestor that is drawn as a picture of its own.
// Also marks the elements it finds, because each of them is captured on its own.
std::vector<Underlay> underlaysOf(const Node &node, const NodeList &nodes)
{
    std::vector<Underlay> underlays;
    // Places count without the elements' own transforms, which are taken care of where they are drawn.
    const auto positionOf = [&nodes](const Node &node) {
        const QQuickItem *root = nodes.root().item;
        return node.item == root ? QPointF() : node.item->parentItem()->mapToItem(root, node.item->position());
    };
    const QPointF origin = positionOf(node);
    const auto offsetOf = [&positionOf, origin](const Node &other) { return positionOf(other) - origin; };
    const Node *inner = &node;
    for (const Node *parent = nodes.find(node.box->parent); parent != nullptr;
         parent = nodes.find(parent->box->parent)) {
        std::vector<Underlay> siblings;
        bool isBefore = true;
        for (const auto &child : parent->box->children) {
            Node *sibling = nodes.find(child.get());
            if (sibling == inner) {
                isBefore = false;
                continue;
            }
            const bool isUnder = sibling != nullptr
                && (sibling->item->z() < inner->item->z() || (isBefore && sibling->item->z() == inner->item->z()));
            if (isUnder && sibling->item->isVisible()) {
                sibling->isSeenThrough = true;
                QQuickItem *drawn
                    = sibling->layer != nullptr ? static_cast<QQuickItem *>(sibling->layer) : sibling->item;
                siblings.push_back({.item = drawn, .opacity = sibling->item->opacity(), .offset = offsetOf(*sibling)});
            }
        }
        std::ranges::stable_sort(siblings, {}, [](const Underlay &underlay) { return underlay.item->z(); });
        // Collected from the nearest to the farthest, so everything is turned around at the end.
        underlays.insert(underlays.end(), siblings.rbegin(), siblings.rend());
        underlays.push_back({.ownBoxOnly = parent->box, .offset = offsetOf(*parent)});
        if (EffectLayer::isNeededFor(*parent->box)) {
            break;
        }
        inner = parent;
    }
    std::ranges::reverse(underlays);
    return underlays;
}

} // namespace

Node &NodeList::add(Element &element, Box &box, ElementItem &item)
{
    Node &node = *m_nodes.emplace_back(std::make_unique<Node>());
    node.element = &element;
    node.box = &box;
    node.item = &item;
    m_ofBox.emplace(&box, &node);
    return node;
}

void NodeList::remove(const std::unordered_set<const Node *> &removed)
{
    std::erase_if(m_nodes, [this, &removed](const std::unique_ptr<Node> &node) {
        const bool isRemoved = removed.contains(node.get());
        if (isRemoved) {
            m_ofBox.erase(node->box);
        }
        return isRemoved;
    });
}

Node *NodeList::find(const Box *box) const
{
    const auto found = m_ofBox.find(box);
    return found == m_ofBox.end() ? nullptr : found->second;
}

Node *NodeList::findId(const QString &id) const
{
    const auto found = std::ranges::find_if(m_nodes, [&id](const auto &node) { return node->element->id == id; });
    return found == m_nodes.end() ? nullptr : found->get();
}

std::vector<Node *> findEffects(const NodeList &nodes)
{
    std::vector<Node *> withEffects;
    for (const auto &node : nodes) {
        node->isSeenThrough = false;
    }
    // Parents come before their children, so whether a parent is captured is known already.
    for (const auto &node : nodes) {
        const bool isNeeded = EffectLayer::isNeededFor(*node->box);
        node->hasEffects = isNeeded;
        const Node *parent = nodes.find(node->box->parent);
        node->isCaptured = isNeeded || (parent != nullptr && parent->isCaptured);
        // Editors draw their own text, and are shown before it is known which elements an effect captures.
        if (node->editor != nullptr) {
            const bool usesOwnLetters = node->isCaptured || node->item->isDistorted();
            if (usesOwnLetters != node->editor->usesOwnLetters()) {
                node->editor->show(*node->box, usesOwnLetters);
            }
        }
        if (!isNeeded) {
            delete std::exchange(node->layer, nullptr);
            continue;
        }
        withEffects.push_back(node.get());
    }
    return withEffects;
}

void showEffects(const NodeList &nodes, const std::vector<Node *> &withEffects)
{
    for (Node *node : withEffects) {
        if (node->isCulled) {
            delete std::exchange(node->layer, nullptr);
        } else if (node->layer == nullptr) {
            node->layer = new EffectLayer(*node->item, node->item->parentItem());
            // It takes the element's place among elements with the same z-index.
            node->layer->stackAfter(node->item);
        }
    }
    for (const Node *node : withEffects | std::views::filter(&Node::layer)) {
        const bool looksThrough = EffectLayer::needsBackdrop(node->box->style);
        node->layer->show(*node->box, looksThrough ? underlaysOf(*node, nodes) : std::vector<Underlay>());
    }
}

} // namespace ao::ui
