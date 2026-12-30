// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/elementitem.h"
#include "ui/shadernode.h"

#include <QQuickItem>

#include <array>
#include <vector>

class QQuickShaderEffectSource;

namespace ao::ui {

// Draws a shader over its whole area, reading pictures that other items captured.
class ShaderItem : public QQuickItem
{
    Q_OBJECT

public:
    using Pictures = std::array<const QQuickItem *, ShaderNode::maximumTextures>;

    ShaderItem(Shader shader, QQuickItem *parent);

    [[nodiscard]] Shader shader() const { return m_shader; }
    void show(const QRectF &area, const ShaderValues &values, const Pictures &pictures);

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData *data) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;

private:
    Shader m_shader;
    ShaderValues m_values;
    Pictures m_pictures{};
};

// Something that is painted before an element and can be seen through it.
struct Underlay
{
    // An element with everything in it, or only its own box when the element looked through is inside it.
    QQuickItem *item = nullptr;
    double opacity = 1;
    const Box *ownBoxOnly = nullptr;
    // From the element that is looked through.
    QPointF offset;
};

// Takes the place of an element whose style needs its finished picture: filters, clipping, masks, blending,
// and opacity for the element as a whole.
class EffectLayer : public StyledItem
{
    Q_OBJECT

public:
    EffectLayer(ElementItem &element, QQuickItem *parent);

    [[nodiscard]] static bool isNeededFor(const Box &box);
    [[nodiscard]] static bool needsBackdrop(const ComputedStyle &style);
    // How far it draws around everything that is inside the element.
    [[nodiscard]] static double reachOf(const ComputedStyle &style);

    // Follows the element's current look and place. The underlays go from the farthest to the nearest.
    void show(const Box &box, const std::vector<Underlay> &underlays);

private:
    using Capture = QQuickShaderEffectSource;

    // Items are kept from one time to the next, and handed out in the same order.
    ShaderItem &nextShader(Shader shader, QQuickItem &parent);
    // A picture of this area of the item.
    Capture &nextCapture(QQuickItem &item, const QRectF &area);
    ElementItem &nextBox(QQuickItem &parent);
    void removeUnused();

    const QQuickItem *capture(QQuickItem &item, const QRectF &area, bool hidesItem);
    const QQuickItem *captureBackdrop(const std::vector<Underlay> &underlays);
    const QQuickItem *captureMask(const Box &box);
    // The element on a background that only shows in its letters.
    const QQuickItem *withLettersFilled(const Box &box, const QQuickItem *element);
    // An item of ours with the size of the captured area, in which others can be put.
    QQuickItem &sheet(QQuickItem *&item);
    const QQuickItem *applyFilter(const Filter &filter, const QQuickItem *picture);
    const QQuickItem *blur(const QQuickItem *picture, double deviation);

    ElementItem *m_element = nullptr;
    // A capture leaves out the transform of the item it looks at, so the turned one sits in another.
    QQuickItem *m_backdropRoot = nullptr;
    QQuickItem *m_backdrop = nullptr;
    // Turns what lies under the element back, so that it stays where it is while the element turns.
    MatrixTransform *m_upright = nullptr;
    QQuickItem *m_mask = nullptr;
    QQuickItem *m_filling = nullptr;
    QQuickItem *m_letters = nullptr;
    QQuickItem *m_filled = nullptr;
    // Boxes that only have layers of pictures: those of the mask, and those that show in the letters.
    Box m_maskBox;
    Box m_fillingBox;
    // What is captured, relative to the element.
    QRectF m_area;
    std::vector<ShaderItem *> m_shaders;
    std::vector<Capture *> m_captures;
    std::vector<ElementItem *> m_boxes;
    std::size_t m_usedShaders = 0;
    std::size_t m_usedCaptures = 0;
    std::size_t m_usedBoxes = 0;
};

} // namespace ao::ui
