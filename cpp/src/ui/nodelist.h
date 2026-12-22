#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"
#include "ui/motion.h"
#include "ui/sharedstyles.h"

#include <memory>
#include <optional>
#include <unordered_map>
#include <vector>

namespace ao::ui {

class EffectLayer;

// Everything that belongs to one element on screen.
struct Node
{
    const Element *element = nullptr;
    Box *box = nullptr;
    ElementItem *item = nullptr;
    // Draws the element in its place when its style needs that.
    EffectLayer *layer = nullptr;
    // Whether it is drawn into a picture first, for itself or for an element around it.
    bool isCaptured = false;
    std::shared_ptr<const SharedStyle> style;
    Motion motion;
    bool isMoving = false;
    // What its item shows is older than its box.
    bool isOutdated = true;
    QRectF shownRect;
    std::size_t shownText = 0;
    // Set while restyling, for the elements inside.
    bool changedForChildren = false;

    // For culling: what it and everything inside it paints, and the part of it that is in view if there are limits.
    QRectF painted;
    std::optional<QRectF> visiblePart;
    bool isAlwaysDrawn = false;

    [[nodiscard]] bool hasNewText() const { return shownText != textStampOf(*box); }
};

// The nodes of a screen, parents before their children.
class NodeList
{
public:
    Node &add(const Element &element, Box &box, ElementItem &item);

    // Nothing for a paragraph, which has no node of its own.
    [[nodiscard]] Node *find(const Box *box) const;
    [[nodiscard]] Node *findId(const QString &id) const;
    [[nodiscard]] bool isEmpty() const { return m_nodes.empty(); }
    [[nodiscard]] const Node &root() const { return *m_nodes.front(); }

    [[nodiscard]] auto begin() const { return m_nodes.begin(); }
    [[nodiscard]] auto end() const { return m_nodes.end(); }

private:
    std::vector<std::unique_ptr<Node>> m_nodes;
    std::unordered_map<const Box *, Node *> m_ofBox;
};

// Gives every element whose style needs one an effect layer, and brings all layers up to date.
void updateEffects(const NodeList &nodes);

} // namespace ao::ui
