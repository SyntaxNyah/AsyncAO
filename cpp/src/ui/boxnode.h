#pragma once

#include "ui/style.h"

#include <QRectF>
#include <QSGGeometryNode>
#include <QSizeF>

#include <memory>

namespace ao::ui {

// An element without its border, which is what background pictures fill.
struct PaddingBox
{
    QRectF rect;
    Corners<double> radii{};
};
[[nodiscard]] PaddingBox paddingBoxOf(const ComputedStyle &style, QSizeF size);

// The radii in pixels; no corner takes more than half of the shorter side.
[[nodiscard]] Corners<double> resolvedRadii(const Corners<Length> &radius, QSizeF size);

// Whether there is a background colour, a border or a shadow to draw.
[[nodiscard]] bool hasBox(const ComputedStyle &style);
// Nothing but one opaque colour. Qt draws such rectangles first and skips whatever they hide.
[[nodiscard]] bool isPlain(const ComputedStyle &style);
// Everything the box covers, with its shadows as far as they can be told from what is around them.
[[nodiscard]] QRectF boxAreaOf(const ComputedStyle &style, QSizeF size);

// Draws the shadows, background colours and borders of any number of elements at once.
class BoxNode : public QSGGeometryNode
{
public:
    BoxNode();
    ~BoxNode() override;
    Q_DISABLE_COPY_MOVE(BoxNode)

    void clear();
    [[nodiscard]] bool hasRoomFor(const ComputedStyle &style) const;
    // Later ones lie on earlier ones.
    void add(const ComputedStyle &style, const QRectF &box);
    void finish();

private:
    struct Content;
    std::unique_ptr<Content> m_content;
};

} // namespace ao::ui
