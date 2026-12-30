// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/layout.h"

#include <QHash>
#include <QImage>
#include <QPointF>
#include <QQuickWindow>
#include <QSGNode>
#include <QSizeF>

#include <memory>
#include <unordered_map>
#include <vector>

namespace ao::ui {

class BoxNode;
class PictureNode;

// An element that a layer draws, and where.
struct Painted
{
    const Box *box = nullptr;
    // Belongs to the element's item; nothing for an element without a picture.
    const QImage *image = nullptr;
    QPointF place;
    // The size on the screen, in whole pixels.
    QSizeF size;
    // Another number means that the element looks different.
    int revision = 0;
    // The theme's pictures by name, which backgrounds draw.
    const QHash<QString, QImage> *pictures = nullptr;
    // Its letters in black, for a background that only shows in them.
    bool isTextOnly = false;
    bool operator==(const Painted &) const = default;
};

// Draws many elements. It puts everything of one kind together as far as overlaps allow, because the scene graph can
// only draw neighbours in one go: first all boxes, then all background pictures of one texture, then all pictures,
// then all text of one font and colour, and so on.
class LayerNode : public QSGNode
{
public:
    LayerNode();
    ~LayerNode() override;
    Q_DISABLE_COPY_MOVE(LayerNode)

    // The elements go from the farthest to the nearest. The system's letters need an upright and opaque background.
    void show(QQuickWindow &window, const std::vector<Painted> &elements, bool usesOwnLetters);

private:
    struct ElementNodes;

    void arrange(const std::vector<QSGNode *> &order);

    // The nodes of each element, apart from its box.
    std::unordered_map<const Box *, std::unique_ptr<ElementNodes>> m_elementNodes;
    // One for each level of boxes that lie on something other than boxes.
    std::vector<std::unique_ptr<BoxNode>> m_boxes;
    // One for each level and texture of background pictures.
    std::vector<std::unique_ptr<PictureNode>> m_pictures;
    std::vector<QSGNode *> m_order;
};

} // namespace ao::ui
